package facade4togd

import (
	"context"
	"reflect"
	"time"

	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// LoadUserIntents returns the user's upcoming intents. When spotID is given
// the query is scoped to that spot's space; when empty it is a
// collection-group query over the "intents" collections of all spot spaces.
func (f Facade) LoadUserIntents(ctx context.Context, limit int, userID, spotID string) (intents []models4togd.IntentEntry, spots map[string]models4togd.SpotEntry, err error) {
	spots = make(map[string]models4togd.SpotEntry)

	var source dal.RecordsetSource
	if spotID == "" {
		// Cross-spot: intents live per spot space → collection-group query.
		source = dal.NewCollectionGroupRef(models4togd.IntentsCollection, "i")
	} else {
		source = dal.NewCollectionRef(models4togd.IntentsCollection, "i", models4togd.NewSpotExtKey(spotID))
	}

	qb := dal.From(source).NewQuery().Where(
		dal.WhereField("userID", dal.Equal, userID),
		dal.WhereField("date", dal.GreaterOrEqual, time.Now().Format(time.DateOnly)),
	)
	if spotID != "" {
		qb = qb.WhereField("spotID", dal.Equal, spotID)
	}
	if limit == 0 {
		limit = 100
	}
	query := qb.Limit(limit).SelectIntoRecord(func() dalrecord.Record {
		return dalrecord.NewRecordWithIncompleteKey(models4togd.IntentsCollection, reflect.String, new(models4togd.IntentDbo))
	})

	var records []dalrecord.Record
	if records, err = dal.ExecuteQueryAndReadAllToRecords(ctx, query, f.db); err != nil {
		return
	}

	var spotRecords []dalrecord.Record

	intents = make([]models4togd.IntentEntry, 0, len(records))

	for _, r := range records {
		key := r.Key()
		intentDbo := r.Data().(*models4togd.IntentDbo)
		intents = append(intents, models4togd.IntentEntry{
			WithID: dalrecord.WithID[string]{
				ID:     key.ID.(string),
				Key:    key,
				Record: r,
			},
			Data: intentDbo,
		})
		if spotID == "" {
			if _, ok := spots[intentDbo.SpotID]; !ok {
				spot := models4togd.NewSpotEntry(intentDbo.SpotID)
				spots[intentDbo.SpotID] = spot
				spotRecords = append(spotRecords, spot.Record)
			}
		}
	}

	if len(spotRecords) > 0 {
		if err = f.db.GetMulti(ctx, spotRecords); err != nil {
			return
		}
		if err = dalrecord.AnyRecordWithError(spotRecords...); err != nil {
			return
		}
	}

	return
}
