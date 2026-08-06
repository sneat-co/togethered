package models4togd

import "testing"

func TestCompetitionSchedulingRequestKeyIsStableAndRootNamespaced(t *testing.T) {
	first := NewCompetitionSchedulingRequestKey("competios-command-1")
	replay := NewCompetitionSchedulingRequestKey("competios-command-1")
	different := NewCompetitionSchedulingRequestKey("competios-command-2")
	if first.String() != replay.String() {
		t.Fatalf("same command key = %q, replay = %q", first, replay)
	}
	if first.String() == different.String() {
		t.Fatalf("different command keys collide: %q", first)
	}
	if want := "ext/togethered/competitionSchedulingRequests/"; len(first.String()) <= len(want) || first.String()[:len(want)] != want {
		t.Fatalf("request key = %q, want root namespaced prefix %q", first, want)
	}
	entry := NewCompetitionSchedulingRequestEntry("competios-command-1")
	if entry.ID == "" || entry.Key.String() != first.String() || entry.Data == nil {
		t.Fatalf("request entry = %#v, want initialized stable entry", entry)
	}
}
