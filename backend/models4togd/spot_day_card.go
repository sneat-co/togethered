package models4togd

// Package models4togd: SpotDayCard projection registry.
//
// # Versioning: content hash vs monotonic counter
//
// The spec (SYS-CARD-020) says renderedVersion guards no-op edits. We use a
// CONTENT HASH (SHA-256 of the canonical card content bytes, truncated to 16 hex
// chars) for the following reasons:
//
//  1. No-op suppression is inherent: the same content always produces the same
//     hash, so BuildSpotDayCardContent returning identical bytes → hash unchanged
//     → skip Telegram editMessageText → no "message is not modified" error.
//  2. Idempotent restarts: a handler that crashes after computing content but
//     before writing the DB record will re-compute the same hash on retry and
//     correctly detect no-op.
//  3. No monotonic counter required: a counter would require an atomic increment
//     across retries, adding DB round-trips.
//
// The RenderedVersion field stores the hex-encoded hash string (16 chars).
// The zero value "" means "never rendered".
//
// # State machine (§3.3)
//
//	NONE ──/date or first intent──▶ LIVE(msgRef, renderedVersion)
//	LIVE ──domain change──▶ DIRTY ──throttled edit ok──▶ LIVE
//	DIRTY ──edit fails (deleted/too old/no permission)──▶ STALE ──repost──▶ LIVE(new msgRef)
//	LIVE ──date passes──▶ ARCHIVED

import (
	dalrecord "github.com/dal-go/record"
	"github.com/strongo/validation"
	"time"
)

// SpotDayCardState is the lifecycle state of a group card projection.
type SpotDayCardState string

const (
	// CardStateNone is the zero value: the projection exists but has never
	// been posted yet. TransitionToLive treats it the same as DIRTY/STALE
	// (see card_state_machine.go) — it is a first-class state in the §3.3
	// state machine (NONE ─▶ LIVE), not a missing value.
	CardStateNone SpotDayCardState = ""
	// CardStateLive means the card is posted and reflects current content.
	CardStateLive SpotDayCardState = "live"
	// CardStateDirty means domain state changed; an edit is pending throttle.
	CardStateDirty SpotDayCardState = "dirty"
	// CardStateStale means the edit attempt failed (message deleted/too old);
	// the next update must repost.
	CardStateStale SpotDayCardState = "stale"
	// CardStateArchived means the spot-day has passed; the card is frozen.
	CardStateArchived SpotDayCardState = "archived"
)

const CardsCollection = "cards"

// SpotDayCardDbo is the projection record for one Telegram group card.
// One record exists per (binding, date) — one card per group·spot-day
// (SYS-CARD-040). This is a PROJECTION: it never owns domain truth; the
// spot-day and intents are the source of record.
type SpotDayCardDbo struct {
	// Platform is the messaging platform (e.g. "telegram").
	Platform string `json:"platform" firestore:"platform"`
	// GroupChatID is the Telegram group chat ID.
	GroupChatID string `json:"groupChatID" firestore:"groupChatID"`
	// SpotID is the bound spot.
	SpotID string `json:"spotID" firestore:"spotID"`
	// Date is the spot-day date in "2006-01-02" format.
	Date string `json:"date" firestore:"date"`
	// MessageRef is an opaque reference to the posted message (e.g. Telegram
	// message ID as a string). The host sets and interprets this.
	MessageRef string `json:"messageRef,omitempty" firestore:"messageRef,omitempty"`
	// RenderedVersion is a content-hash of the last successfully rendered
	// card (16 hex chars, SHA-256 truncated). Empty means never rendered.
	// See package doc for why a content hash was chosen over a counter.
	RenderedVersion string `json:"renderedVersion,omitempty" firestore:"renderedVersion,omitempty"`
	// State is the projection lifecycle state.
	State SpotDayCardState `json:"state" firestore:"state"`
	// LastEditAt is when the card was last successfully edited/posted.
	LastEditAt time.Time `json:"lastEditAt,omitempty" firestore:"lastEditAt,omitempty"`
	// CreatedAt is when the projection record was first created.
	CreatedAt time.Time `json:"createdAt" firestore:"createdAt"`
}

func (v *SpotDayCardDbo) Validate() error {
	if v.Platform == "" {
		return validation.NewErrRecordIsMissingRequiredField("platform")
	}
	if v.GroupChatID == "" {
		return validation.NewErrRecordIsMissingRequiredField("groupChatID")
	}
	if v.SpotID == "" {
		return validation.NewErrRecordIsMissingRequiredField("spotID")
	}
	if v.Date == "" {
		return validation.NewErrRecordIsMissingRequiredField("date")
	}
	if _, err := time.Parse(time.DateOnly, v.Date); err != nil {
		return validation.NewErrBadRecordFieldValue("date", "must be in yyyy-mm-dd format: "+err.Error())
	}
	switch v.State {
	case CardStateNone, CardStateLive, CardStateDirty, CardStateStale, CardStateArchived:
		// OK — CardStateNone ("") is the pre-first-post state, not a missing value.
	default:
		return validation.NewErrBadRecordFieldValue("state", "unknown state: "+string(v.State))
	}
	if v.CreatedAt.IsZero() {
		return validation.NewErrRecordIsMissingRequiredField("createdAt")
	}
	return nil
}

type SpotDayCardEntry = dalrecord.DataWithID[string, *SpotDayCardDbo]

// SpotDayCardID returns the document ID for a spot-day card.
// Format: "{platform}:{groupChatID}:{date}".
func SpotDayCardID(platform, groupChatID, date string) string {
	return platform + ":" + groupChatID + ":" + date
}

// NewSpotDayCardKey returns the key for a card projection record.
// Cards are stored inside the spot's space to co-locate with intents/days:
//
//	spaces/spot~{spotID}/ext/togethered/cards/{platform}:{groupChatID}:{date}
func NewSpotDayCardKey(spotID, platform, groupChatID, date string) *dalrecord.Key {
	id := SpotDayCardID(platform, groupChatID, date)
	return dalrecord.NewKeyWithParentAndID(NewSpotExtKey(spotID), CardsCollection, id)
}

// NewSpotDayCardEntry returns a new SpotDayCardEntry.
func NewSpotDayCardEntry(spotID, platform, groupChatID, date string) SpotDayCardEntry {
	id := SpotDayCardID(platform, groupChatID, date)
	key := NewSpotDayCardKey(spotID, platform, groupChatID, date)
	return dalrecord.NewDataWithID(id, key, new(SpotDayCardDbo))
}
