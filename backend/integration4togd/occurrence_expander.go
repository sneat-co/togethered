package integration4togd

import (
	"context"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/calendarius/backend/dbo4calendarius"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// occurrenceExpander implements facade4togd.OccurrenceExpander over calendarius.
// It loads the recurring happening (a calendarius happening of kind "activity"
// living in the spot's space) and the spot's IANA timezone, then delegates the
// DST/weekday recurrence math to dbo4calendarius.Occurrences — the extension
// module never re-implements recurrence (recurring-activities.md §4).
type occurrenceExpander struct{ db dal.DB }

// Occurrences expands the happening's weekly slots over [from, to) in the spot's
// timezone and maps each calendarius occurrence to the extension-owned shape.
// A missing happening yields no occurrences (not an error): the horizon sweep
// tolerates an activity whose happening was concurrently deleted.
func (a occurrenceExpander) Occurrences(ctx context.Context, spotID, happeningID string, from, to time.Time) ([]models4togd.OccurrenceInfo, error) {
	hap := new(dbo4calendarius.HappeningDbo)
	rec := dal.NewRecordWithData(newHappeningKeyInSpot(spotID, happeningID), hap)
	if err := a.db.Get(ctx, rec); err != nil {
		if dal.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to load happening %s for spot %s: %w", happeningID, spotID, err)
	}
	loc := a.spotLocation(ctx, spotID)
	occs := dbo4calendarius.Occurrences(hap.Slots, &hap.Adjustments, from, to, loc)
	out := make([]models4togd.OccurrenceInfo, 0, len(occs))
	for _, o := range occs {
		out = append(out, models4togd.OccurrenceInfo{
			HappeningID: happeningID,
			Date:        o.Start.In(loc).Format(time.DateOnly),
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
