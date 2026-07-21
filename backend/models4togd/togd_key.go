package models4togd

import (
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/const4togd"
)

// Spot-space storage layout (greenfield cutover, 2026-07):
//
// Every spot owns a real Sneat space of type "spot" whose ID is derived
// deterministically from the spot ID per the documented convention
// "spot~{spotID}" (host-side: coretypes.SpotSpaceID). The host creates the
// space via the facade4togd.SpotSpaceEnsurer port; this module treats the
// space ID as an opaque string it derives per the same convention.
//
// Spot-scoped records live INSIDE the spot space:
//
//	spaces/spot~{spotID}/ext/togethered                     ← spot DBO (the module doc itself)
//	spaces/spot~{spotID}/ext/togethered/days/{yyyy-mm-dd}   ← spot-days
//	spaces/spot~{spotID}/ext/togethered/intents/{id}        ← intents
//	spaces/spot~{spotID}/ext/togethered/subscriptions/{id}  ← spot-follow subscriptions
//
// User-scoped records stay under the user's ext subtree:
//
//	users/{userID}/ext/togethered                           ← UserTogethered
//	users/{userID}/ext/togethered/subscriptions/{id}        ← user-follow subscriptions (under the FOLLOWED user)
//
// The only root-namespace records are the cross-spot slug→spotID registry
// (spotCodes), which is keyed by slug and therefore not spot-scoped:
//
//	ext/togethered/spotCodes/{slug}

const (
	SpacesCollection = "spaces"
	UsersCollection  = "users"
	ExtCollection    = "ext"

	// SpotSpaceIDPrefix is the documented convention for deriving a spot's
	// space ID from its spot ID.
	SpotSpaceIDPrefix = "spot~"
)

// SpotSpaceID derives the deterministic space ID of a spot's own space.
func SpotSpaceID(spotID string) string {
	return SpotSpaceIDPrefix + spotID
}

// NewSpotSpaceKey returns the key of the spot's space record: /spaces/spot~{spotID}.
func NewSpotSpaceKey(spotID string) *record.Key {
	return record.NewKeyWithID(SpacesCollection, SpotSpaceID(spotID))
}

// NewSpotExtKey returns the ToGethered module doc inside the spot's space:
// /spaces/spot~{spotID}/ext/togethered. The spot DBO itself is stored at this
// key, and spot-scoped collections (days, intents, subscriptions) are parented
// under it.
func NewSpotExtKey(spotID string) *record.Key {
	return record.NewKeyWithParentAndID(NewSpotSpaceKey(spotID), ExtCollection, const4togd.ExtensionID)
}

// NewUserKey returns the key of a user record: /users/{userID}. The user
// record itself is owned by the platform (userus); this module only uses the
// key as the parent of its own user-ext subtree.
func NewUserKey(userID string) *record.Key {
	return record.NewKeyWithID(UsersCollection, userID)
}

// NewTogetheredExtKey returns the root-namespace ext key /ext/togethered.
// It parents ONLY the cross-spot spotCodes registry; all spot-scoped records
// live in spot spaces (see the package doc above).
func NewTogetheredExtKey() *record.Key {
	return record.NewKeyWithID(ExtCollection, const4togd.ExtensionID)
}
