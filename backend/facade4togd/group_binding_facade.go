package facade4togd

// group_binding_facade.go — facade methods for Telegram group ↔ spot bindings.
//
// Idempotency contract (GRP-030 / SYS-CARD-040):
//   - BindGroup is keyed by (platform, chatID). Calling it a second time with
//     the same (platform, chatID) but a DIFFERENT spotID replaces the binding
//     (the admin is moving the group to a different spot). The old forward record
//     inside the old spot's space is removed and new ones are created.
//   - The reverse-lookup record (ext/togethered/groupChatBindings/{key}) is
//     always kept consistent in the same transaction.

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// BindGroup binds a Telegram group chat to a spot. Idempotent per
// (platform, chatID): re-binding to a different spot replaces the previous
// binding (old forward record deleted, new one created, reverse record updated).
//
// The caller must be a group admin; this function does not enforce that — the
// caller layer is responsible for the admin check before invoking.
func (f Facade) BindGroup(ctx context.Context, userID, spotID, platform, groupChatID string, muted bool) error {
	if userID == "" {
		return errors.New("BindGroup: userID is required")
	}
	if spotID == "" {
		return errors.New("BindGroup: spotID is required")
	}
	if platform == "" {
		return errors.New("BindGroup: platform is required")
	}
	if groupChatID == "" {
		return errors.New("BindGroup: groupChatID is required")
	}

	return f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		// Load the reverse-lookup record to detect a prior binding to a different spot.
		reverseEntry := models4togd.NewGroupChatBindingEntry(platform, groupChatID)
		if err := tx.Get(ctx, reverseEntry.Record); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("BindGroup: load reverse binding: %w", err)
		}

		// Load the target forward record before making any change. This keeps the
		// transaction compatible with Firestore's read-before-write requirement.
		forwardEntry := models4togd.NewGroupBindingEntry(spotID, platform, groupChatID)
		if err := tx.Get(ctx, forwardEntry.Record); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("BindGroup: load forward binding: %w", err)
		}

		now := time.Now()

		if reverseEntry.Record.Exists() && reverseEntry.Data.SpotID != spotID {
			// Rebind: remove old forward record from the old spot's space.
			oldSpotID := reverseEntry.Data.SpotID
			oldForwardKey := models4togd.NewGroupBindingKey(oldSpotID, platform, groupChatID)
			if err := tx.Delete(ctx, oldForwardKey); err != nil {
				// Not found is acceptable (defensive).
				if !record.IsNotFound(err) {
					return fmt.Errorf("BindGroup: delete old forward binding: %w", err)
				}
			}
		}

		// Write new forward record inside the spot's space.
		dbo := forwardEntry.Data
		changed := false
		if !forwardEntry.Record.Exists() {
			dbo.Platform = platform
			dbo.GroupChatID = groupChatID
			dbo.SpotID = spotID
			dbo.CreatedBy = userID
			dbo.CreatedAt = now
			dbo.Muted = muted
			if err := tx.Insert(ctx, forwardEntry.Record); err != nil {
				return fmt.Errorf("BindGroup: insert forward binding: %w", err)
			}
		} else {
			if dbo.Muted != muted {
				dbo.Muted = muted
				changed = true
			}
			if changed {
				if err := tx.Update(ctx, forwardEntry.Key, []update.Update{
					update.ByFieldName("muted", dbo.Muted),
				}); err != nil {
					return fmt.Errorf("BindGroup: update forward binding: %w", err)
				}
			}
		}

		// Write / update reverse-lookup record.
		reverseDbo := reverseEntry.Data
		reverseChanged := false
		if !reverseEntry.Record.Exists() {
			reverseDbo.SpotID = spotID
			reverseDbo.Platform = platform
			reverseDbo.GroupChatID = groupChatID
			if err := tx.Insert(ctx, reverseEntry.Record); err != nil {
				return fmt.Errorf("BindGroup: insert reverse binding: %w", err)
			}
		} else if reverseDbo.SpotID != spotID {
			reverseDbo.SpotID = spotID
			reverseChanged = true
		}
		if reverseChanged {
			if err := tx.Update(ctx, reverseEntry.Key, []update.Update{
				update.ByFieldName("spotID", reverseDbo.SpotID),
			}); err != nil {
				return fmt.Errorf("BindGroup: update reverse binding: %w", err)
			}
		}
		return nil
	})
}

// UnbindGroup removes the binding between a Telegram group and its spot.
// Idempotent: removing an absent binding is a no-op.
func (f Facade) UnbindGroup(ctx context.Context, spotID, platform, groupChatID string) error {
	if spotID == "" {
		return errors.New("UnbindGroup: spotID is required")
	}
	if platform == "" {
		return errors.New("UnbindGroup: platform is required")
	}
	if groupChatID == "" {
		return errors.New("UnbindGroup: groupChatID is required")
	}

	return f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		forwardKey := models4togd.NewGroupBindingKey(spotID, platform, groupChatID)
		if err := tx.Delete(ctx, forwardKey); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("UnbindGroup: delete forward binding: %w", err)
		}
		reverseKey := models4togd.NewGroupChatBindingKey(platform, groupChatID)
		if err := tx.Delete(ctx, reverseKey); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("UnbindGroup: delete reverse binding: %w", err)
		}
		return nil
	})
}

// GetGroupBinding returns the binding for a given (spotID, platform, chatID).
// Returns ErrRecordNotFound when not bound.
func (f Facade) GetGroupBinding(ctx context.Context, spotID, platform, groupChatID string) (models4togd.GroupBindingEntry, error) {
	entry := models4togd.NewGroupBindingEntry(spotID, platform, groupChatID)
	if err := f.db.Get(ctx, entry.Record); err != nil {
		return entry, fmt.Errorf("GetGroupBinding: %w", err)
	}
	return entry, nil
}

// GetGroupBindingByChat returns the binding via the reverse-lookup (hot path
// for /date: only the platform + chatID are known, not the spotID).
// Returns ErrRecordNotFound when not bound.
func (f Facade) GetGroupBindingByChat(ctx context.Context, platform, groupChatID string) (spotID string, binding models4togd.GroupBindingEntry, err error) {
	reverseEntry := models4togd.NewGroupChatBindingEntry(platform, groupChatID)
	if err = f.db.Get(ctx, reverseEntry.Record); err != nil {
		err = fmt.Errorf("GetGroupBindingByChat: %w", err)
		return
	}
	spotID = reverseEntry.Data.SpotID

	binding, err = f.GetGroupBinding(ctx, spotID, platform, groupChatID)
	return
}

// ListSpotGroupBindings returns all group bindings for a spot.
func (f Facade) ListSpotGroupBindings(ctx context.Context, spotID string) ([]models4togd.GroupBindingEntry, error) {
	if spotID == "" {
		return nil, errors.New("ListSpotGroupBindings: spotID is required")
	}
	extKey := models4togd.NewSpotExtKey(spotID)
	q := dal.From(dal.NewCollectionRef(models4togd.GroupBindingsCollection, "", extKey)).
		NewQuery().
		Limit(100)
	query := q.SelectIntoRecord(func() record.Record {
		return record.NewRecordWithIncompleteKey(models4togd.GroupBindingsCollection, reflect.String, new(models4togd.GroupBindingDbo))
	})
	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, query, f.db)
	if err != nil {
		return nil, fmt.Errorf("ListSpotGroupBindings: %w", err)
	}
	entries := make([]models4togd.GroupBindingEntry, 0, len(records))
	for _, rec := range records {
		dbo := rec.Data().(*models4togd.GroupBindingDbo)
		// DataWithID wants key.ID as the id field.
		id := models4togd.GroupBindingID(dbo.Platform, dbo.GroupChatID)
		entry := models4togd.NewGroupBindingEntry(spotID, dbo.Platform, dbo.GroupChatID)
		entry.ID = id
		*entry.Data = *dbo
		entries = append(entries, entry)
	}
	return entries, nil
}
