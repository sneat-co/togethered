// Copyright 2026 Sneat
package facade4togd

import (
	"context"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// GetSpot loads a spot for delivery code without exposing the database.
func (f Facade) GetSpot(ctx context.Context, spotID string) (models4togd.SpotEntry, error) {
	spot := models4togd.NewSpotEntry(spotID)
	if err := f.DB().Get(ctx, spot.Record); err != nil {
		return models4togd.SpotEntry{}, err
	}
	return spot, nil
}

// GetSpotDay loads a spot-day. A missing day is returned as a non-existing
// entry, which is the normal empty-state for a date with no plans.
func (f Facade) GetSpotDay(ctx context.Context, spotID string, date time.Time) (models4togd.SpotDayEntry, error) {
	spotDay := models4togd.NewSpotDayEntry(spotID, date)
	if err := f.DB().Get(ctx, spotDay.Record); err != nil && !dal.IsNotFound(err) {
		return models4togd.SpotDayEntry{}, err
	}
	return spotDay, nil
}
