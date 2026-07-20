package integration4togd

import (
	"context"
	"time"

	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/togethered/backend/regular4togd"
)

// RecSweep is the cronsweep.SweepFunc for ToGethered recurring activities. On
// each tick it runs the horizon sweep over the request DB: expand active
// activities' occurrences over [now, now+horizon] in each spot's timezone,
// create provisional intents for active members, and emit one occurrence notice
// per member — idempotently. Registered as "togethered" with the cron dispatcher.
func RecSweep(ctx context.Context, now time.Time) (any, error) {
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return nil, err
	}
	deps := regular4togd.Deps{
		DB:        db,
		Schedules: regularScheduleStore{db: db},
		Expander:  occurrenceExpander{db: db},
		Intents:   NewFacade(db),
		Sender:    NewNotificationSender(),
	}
	res, err := regular4togd.ProcessRegularOccurrences(ctx, deps, now)
	return res, err
}
