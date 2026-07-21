package facade4togd

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/gosimple/slug"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/logus"
	"github.com/strongo/validation"
)

type CreateSpotRequest struct {
	ID string `json:"id,omitempty"`
	models4togd.SpotBrief
	Activities []string `json:"activities,omitempty"`
	Timezone   string   `json:"timezone,omitempty"`
}

func (v *CreateSpotRequest) Validate() error {
	if v.Title == "" {
		return validation.NewErrRequestIsMissingRequiredField("title")
	}
	return nil
}

// CreateSpot creates a spot (or matches an existing one via the spotCodes
// slug registry) and favorites it for the calling user. For a NEW spot it
// also ensures the spot's own space exists via the SpotSpaceEnsurer port
// (create-if-absent, idempotent) — spot-scoped records live inside that
// space. Analytics stays host-side (eventius precedent).
func (f Facade) CreateSpot(ctx context.Context, userID string, r CreateSpotRequest) (spot models4togd.SpotEntry, togdUser *models4togd.UserTogetheredEntry, err error) {
	if err = r.Validate(); err != nil {
		return
	}
	var userBrief UserBrief
	if userBrief, err = f.users.GetUserBrief(ctx, userID); err != nil {
		err = fmt.Errorf("user record not found: %w", err)
		return
	}
	var createdNewSpot bool
	err = f.runUserExtWorker(ctx, userID,
		func(ctx context.Context, tx dal.ReadwriteTransaction, params *userExtWorkerParams) error {
			spot, togdUser, createdNewSpot, err = createSpotWorker(ctx, tx, userID, userBrief, r)
			return err
		})
	if err == nil && createdNewSpot {
		// The spot's own space (SpaceTypeSpot, spot~{spotID}) is host-owned;
		// creating it crosses the SpotSpaceEnsurer port.
		if _, err = f.spotSpaces.EnsureSpotSpace(ctx, spot.ID); err != nil {
			err = fmt.Errorf("spot %s created but failed to ensure its spot space: %w", spot.ID, err)
			return
		}
	}
	return
}

func getCountryID(country string) string { // TODO: use some dictionary!
	country = strings.ToLower(country)
	if len(country) == 2 {
		return country
	}
	switch country {
	case "ireland", "republic of ireland", "ireland, republic of":
		return "ie"
	case "usa", "united states", "united states of america":
		return "usa"
	case "united kingdom":
		return "uk"
	}
	return country
}

func getState(state string) string {
	if len(state) == 2 {
		return strings.ToUpper(state)
	}
	s := strings.ToLower(state)
	if strings.HasPrefix(s, "co.") {
		return strings.TrimSpace(state[3:])
	}
	if strings.HasPrefix(s, "co ") {
		return strings.TrimSpace(state[3:])
	}
	return state
}

func createSpotWorker(ctx context.Context, tx dal.ReadwriteTransaction, uid string, userBrief UserBrief, r CreateSpotRequest) (
	spot models4togd.SpotEntry,
	togetheredUser *models4togd.UserTogetheredEntry,
	createdNewSpot bool,
	err error,
) {
	togetheredUser = models4togd.NewUserTogetheredEntry(uid)

	if err = tx.Get(ctx, togetheredUser.Record); err != nil && !record.IsNotFound(err) {
		return
	}
	if r.Timezone == "" && userBrief.IanaTimezone != "" {
		r.Timezone = userBrief.IanaTimezone
	}

	if togetheredUser.Record.Exists() {
		if err = togetheredUser.Data.Validate(); err != nil {
			err = fmt.Errorf("togetheredUser.Data loaded from DB is invalid (id=%s): %w",
				togetheredUser.ID, err)
			return
		}
	}

	r.Country = getCountryID(r.Country)
	r.State = getState(r.State)

	locItems := make([]string, 0, 3)
	if r.City != "" && !strings.Contains(r.Title, r.City) {
		locItems = append(locItems, r.City)
	}
	if r.State != "" && !strings.Contains(r.Title, r.State) {
		locItems = append(locItems, r.State)
	}
	if r.Country != "" {
		locItems = append(locItems, r.Country)
	}

	idItems := make([]string, 0, 3)

	if r.City != "" && !strings.Contains(r.Title, r.City) {
		idItems = append(idItems, r.City)
		locItems = locItems[1:]
	}
	requestSpotBase := r.SpotBase
	requestSpotBase.Activities = nil

	var spotCode models4togd.SpotCodeEntry

	for { // Try to find a matching spot
		spotCode = models4togd.NewSpotCodeEntry(slug.Make(r.Title + " " + strings.Join(idItems, "-")))

		if err = tx.Get(ctx, spotCode.Record); err != nil {
			if record.IsNotFound(err) {
				spot = models4togd.SpotEntry{}
				break
			}
			return
		}

		spot = models4togd.NewSpotEntry(spotCode.Data.SpotID)
		if err = tx.Get(ctx, spot.Record); err != nil {
			err = fmt.Errorf("spot code record with ID=%s reference unexisting spot record with spotID=%s", spotCode.ID, spotCode.ID)
			return
		}

		exisingSpotBase := spot.Data.SpotBase
		exisingSpotBase.Activities = nil

		if exisingSpotBase.Equal(requestSpotBase) {
			break // Matched spot
		}
		if len(locItems) == 0 {
			break
		} else { // Prepare for a new spot ID slug
			idItems = append(idItems, locItems[0])
			locItems = locItems[1:]
		}
	}

	if spot.Record != nil && spot.Record.Exists() {
		logus.Infof(ctx, "spot record already exists: %s", spot.ID)
		var newActivities []string
		for _, activity := range r.Activities {
			activity = strings.ToLower(strings.TrimSpace(activity))
			if !slices.Contains(spot.Data.Activities, activity) {
				newActivities = append(newActivities, activity)
			}
		}
		if len(newActivities) > 0 {
			if err = tx.Update(ctx, spot.Key, []update.Update{
				update.ByFieldName("activities", append(spot.Data.Activities, newActivities...)),
			}); err != nil {
				err = fmt.Errorf("failed to update spot record: %w", err)
				return
			}
			spot.Data.Activities = append(spot.Data.Activities, newActivities...)
		}
	} else { // This is the expected normal behavior
		// The spot's key path contains the spot ID (its own space), so the ID
		// is generated up front rather than by an incomplete-key insert.
		spot = models4togd.NewSpotEntry(newSpotID())
		spot.Data.Title = r.Title
		spot.Data.Activities = r.Activities
		spot.Data.WithLocationFields = r.WithLocationFields
		if spot.Data.Emoji == "" {
			spot.Data.Emoji = spot.Data.GetEmoji()
		}
		//
		spot.Data.CreatedBy = uid
		spot.Data.CreatedAt = time.Now()

		if r.Timezone != "" {
			var tzLoc *time.Location
			if tzLoc, err = time.LoadLocation(r.Timezone); err != nil {
				return
			}
			if _, err = spot.Data.SetTimezone(tzLoc); err != nil {
				err = fmt.Errorf("failed to set timezone to '%s': %w", r.Timezone, err)
				return
			}
		}

		if err = tx.Insert(ctx, spot.Record); err != nil {
			err = fmt.Errorf("failed to insert spot record: %w", err)
			return
		}
		createdNewSpot = true
		logus.Infof(ctx, "spot record inserted: ID=%s, title: %s", spot.ID, spot.Data.Title)

		spotCode.Data.SpotID = spot.ID
		if err = tx.Insert(ctx, spotCode.Record); err != nil {
			return
		}
	}

	if togetheredUser.Data.Spots == nil {
		togetheredUser.Data.Spots = make(map[string]*models4togd.SpotBrief, 1)
	}
	togetheredUser.Data.Spots[spot.ID] = &models4togd.SpotBrief{
		SpotBase:   spot.Data.CloneBase(),
		IsFavorite: true,
	}

	if err = togetheredUser.Data.Validate(); err != nil {
		err = fmt.Errorf("togetheredUser data is not valid: %w", err)
		return
	}
	if togetheredUser.Record.Exists() {
		if err = tx.Update(ctx, togetheredUser.Key, []update.Update{
			update.ByFieldPath([]string{"spots", spot.ID}, togetheredUser.Data.Spots[spot.ID]),
		}); err != nil {
			err = fmt.Errorf("failed to update togetheredUser: %w", err)
			return
		}
	} else if err = tx.Insert(ctx, togetheredUser.Record); err != nil {
		err = fmt.Errorf("failed to insert togetheredUser: %w", err)
		return
	}

	return
}

type SpotRequest struct {
	SpotID string `json:"spotID"`
}

type RemoveSpotFromFavoritesRequest SpotRequest
type AddSpotToFavoritesRequest SpotRequest

func (f Facade) AddSpot(ctx context.Context, userID string, request AddSpotToFavoritesRequest) (spot models4togd.SpotEntry, togdUser *models4togd.UserTogetheredEntry, err error) {
	err = f.runUserExtWorker(ctx, userID,
		func(ctx context.Context, tx dal.ReadwriteTransaction, params *userExtWorkerParams) error {
			spot, err = addSpotToFavoritesWorker(ctx, tx, params, request)
			togdUser = params.UserExt
			return err
		})
	return
}

func addSpotToFavoritesWorker(ctx context.Context, tx dal.ReadwriteTransaction, params *userExtWorkerParams, request AddSpotToFavoritesRequest) (spot models4togd.SpotEntry, err error) {
	if spot, err = getSpotAndTogdUserRecords(ctx, tx, request.SpotID, *params.UserExt); err != nil {
		return
	}
	if _, ok := params.UserExt.Data.Spots[request.SpotID]; !ok {
		brief := &models4togd.SpotBrief{
			SpotBase: spot.Data.SpotBase,
		}
		if params.UserExt.Data.Spots == nil {
			params.UserExt.Data.Spots = make(map[string]*models4togd.SpotBrief, 1)
		}
		params.UserExt.Data.Spots[request.SpotID] = brief
		params.UserExt.Record.MarkAsChanged()
		params.UserExtUpdates = append(params.UserExtUpdates, update.ByFieldPath([]string{"spots", spot.ID}, brief))
	}
	return
}

func getSpotAndTogdUserRecords(
	ctx context.Context, tx dal.ReadwriteTransaction,
	spotID string, togdUser models4togd.UserTogetheredEntry,
) (
	spot models4togd.SpotEntry, err error,
) {
	spot = models4togd.NewSpotEntry(spotID)

	records := []record.Record{spot.Record, togdUser.Record}

	if err = tx.GetMulti(ctx, records); err != nil {
		return
	}
	if err = record.AnyRecordWithError(records...); err != nil {
		return
	}
	return
}

func (f Facade) RemoveSpotFromFavorites(ctx context.Context, userID string, request RemoveSpotFromFavoritesRequest) (spot models4togd.SpotEntry, togdUser models4togd.UserTogetheredEntry, err error) {
	err = f.runUserExtWorker(ctx, userID,
		func(ctx context.Context, tx dal.ReadwriteTransaction, params *userExtWorkerParams) error {
			spot, err = removeSpotFromFavoritesWorker(ctx, tx, params, request)
			togdUser = *params.UserExt
			return err
		})
	return
}

func removeSpotFromFavoritesWorker(ctx context.Context, tx dal.ReadwriteTransaction, params *userExtWorkerParams, request RemoveSpotFromFavoritesRequest) (spot models4togd.SpotEntry, err error) {
	if spot, err = getSpotAndTogdUserRecords(ctx, tx, request.SpotID, *params.UserExt); err != nil {
		return
	}
	if _, ok := params.UserExt.Data.Spots[request.SpotID]; ok {
		delete(params.UserExt.Data.Spots, request.SpotID)
		params.UserExt.Record.MarkAsChanged()
		params.UserExtUpdates = append(params.UserExtUpdates, update.ByFieldPath([]string{"spots", spot.ID}, update.DeleteField))
	}
	return
}

func (f Facade) SetSpotTimezone(ctx context.Context, spotID string, tzLoc *time.Location) (spot models4togd.SpotEntry, err error) {
	if spotID == "" {
		err = validation.NewErrBadRequestFieldValue("spotID", "must not be empty")
		return
	}
	if tzLoc == nil {
		err = validation.NewErrBadRequestFieldValue("tzLoc", "must not be empty")
		return
	}
	spot = models4togd.NewSpotEntry(spotID)
	err = f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) (err error) {
		if err = tx.Get(ctx, spot.Record); err != nil {
			return err
		}
		var updates []update.Update
		if updates, err = spot.Data.SetTimezone(tzLoc); err != nil {
			return
		}
		if len(updates) == 0 {
			return
		}
		if err = spot.Data.Validate(); err != nil {
			return
		}
		spot.Record.MarkAsChanged()
		if err = tx.Update(ctx, spot.Key, updates); err != nil {
			return
		}
		return
	})
	return
}
