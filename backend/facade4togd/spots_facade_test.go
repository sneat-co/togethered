package facade4togd

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/mocks/mock_dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/models4togd"
	"go.uber.org/mock/gomock"
)

// TestCreateSpot_ValidationError exercises the validate error path.
func TestCreateSpot_ValidationError(t *testing.T) {
	f := newMemFacade()
	if _, _, err := f.CreateSpot(context.Background(), "u1", CreateSpotRequest{}); err == nil {
		t.Error("expected validation error for empty title, got nil")
	}
}

// TestCreateSpot_UserNotFound exercises the UserBriefProvider error path.
func TestCreateSpot_UserNotFound(t *testing.T) {
	f := newMemFacade()
	req := CreateSpotRequest{}
	req.Title = "My Spot"
	if _, _, err := f.CreateSpot(context.Background(), "unknown-user", req); err == nil {
		t.Error("expected error for unknown user, got nil")
	}
}

// TestCreateSpot_Success exercises the create spot success path, including
// the SpotSpaceEnsurer call for the new spot.
func TestCreateSpot_Success(t *testing.T) {
	f := newMemFacade()

	req := CreateSpotRequest{}
	req.Title = "My Spot"
	req.Activities = []string{"run"}

	spot, togdUser, err := f.CreateSpot(context.Background(), "u1", req)
	if err != nil {
		t.Fatalf("CreateSpot: %v", err)
	}
	if spot.ID == "" {
		t.Error("expected non-empty spot ID")
	}
	if togdUser == nil {
		t.Error("expected non-nil togdUser")
	}
	if len(f.spotSpaces.ensured) != 1 || f.spotSpaces.ensured[0] != spot.ID {
		t.Errorf("expected EnsureSpotSpace(%q), got %v", spot.ID, f.spotSpaces.ensured)
	}
	// The spot record lives at the spot space's module doc.
	if s := spot.Key.String(); s != "spaces/spot~"+spot.ID+"/ext/togethered" {
		t.Errorf("spot key = %q", s)
	}
}

// TestCreateSpot_EnsureSpotSpaceError surfaces the port failure.
func TestCreateSpot_EnsureSpotSpaceError(t *testing.T) {
	f := newMemFacade()
	f.spotSpaces.err = errors.New("space creation failed")

	req := CreateSpotRequest{}
	req.Title = "My Spot"
	if _, _, err := f.CreateSpot(context.Background(), "u1", req); err == nil {
		t.Error("expected error from failing SpotSpaceEnsurer, got nil")
	}
}

// TestCreateSpot_WithTimezone exercises the timezone branch.
func TestCreateSpot_WithTimezone(t *testing.T) {
	f := newMemFacade()

	req := CreateSpotRequest{Timezone: "Europe/Dublin"}
	req.Title = "Spot with TZ"

	spot, _, err := f.CreateSpot(context.Background(), "u1", req)
	if err != nil {
		t.Fatalf("CreateSpot with timezone: %v", err)
	}
	if spot.Data.Timezone == nil || spot.Data.Timezone.Iana != "Europe/Dublin" {
		t.Errorf("spot timezone = %+v", spot.Data.Timezone)
	}
}

// TestCreateSpot_UserTimezoneFallback uses the user's timezone from the brief.
func TestCreateSpot_UserTimezoneFallback(t *testing.T) {
	f := newMemFacade()
	f.users.briefs["u1"] = UserBrief{FullName: "User One", IanaTimezone: "Europe/Dublin"}

	req := CreateSpotRequest{}
	req.Title = "Spot from user tz"

	spot, _, err := f.CreateSpot(context.Background(), "u1", req)
	if err != nil {
		t.Fatalf("CreateSpot: %v", err)
	}
	if spot.Data.Timezone == nil || spot.Data.Timezone.Iana != "Europe/Dublin" {
		t.Errorf("spot timezone = %+v, want user's Europe/Dublin", spot.Data.Timezone)
	}
}

// TestCreateSpot_InvalidTimezone exercises the time.LoadLocation error branch.
func TestCreateSpot_InvalidTimezone(t *testing.T) {
	f := newMemFacade()

	req := CreateSpotRequest{Timezone: "Not/A_Real_Timezone_XYZ"}
	req.Title = "Spot with bad TZ"

	if _, _, err := f.CreateSpot(context.Background(), "u1", req); err == nil {
		t.Error("expected error from time.LoadLocation, got nil")
	}
}

// TestCreateSpot_ExistingSpotWithActivities matches an existing spot via the
// spotCodes registry and merges new activities (no second space ensure).
func TestCreateSpot_ExistingSpotWithActivities(t *testing.T) {
	f := newMemFacade()

	req := CreateSpotRequest{}
	req.Title = "Shared Spot"
	req.Activities = []string{"run"}
	first, _, err := f.CreateSpot(context.Background(), "u1", req)
	if err != nil {
		t.Fatalf("first CreateSpot: %v", err)
	}

	req2 := CreateSpotRequest{}
	req2.Title = "Shared Spot"
	req2.Activities = []string{"swim"}
	second, _, err := f.CreateSpot(context.Background(), "u1", req2)
	if err != nil {
		t.Fatalf("second CreateSpot: %v", err)
	}
	if second.ID != first.ID {
		t.Errorf("expected matched spot %q, got %q", first.ID, second.ID)
	}
	if len(f.spotSpaces.ensured) != 1 {
		t.Errorf("expected 1 EnsureSpotSpace call (new spot only), got %d", len(f.spotSpaces.ensured))
	}
}

// TestCreateSpot_CityInTitle exercises the city-in-title slug branch.
func TestCreateSpot_CityInTitle(t *testing.T) {
	f := newMemFacade()

	req := CreateSpotRequest{}
	req.Title = "Beach Spot"
	req.City = "Dublin"
	req.Country = "Ireland"

	spot, _, err := f.CreateSpot(context.Background(), "u1", req)
	if err != nil {
		t.Fatalf("CreateSpot (city in slug): %v", err)
	}
	if spot.Data.Country != "ie" {
		t.Errorf("country = %q, want normalized 'ie'", spot.Data.Country)
	}
}

// TestCreateSpot_WithState exercises the state normalization branch.
func TestCreateSpot_WithState(t *testing.T) {
	f := newMemFacade()

	req := CreateSpotRequest{}
	req.Title = "State Spot"
	req.State = "co. Galway"

	spot, _, err := f.CreateSpot(context.Background(), "u1", req)
	if err != nil {
		t.Fatalf("CreateSpot (with state): %v", err)
	}
	if spot.Data.State != "Galway" {
		t.Errorf("state = %q, want 'Galway'", spot.Data.State)
	}
}

// TestAddSpot_Success exercises the addSpotToFavoritesWorker path.
func TestAddSpot_Success(t *testing.T) {
	f := newMemFacade()

	req := CreateSpotRequest{}
	req.Title = "My Spot"
	spot, _, err := f.CreateSpot(context.Background(), "u1", req)
	if err != nil {
		t.Fatalf("CreateSpot: %v", err)
	}

	// Adding again covers the already-in-favorites no-op branch too.
	if _, _, err = f.AddSpot(context.Background(), "u1", AddSpotToFavoritesRequest{SpotID: spot.ID}); err != nil {
		t.Fatalf("AddSpot: %v", err)
	}
}

// TestAddSpot_NewFavorite exercises adding a spot the user has not favorited.
func TestAddSpot_NewFavorite(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "sp_new", "New Spot")
	seedTogdUser(t, f.db, "u1")

	if _, _, err := f.AddSpot(context.Background(), "u1", AddSpotToFavoritesRequest{SpotID: "sp_new"}); err != nil {
		t.Fatalf("AddSpot (new favorite): %v", err)
	}
}

// TestRemoveSpotFromFavorites_Success exercises removeSpotFromFavoritesWorker.
func TestRemoveSpotFromFavorites_Success(t *testing.T) {
	f := newMemFacade()

	req := CreateSpotRequest{}
	req.Title = "My Spot"
	spot, _, err := f.CreateSpot(context.Background(), "u1", req)
	if err != nil {
		t.Fatalf("CreateSpot: %v", err)
	}

	if _, _, err = f.RemoveSpotFromFavorites(context.Background(), "u1", RemoveSpotFromFavoritesRequest{SpotID: spot.ID}); err != nil {
		t.Fatalf("RemoveSpotFromFavorites: %v", err)
	}
}

// TestRemoveSpotFromFavorites_SpotNotInFavorites exercises the no-op branch.
func TestRemoveSpotFromFavorites_SpotNotInFavorites(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "sp_not_fav", "Not in Fav")
	seedTogdUser(t, f.db, "u1")

	if _, _, err := f.RemoveSpotFromFavorites(context.Background(), "u1", RemoveSpotFromFavoritesRequest{SpotID: "sp_not_fav"}); err != nil {
		t.Fatalf("RemoveSpotFromFavorites (spot not in favorites): %v", err)
	}
}

// ---- SetSpotTimezone ----

func TestSetSpotTimezone_EmptySpotID(t *testing.T) {
	f := newMemFacade()
	if _, err := f.SetSpotTimezone(context.Background(), "", time.UTC); err == nil {
		t.Error("expected error for empty spotID, got nil")
	}
}

func TestSetSpotTimezone_NilTzLoc(t *testing.T) {
	f := newMemFacade()
	if _, err := f.SetSpotTimezone(context.Background(), "sp1", nil); err == nil {
		t.Error("expected error for nil tzLoc, got nil")
	}
}

func TestSetSpotTimezone_SpotNotFound(t *testing.T) {
	f := newMemFacade()
	if _, err := f.SetSpotTimezone(context.Background(), "missing-spot", time.UTC); err == nil {
		t.Error("expected error for missing spot, got nil")
	}
}

func TestSetSpotTimezone_Success(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "sp1", "Spot")

	loc, err := time.LoadLocation("Europe/Dublin")
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}
	if _, err = f.SetSpotTimezone(context.Background(), "sp1", loc); err != nil {
		t.Fatalf("SetSpotTimezone: %v", err)
	}
}

// TestSetSpotTimezone_NoUpdates exercises the unchanged-timezone no-op branch.
func TestSetSpotTimezone_NoUpdates(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "sp1", "Spot")

	loc, _ := time.LoadLocation("Europe/Dublin")
	if _, err := f.SetSpotTimezone(context.Background(), "sp1", loc); err != nil {
		t.Fatalf("first SetSpotTimezone: %v", err)
	}
	if _, err := f.SetSpotTimezone(context.Background(), "sp1", loc); err != nil {
		t.Fatalf("second SetSpotTimezone (no updates): %v", err)
	}
}

// ---- mock error branches ----

func TestCreateSpotWorker_TogdUserGetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("get error"))

	f := newMockTxFacade(t, mockTx)
	req := CreateSpotRequest{}
	req.Title = "Spot"
	if _, _, err := f.CreateSpot(context.Background(), "u1", req); err == nil {
		t.Error("expected error from Get(togdUser), got nil")
	}
}

func TestCreateSpotWorker_SpotCodeGetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				markNotFound(r) // togdUser: new
				return record.ErrRecordNotFound
			}
			return errors.New("spot code get error")
		}).Times(2)

	f := newMockTxFacade(t, mockTx)
	req := CreateSpotRequest{}
	req.Title = "Spot"
	if _, _, err := f.CreateSpot(context.Background(), "u1", req); err == nil {
		t.Error("expected error from Get(spotCode), got nil")
	}
}

func TestCreateSpotWorker_SpotGetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			switch seq {
			case 1:
				markNotFound(r) // togdUser: new
				return record.ErrRecordNotFound
			case 2:
				// spotCode: found, references a spot
				markFound(r)
				if dbo, ok := r.Data().(*models4togd.SpotCodeDbo); ok {
					dbo.SpotID = "sp1"
				}
				return nil
			default:
				return errors.New("spot get error")
			}
		}).Times(3)

	f := newMockTxFacade(t, mockTx)
	req := CreateSpotRequest{}
	req.Title = "Spot"
	if _, _, err := f.CreateSpot(context.Background(), "u1", req); err == nil {
		t.Error("expected error from Get(spot), got nil")
	}
}

func TestCreateSpotWorker_InsertSpotError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			markNotFound(r) // togdUser new, spotCode not found
			return record.ErrRecordNotFound
		}).Times(2)
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(errors.New("insert spot error"))

	f := newMockTxFacade(t, mockTx)
	req := CreateSpotRequest{}
	req.Title = "Spot"
	if _, _, err := f.CreateSpot(context.Background(), "u1", req); err == nil {
		t.Error("expected error from Insert(spot), got nil")
	}
}

func TestCreateSpotWorker_InsertSpotCodeError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			markNotFound(r)
			return record.ErrRecordNotFound
		}).Times(2)
	insertSeq := 0
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ record.Record, _ ...dal.InsertOption) error {
			insertSeq++
			if insertSeq == 1 {
				return nil // spot insert succeeds
			}
			return errors.New("insert spot code error")
		}).Times(2)

	f := newMockTxFacade(t, mockTx)
	req := CreateSpotRequest{}
	req.Title = "Spot"
	if _, _, err := f.CreateSpot(context.Background(), "u1", req); err == nil {
		t.Error("expected error from Insert(spotCode), got nil")
	}
}

func TestSetSpotTimezone_UpdateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			markFound(r)
			if dbo, ok := r.Data().(*models4togd.SpotDbo); ok {
				dbo.Title = "Spot"
				dbo.CreatedBy = "u1"
				dbo.CreatedAt = time.Now()
			}
			return nil
		})
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("update error"))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.SetSpotTimezone(context.Background(), "sp1", time.UTC); err == nil {
		t.Error("expected error from Update(spot), got nil")
	}
}

func TestSetSpotTimezone_ValidateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			markFound(r)
			// Spot with empty Title → Validate fails after SetTimezone.
			return nil
		})

	f := newMockTxFacade(t, mockTx)
	if _, err := f.SetSpotTimezone(context.Background(), "sp1", time.UTC); err == nil {
		t.Error("expected error from spot.Validate(), got nil")
	}
}
