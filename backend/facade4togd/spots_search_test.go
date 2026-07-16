package facade4togd

import (
	"context"
	"testing"

	"github.com/sneat-co/togethered/backend/models4togd"
)

func TestSearchSpotsByTitlePrefix_Found(t *testing.T) {
	f := newMemFacade()
	f.users.briefs["u1"] = UserBrief{FullName: "User One"}

	// Seed: create a spot + add it to the user's togd record
	ctx := context.Background()
	spot, _, err := f.CreateSpot(ctx, "u1", CreateSpotRequest{SpotBrief: models4togd.SpotBrief{SpotBase: models4togd.SpotBase{Title: "Lahinch Beach"}}})
	if err != nil {
		t.Fatalf("CreateSpot: %v", err)
	}

	matches, err := f.SearchSpotsByTitlePrefix(ctx, "u1", "lahinch")
	if err != nil {
		t.Fatalf("SearchSpotsByTitlePrefix: %v", err)
	}
	if len(matches) != 1 {
		t.Fatalf("expected 1 match, got %d: %+v", len(matches), matches)
	}
	if matches[0].SpotID != spot.ID {
		t.Errorf("expected spotID %s, got %s", spot.ID, matches[0].SpotID)
	}
	if matches[0].Title != "Lahinch Beach" {
		t.Errorf("expected title %q, got %q", "Lahinch Beach", matches[0].Title)
	}
}

func TestSearchSpotsByTitlePrefix_NoUser(t *testing.T) {
	f := newMemFacade()
	// User has no togd record → return empty list (not an error)
	matches, err := f.SearchSpotsByTitlePrefix(context.Background(), "u1", "lahinch")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 0 {
		t.Errorf("expected 0 matches, got %d", len(matches))
	}
}

func TestSearchSpotsByTitlePrefix_NoMatch(t *testing.T) {
	f := newMemFacade()
	f.users.briefs["u1"] = UserBrief{FullName: "User One"}
	if _, _, err := f.CreateSpot(context.Background(), "u1", CreateSpotRequest{SpotBrief: models4togd.SpotBrief{SpotBase: models4togd.SpotBase{Title: "Doolin"}}}); err != nil {
		t.Fatalf("CreateSpot: %v", err)
	}
	matches, err := f.SearchSpotsByTitlePrefix(context.Background(), "u1", "lahinch")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 0 {
		t.Errorf("expected 0 matches, got %d", len(matches))
	}
}
