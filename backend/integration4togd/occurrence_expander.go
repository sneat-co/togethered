package integration4togd

import (
	"context"
	"time"

	"github.com/dal-go/dalgo/dal"
	calendariuscontract "github.com/sneat-co/sneat-ext-contracts/calendarius/facade4calendarius"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// occurrenceExpander implements facade4togd.OccurrenceExpander over calendarius.
// It loads the recurring happening (a calendarius happening of kind "activity"
// living in the spot's space) and the spot's IANA timezone, then delegates the
// DST/weekday recurrence math to dbo4calendarius.Occurrences — the extension
// module never re-implements recurrence (recurring-activities.md §4).
type occurrenceExpander struct {
	db       dal.DB
	calendar calendariuscontract.RecurringHappeningsFacade
}

// Occurrences expands the happening's weekly slots over [from, to) in the spot's
// timezone and maps each calendarius occurrence to the extension-owned shape.
// A missing happening yields no occurrences (not an error): the horizon sweep
// tolerates an activity whose happening was concurrently deleted.
func (a occurrenceExpander) Occurrences(ctx context.Context, spotID, happeningID string, from, to time.Time) ([]models4togd.OccurrenceInfo, error) {
	loc := a.spotLocation(ctx, spotID)
	occs, err := a.calendar.ExpandOccurrences(ctx, models4togd.SpotSpaceID(spotID), happeningID, loc.String(), from, to)
	if err != nil {
		return nil, err
	}
	out := make([]models4togd.OccurrenceInfo, 0, len(occs))
	for _, o := range occs {
		if o.Cancelled {
			continue // a cancelled occurrence is never materialised or notified
		}
		// Date is the occurrence identity (processed markers, intents): the
		// ORIGINAL local date from Calendarius, so a rescheduled occurrence keeps
		// its key instead of re-notifying under its moved date or colliding
		// with another occurrence on that date. Older providers that do not
		// report LocalDate fall back to the start's date in the spot zone.
		date := o.LocalDate
		if date == "" {
			date = o.Start.In(loc).Format(time.DateOnly)
		}
		out = append(out, models4togd.OccurrenceInfo{
			HappeningID: happeningID,
			Date:        date,
			Start:       o.Start,
			End:         o.End,
		})
	}
	return out, nil
}

// spotLocation returns the spot's IANA timezone location, falling back to UTC
// when the spot record is missing or carries no (valid) timezone.
func (a occurrenceExpander) spotLocation(ctx context.Context, spotID string) *time.Location {
	spot := models4togd.NewSpotEntry(spotID)
	if err := a.db.Get(ctx, spot.Record); err != nil {
		return time.UTC
	}
	if spot.Data.Timezone != nil && spot.Data.Timezone.Iana != "" {
		if loc, err := time.LoadLocation(spot.Data.Timezone.Iana); err == nil {
			return loc
		}
	}
	return time.UTC
}
