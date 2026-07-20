package delayed4togd

import (
	"context"
	"testing"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/models4togd"
)

func TestIsMaterialChange(t *testing.T) {
	baseBase := models4togd.IntentBase{
		Likelihood:  models4togd.LikelihoodMaybe,
		TimeArrival: "10:00",
		Activities:  []string{"run"},
	}

	tests := []struct {
		name         string
		newBase      models4togd.IntentBase
		oldDate      string
		newDate      string
		oldSpotID    string
		newSpotID    string
		wantMaterial bool
		wantRaised   bool
		wantDate     bool
		wantArrival  bool
		wantActs     bool
		wantSpot     bool
	}{
		{
			name:         "no change",
			newBase:      baseBase,
			oldDate:      "2025-08-01",
			newDate:      "2025-08-01",
			oldSpotID:    "sp1",
			newSpotID:    "sp1",
			wantMaterial: false,
		},
		{
			name:         "likelihood raised",
			newBase:      models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00", Activities: []string{"run"}},
			oldDate:      "2025-08-01",
			newDate:      "2025-08-01",
			oldSpotID:    "sp1",
			newSpotID:    "sp1",
			wantMaterial: true,
			wantRaised:   true,
		},
		{
			name:         "likelihood lowered is NOT material",
			newBase:      models4togd.IntentBase{Likelihood: models4togd.LikelihoodUnlikely, TimeArrival: "10:00", Activities: []string{"run"}},
			oldDate:      "2025-08-01",
			newDate:      "2025-08-01",
			oldSpotID:    "sp1",
			newSpotID:    "sp1",
			wantMaterial: false,
			wantRaised:   false,
		},
		{
			name:         "date changed",
			newBase:      baseBase,
			oldDate:      "2025-08-01",
			newDate:      "2025-08-02",
			oldSpotID:    "sp1",
			newSpotID:    "sp1",
			wantMaterial: true,
			wantDate:     true,
		},
		{
			name:         "arrival changed",
			newBase:      models4togd.IntentBase{Likelihood: models4togd.LikelihoodMaybe, TimeArrival: "11:00", Activities: []string{"run"}},
			oldDate:      "2025-08-01",
			newDate:      "2025-08-01",
			oldSpotID:    "sp1",
			newSpotID:    "sp1",
			wantMaterial: true,
			wantArrival:  true,
		},
		{
			name:         "activities changed",
			newBase:      models4togd.IntentBase{Likelihood: models4togd.LikelihoodMaybe, TimeArrival: "10:00", Activities: []string{"swim"}},
			oldDate:      "2025-08-01",
			newDate:      "2025-08-01",
			oldSpotID:    "sp1",
			newSpotID:    "sp1",
			wantMaterial: true,
			wantActs:     true,
		},
		{
			name:         "spot changed",
			newBase:      baseBase,
			oldDate:      "2025-08-01",
			newDate:      "2025-08-01",
			oldSpotID:    "sp1",
			newSpotID:    "sp2",
			wantMaterial: true,
			wantSpot:     true,
		},
		{
			name:         "note changed is NOT material",
			newBase:      models4togd.IntentBase{Likelihood: models4togd.LikelihoodMaybe, TimeArrival: "10:00", Activities: []string{"run"}, Note: "new note"},
			oldDate:      "2025-08-01",
			newDate:      "2025-08-01",
			oldSpotID:    "sp1",
			newSpotID:    "sp1",
			wantMaterial: false,
		},
		{
			name:         "visibility changed is NOT material",
			newBase:      models4togd.IntentBase{Likelihood: models4togd.LikelihoodMaybe, TimeArrival: "10:00", Activities: []string{"run"}, Visibility: "circle"},
			oldDate:      "2025-08-01",
			newDate:      "2025-08-01",
			oldSpotID:    "sp1",
			newSpotID:    "sp1",
			wantMaterial: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cf, material := IsMaterialChange(baseBase, tc.newBase, tc.oldDate, tc.newDate, tc.oldSpotID, tc.newSpotID)
			if material != tc.wantMaterial {
				t.Errorf("material = %v, want %v", material, tc.wantMaterial)
			}
			if cf.LikelihoodRaised != tc.wantRaised {
				t.Errorf("LikelihoodRaised = %v, want %v", cf.LikelihoodRaised, tc.wantRaised)
			}
			if cf.DateChanged != tc.wantDate {
				t.Errorf("DateChanged = %v, want %v", cf.DateChanged, tc.wantDate)
			}
			if cf.ArrivalChanged != tc.wantArrival {
				t.Errorf("ArrivalChanged = %v, want %v", cf.ArrivalChanged, tc.wantArrival)
			}
			if cf.ActivitiesChanged != tc.wantActs {
				t.Errorf("ActivitiesChanged = %v, want %v", cf.ActivitiesChanged, tc.wantActs)
			}
			if cf.SpotChanged != tc.wantSpot {
				t.Errorf("SpotChanged = %v, want %v", cf.SpotChanged, tc.wantSpot)
			}
		})
	}
}

func TestLikelihoodOrdinal(t *testing.T) {
	tests := []struct {
		l    models4togd.Likelihood
		want int
	}{
		{models4togd.LikelihoodNo, 0},
		{models4togd.LikelihoodUnlikely, 1},
		{models4togd.LikelihoodMaybe, 2},
		{models4togd.LikelihoodLikely, 3},
		{models4togd.LikelihoodYes, 4},
		{"unknown", -1},
	}
	for _, tc := range tests {
		got := LikelihoodOrdinal(tc.l)
		if got != tc.want {
			t.Errorf("LikelihoodOrdinal(%q) = %d, want %d", tc.l, got, tc.want)
		}
	}
}

func TestProcessIntentCreated_LikelihoodUnlikely(t *testing.T) {
	// SYS-NTF-020: "unlikely" likelihood should skip fan-out, returning nil
	db := sneatcoretesting.NewMemoryDB()
	seedIntent(t, db, "spot1", "intent-unlikely", &models4togd.IntentDbo{
		SpotID: "spot1",
		UserID: "user1",
		IntentBase: models4togd.IntentBase{
			Likelihood:  models4togd.LikelihoodUnlikely,
			Activities:  []string{"run"},
			TimeArrival: "10:00",
		},
	})
	err := ProcessIntentCreated(context.Background(), db, &fakeSender{}, "spot1", "intent-unlikely")
	if err != nil {
		t.Errorf("expected nil for unlikely intent, got: %v", err)
	}
}

func TestProcessIntentCreated_LikelihoodNo(t *testing.T) {
	// SYS-NTF-020: "no" likelihood should skip fan-out
	db := sneatcoretesting.NewMemoryDB()
	seedIntent(t, db, "spot1", "intent-no", &models4togd.IntentDbo{
		SpotID: "spot1",
		UserID: "user1",
		IntentBase: models4togd.IntentBase{
			Likelihood:  models4togd.LikelihoodNo,
			Activities:  []string{"run"},
			TimeArrival: "10:00",
		},
	})
	err := ProcessIntentCreated(context.Background(), db, &fakeSender{}, "spot1", "intent-no")
	if err != nil {
		t.Errorf("expected nil for no likelihood, got: %v", err)
	}
}

func TestActivitiesEqual(t *testing.T) {
	if !activitiesEqual(nil, nil) {
		t.Error("nil slices should be equal")
	}
	if !activitiesEqual([]string{"run"}, []string{"run"}) {
		t.Error("same slices should be equal")
	}
	if activitiesEqual([]string{"run"}, []string{"swim"}) {
		t.Error("different activities should not be equal")
	}
	if activitiesEqual([]string{"run"}, []string{"run", "swim"}) {
		t.Error("different lengths should not be equal")
	}
}
