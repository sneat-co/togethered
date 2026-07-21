package models4togd

// Package models4togd: GroupBinding record and key builders.
//
// # Storage layout
//
// Group bindings live inside the spot's own space, under the togethered extension:
//
//	spaces/spot~{spotID}/ext/togethered/groupBindings/{platform}:{groupChatID}
//
// The compound key "{platform}:{groupChatID}" is the primary record ID.
// No cross-platform ambiguity; the colon is safe because platform IDs are
// single-word strings (e.g. "telegram").
//
// # Reverse lookup (hot path for /date)
//
// The /date command needs to go from (platform, groupChatID) → (spotID) quickly.
// Firestore's composite indexes do not support queries across all spot spaces,
// so a reverse-lookup collection lives at the root namespace:
//
//	ext/togethered/groupChatBindings/{platform}:{groupChatID}
//
// That record holds {SpotID, PlatformChatID} and is written in the same
// transaction as the forward record. The caller that has a groupChatID but
// does NOT yet know the spotID queries the reverse collection first; every
// subsequent read is spot-scoped (fast).
//
// Indexing rationale: a single flat collection keyed by the chat's natural
// composite key is O(1) for the /date lookup and requires zero extra queries.
// A per-platform sub-collection (groupChatBindings/telegram/{chatID}) is
// avoided because it adds one path segment without enabling any cross-platform
// queries the product needs.

import (
	"fmt"
	dalrecord "github.com/dal-go/record"
	"github.com/strongo/validation"
	"time"
)

const GroupBindingsCollection = "groupBindings"

// GroupChatBindingsCollection is the root-namespace reverse-lookup collection.
// Key: "{platform}:{groupChatID}".
const GroupChatBindingsCollection = "groupChatBindings"

// GroupBindingID returns the document ID for a group binding.
// Format: "{platform}:{groupChatID}".
func GroupBindingID(platform, groupChatID string) string {
	return fmt.Sprintf("%s:%s", platform, groupChatID)
}

// GroupBindingDbo is the forwarding record stored inside the spot's space.
type GroupBindingDbo struct {
	// Platform is the messaging platform, e.g. "telegram".
	Platform string `json:"platform" firestore:"platform"`
	// GroupChatID is the platform's opaque group chat identifier.
	GroupChatID string `json:"groupChatID" firestore:"groupChatID"`
	// SpotID is the bound spot (redundant here but useful for reads).
	SpotID string `json:"spotID" firestore:"spotID"`
	// CreatedBy is the userID of the admin who created this binding.
	CreatedBy string `json:"createdBy" firestore:"createdBy"`
	// CreatedAt is when the binding was created.
	CreatedAt time.Time `json:"createdAt" firestore:"createdAt"`
	// Muted suppresses group card notifications when true. Optional.
	Muted bool `json:"muted,omitempty" firestore:"muted,omitempty"`
}

func (v *GroupBindingDbo) Validate() error {
	if v.Platform == "" {
		return validation.NewErrRecordIsMissingRequiredField("platform")
	}
	if v.GroupChatID == "" {
		return validation.NewErrRecordIsMissingRequiredField("groupChatID")
	}
	if v.SpotID == "" {
		return validation.NewErrRecordIsMissingRequiredField("spotID")
	}
	if v.CreatedBy == "" {
		return validation.NewErrRecordIsMissingRequiredField("createdBy")
	}
	if v.CreatedAt.IsZero() {
		return validation.NewErrRecordIsMissingRequiredField("createdAt")
	}
	return nil
}

type GroupBindingEntry = dalrecord.DataWithID[string, *GroupBindingDbo]

// NewGroupBindingKey returns the forward-lookup key inside the spot's space:
// /spaces/spot~{spotID}/ext/togethered/groupBindings/{platform}:{groupChatID}
func NewGroupBindingKey(spotID, platform, groupChatID string) *dalrecord.Key {
	id := GroupBindingID(platform, groupChatID)
	return dalrecord.NewKeyWithParentAndID(NewSpotExtKey(spotID), GroupBindingsCollection, id)
}

// NewGroupBindingEntry returns a new GroupBindingEntry for the given spot.
func NewGroupBindingEntry(spotID, platform, groupChatID string) GroupBindingEntry {
	id := GroupBindingID(platform, groupChatID)
	key := NewGroupBindingKey(spotID, platform, groupChatID)
	return dalrecord.NewDataWithID(id, key, new(GroupBindingDbo))
}

// GroupChatBindingDbo is the root-namespace reverse-lookup record.
// It maps (platform, groupChatID) → spotID without reading any spot space.
type GroupChatBindingDbo struct {
	// SpotID is the spot this group chat is bound to.
	SpotID string `json:"spotID" firestore:"spotID"`
	// Platform is the messaging platform (redundant but avoids parsing the key).
	Platform string `json:"platform" firestore:"platform"`
	// GroupChatID is the group chat ID (redundant but avoids parsing the key).
	GroupChatID string `json:"groupChatID" firestore:"groupChatID"`
}

func (v *GroupChatBindingDbo) Validate() error {
	if v.SpotID == "" {
		return validation.NewErrRecordIsMissingRequiredField("spotID")
	}
	if v.Platform == "" {
		return validation.NewErrRecordIsMissingRequiredField("platform")
	}
	if v.GroupChatID == "" {
		return validation.NewErrRecordIsMissingRequiredField("groupChatID")
	}
	return nil
}

type GroupChatBindingEntry = dalrecord.DataWithID[string, *GroupChatBindingDbo]

// NewGroupChatBindingKey returns the reverse-lookup key at the root namespace:
// /ext/togethered/groupChatBindings/{platform}:{groupChatID}
func NewGroupChatBindingKey(platform, groupChatID string) *dalrecord.Key {
	id := GroupBindingID(platform, groupChatID)
	return dalrecord.NewKeyWithParentAndID(NewTogetheredExtKey(), GroupChatBindingsCollection, id)
}

// NewGroupChatBindingEntry returns a new GroupChatBindingEntry for reverse lookup.
func NewGroupChatBindingEntry(platform, groupChatID string) GroupChatBindingEntry {
	id := GroupBindingID(platform, groupChatID)
	key := NewGroupChatBindingKey(platform, groupChatID)
	return dalrecord.NewDataWithID(id, key, new(GroupChatBindingDbo))
}
