package regular4togd

import (
	"testing"
	"time"
)

func TestIsDue(t *testing.T) {
	now := time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC)
	const h = 48 * time.Hour
	cases := []struct {
		name  string
		start time.Time
		want  bool
	}{
		{"already elapsed", now.Add(-time.Hour), false},
		{"exactly now", now, true},
		{"within horizon", now.Add(24 * time.Hour), true},
		{"at horizon edge", now.Add(h), true},
		{"beyond horizon", now.Add(h + time.Minute), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isDue(now, c.start, h); got != c.want {
				t.Errorf("isDue(start=now%+v) = %v, want %v", c.start.Sub(now), got, c.want)
			}
		})
	}
}

func TestIsLate(t *testing.T) {
	now := time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		start time.Time
		want  bool
	}{
		{"already elapsed", now.Add(-time.Minute), true},
		{"within T-2h", now.Add(time.Hour), true},
		{"exactly at T-2h edge", now.Add(LateThreshold), true},
		{"beyond T-2h", now.Add(LateThreshold + time.Minute), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isLate(now, c.start); got != c.want {
				t.Errorf("isLate(start=now%+v) = %v, want %v", c.start.Sub(now), got, c.want)
			}
		})
	}
}

func TestHorizonEnd(t *testing.T) {
	now := time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC)
	if got, want := horizonEnd(now, 48*time.Hour), now.Add(48*time.Hour); !got.Equal(want) {
		t.Errorf("horizonEnd = %v, want %v", got, want)
	}
}
