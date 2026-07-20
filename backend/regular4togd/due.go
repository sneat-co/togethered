// Package regular4togd holds the DECISION logic for the recurring-activity
// horizon job (SYS-SCH-010/040/050): it expands each active recurring activity
// over the notify horizon in the spot's timezone (via ports), materialises the
// spot-day, creates provisional intents for active non-paused members at their
// defaults, and emits one occurrence notice per member — idempotently.
//
// It composes with facade4togd (SetIntent path for provisional intents,
// RegularScheduleStore + OccurrenceExpander ports) and delayed4togd
// (NotificationSender). The queue mechanics (the daily per-tz sweep trigger,
// delayed-func registration) are bot delivery/composition; the delivery handler calls
// ProcessRegularOccurrences.
//
// This package deliberately does NOT re-implement recurrence math or DST: the
// OccurrenceExpander port returns the resolved instants (calendarius.Occurrences
// wall-clock IANA semantics, recurring-activities.md §4). The pure helpers here
// only reason about DUE-ness relative to those returned instants.
package regular4togd

import "time"

// LateThreshold is the T-2h window inside which a materialised occurrence is
// marked "late": a missed-run catch-up still generates occurrences that are
// already within T-2h, but reminders are not compressed below it (SYS-SCH-010).
const LateThreshold = 2 * time.Hour

// isDue reports whether an occurrence starting at start should be materialised
// by a sweep running at now, given the notify horizon. An occurrence is due when
// its start is within [now, now+horizon] — i.e. inside the horizon and not yet
// past. Past-but-still-future-day occurrences (start already elapsed) are NOT
// due: nothing to notify for a spot-day whose slot time already passed.
//
// horizon is typically 48h (recurring-activities.md overlay notifyHorizonHours).
func isDue(now, start time.Time, horizon time.Duration) bool {
	if start.Before(now) {
		return false // already started/elapsed — no forward notice
	}
	return !start.After(now.Add(horizon))
}

// isLate reports whether an occurrence starting at start is inside the T-2h
// late window relative to now (a missed-run catch-up materialising close to the
// slot time). Used to stamp the processed marker's Late flag (SYS-SCH-010).
func isLate(now, start time.Time) bool {
	if start.Before(now) {
		return true // already elapsed but still being materialised → late
	}
	return start.Sub(now) <= LateThreshold
}

// horizonEnd returns the far edge of the expansion window: now + horizon.
func horizonEnd(now time.Time, horizon time.Duration) time.Time {
	return now.Add(horizon)
}
