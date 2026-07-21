package models4togd

import (
	dalrecord "github.com/dal-go/record"
	"github.com/strongo/strongoapp/with"
	"github.com/strongo/validation"
	"time"
)

// Occurrence processing idempotency (SYS-SCH-010: "idempotent by (happeningID,
// date)"; occurrence notices idempotent per (scheduleRef, date, userID)).
//
// Two record kinds make the horizon job (delayed4togd.ProcessRegularOccurrences)
// idempotent and crash-safe:
//
//   - RegularOccurrenceProcessedDbo — one per (happeningID, date): "this
//     occurrence's spot-day has been materialised and its provisional intents
//     created". Keyed occ~{happeningID}@{date}. Re-runs skip already-processed
//     occurrences (regeneration-safe).
//   - RegularOccurrenceNoticeDbo — one per (happeningID, date, userID): "this
//     member has already been sent the occurrence notice". Prevents double
//     pinging a member across retries (SYS-NTF-040 spirit).
//
// Both live in the spot space alongside the intents they concern.

const (
	// RegularOccurrencesCollection holds per-occurrence "processed" markers.
	RegularOccurrencesCollection = "regularOccurrences"
	// RegularNoticesCollection holds per-(occurrence,member) notice markers.
	RegularNoticesCollection = "regularNotices"
)

// RegularOccurrenceProcessedDbo marks an occurrence (happeningID, date) as
// materialised. It records the horizon-job run time and whether the run was
// late (inside T-2h, SYS-SCH-010 "marked late").
type RegularOccurrenceProcessedDbo struct {
	HappeningID string `json:"happeningID" firestore:"happeningID"`
	SpotID      string `json:"spotID" firestore:"spotID"`
	// Date is the occurrence date (yyyy-mm-dd, spot tz).
	Date string `json:"date" firestore:"date"`
	// Late is true when the occurrence was materialised inside T-2h of its
	// start (a missed-run catch-up), per SYS-SCH-010.
	Late bool `json:"late,omitempty" firestore:"late,omitempty"`
	with.CreatedAtField
}

// Validate validates the processed-marker record.
func (v *RegularOccurrenceProcessedDbo) Validate() error {
	if v.HappeningID == "" {
		return validation.NewErrRecordIsMissingRequiredField("happeningID")
	}
	if v.SpotID == "" {
		return validation.NewErrRecordIsMissingRequiredField("spotID")
	}
	if v.Date == "" {
		return validation.NewErrRecordIsMissingRequiredField("date")
	}
	if _, err := time.Parse(time.DateOnly, v.Date); err != nil {
		return validation.NewErrBadRecordFieldValue("date", err.Error())
	}
	return v.CreatedAtField.Validate()
}

// RegularOccurrenceProcessedID builds the natural key ID for a processed marker.
func RegularOccurrenceProcessedID(happeningID, date string) string {
	return happeningID + "@" + date
}

type RegularOccurrenceProcessedEntry = dalrecord.DataWithID[string, *RegularOccurrenceProcessedDbo]

// NewRegularOccurrenceProcessedKey returns the key of a processed marker inside
// the spot space: /spaces/spot~{spotID}/ext/togethered/regularOccurrences/{happeningID@date}.
func NewRegularOccurrenceProcessedKey(spotID, happeningID, date string) *dalrecord.Key {
	id := RegularOccurrenceProcessedID(happeningID, date)
	return dalrecord.NewKeyWithParentAndID(NewSpotExtKey(spotID), RegularOccurrencesCollection, id)
}

// NewRegularOccurrenceProcessedEntry returns an entry for a processed marker.
func NewRegularOccurrenceProcessedEntry(spotID, happeningID, date string) RegularOccurrenceProcessedEntry {
	id := RegularOccurrenceProcessedID(happeningID, date)
	key := NewRegularOccurrenceProcessedKey(spotID, happeningID, date)
	return dalrecord.NewDataWithID(id, key, new(RegularOccurrenceProcessedDbo))
}

// RegularOccurrenceNoticeDbo marks that a member has been sent the occurrence
// notice for one (happeningID, date). Its presence makes notice delivery
// idempotent per (scheduleRef, date, userID).
type RegularOccurrenceNoticeDbo struct {
	HappeningID string `json:"happeningID" firestore:"happeningID"`
	Date        string `json:"date" firestore:"date"`
	UserID      string `json:"userID" firestore:"userID"`
	// IntentID is the provisional intent the notice concerns.
	IntentID string `json:"intentID" firestore:"intentID"`
	with.CreatedAtField
}

// Validate validates the notice-marker record.
func (v *RegularOccurrenceNoticeDbo) Validate() error {
	if v.HappeningID == "" {
		return validation.NewErrRecordIsMissingRequiredField("happeningID")
	}
	if v.Date == "" {
		return validation.NewErrRecordIsMissingRequiredField("date")
	}
	if v.UserID == "" {
		return validation.NewErrRecordIsMissingRequiredField("userID")
	}
	if v.IntentID == "" {
		return validation.NewErrRecordIsMissingRequiredField("intentID")
	}
	return v.CreatedAtField.Validate()
}

// RegularOccurrenceNoticeID builds the natural key ID for a notice marker,
// unique per (happeningID, date, userID).
func RegularOccurrenceNoticeID(happeningID, date, userID string) string {
	return happeningID + "@" + date + "#" + userID
}

type RegularOccurrenceNoticeEntry = dalrecord.DataWithID[string, *RegularOccurrenceNoticeDbo]

// NewRegularOccurrenceNoticeKey returns the key of a notice marker inside the
// spot space: /spaces/spot~{spotID}/ext/togethered/regularNotices/{happeningID@date#userID}.
func NewRegularOccurrenceNoticeKey(spotID, happeningID, date, userID string) *dalrecord.Key {
	id := RegularOccurrenceNoticeID(happeningID, date, userID)
	return dalrecord.NewKeyWithParentAndID(NewSpotExtKey(spotID), RegularNoticesCollection, id)
}

// NewRegularOccurrenceNoticeEntry returns an entry for a notice marker.
func NewRegularOccurrenceNoticeEntry(spotID, happeningID, date, userID string) RegularOccurrenceNoticeEntry {
	id := RegularOccurrenceNoticeID(happeningID, date, userID)
	key := NewRegularOccurrenceNoticeKey(spotID, happeningID, date, userID)
	return dalrecord.NewDataWithID(id, key, new(RegularOccurrenceNoticeDbo))
}
