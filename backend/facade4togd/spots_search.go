package facade4togd

import (
	"context"
	"strings"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// SpotMatch is a minimal result from a spot title search.
type SpotMatch struct {
	SpotID string
	Title  string
}

// SearchSpotsByTitlePrefix returns the user's saved spots whose title
// contains the given prefix (case-insensitive). If the user has no
// UserTogethered record yet, an empty slice is returned (not an error).
// This is intentionally limited to the user's own saved spots — it does
// not perform a global DB scan.
func (f Facade) SearchSpotsByTitlePrefix(ctx context.Context, userID, prefix string) ([]SpotMatch, error) {
	needle := strings.ToLower(strings.TrimSpace(prefix))
	togdUser := models4togd.NewUserTogetheredEntry(userID)
	var exists bool
	if err := f.db.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		if err := tx.Get(ctx, togdUser.Record); err != nil {
			if record.IsNotFound(err) {
				return nil
			}
			return err
		}
		exists = togdUser.Record.Exists()
		return nil
	}); err != nil {
		return nil, err
	}
	if !exists || togdUser.Data == nil {
		return nil, nil
	}
	var matches []SpotMatch
	for spotID, brief := range togdUser.Data.Spots {
		if brief == nil {
			continue
		}
		if strings.Contains(strings.ToLower(brief.Title), needle) {
			matches = append(matches, SpotMatch{SpotID: spotID, Title: brief.Title})
		}
	}
	return matches, nil
}
