package facade4togd

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/random"
)

// Facade carries the injected database and ports for ToGethered's
// application commands (mirrors the eventius injected-store pattern). The
// host constructs one Facade at composition time; tests construct it with
// dalgo2memory and fakes.
type Facade struct {
	db         dal.DB
	users      UserBriefProvider
	edges      EdgeWriter
	spotSpaces SpotSpaceEnsurer
	scheduler  IntentScheduler
	schedules  RegularScheduleStore
}

// NewFacade returns a Facade over the given database and ports.
func NewFacade(db dal.DB, users UserBriefProvider, edges EdgeWriter, spotSpaces SpotSpaceEnsurer, scheduler IntentScheduler) Facade {
	return Facade{db: db, users: users, edges: edges, spotSpaces: spotSpaces, scheduler: scheduler}
}

// WithRegularScheduleStore returns a copy of the Facade with the
// RegularScheduleStore port wired (REC family). It is a separate wither rather
// than a NewFacade parameter to keep existing call sites and tests unchanged;
// the host wires it at composition time.
func (f Facade) WithRegularScheduleStore(schedules RegularScheduleStore) Facade {
	f.schedules = schedules
	return f
}

// DB exposes the injected database (read-side helpers in the host may need it).
func (f Facade) DB() dal.DB { return f.db }

// newSpotID generates a new spot ID: base-36 millisecond timestamp plus a
// short random suffix. IDs must be generated BEFORE insert because the spot
// record's key path contains the spot ID (spaces/spot~{spotID}/...), so
// dalgo's incomplete-key generators cannot be used.
func newSpotID() string {
	return strconv.FormatInt(time.Now().UTC().UnixMilli(), 36) + random.ID(3)
}

// userExtWorkerParams mirrors the platform's dal4userus.UserExtWorkerParams
// for the ToGethered user-ext record (users/{userID}/ext/togethered), which
// this extension owns and therefore reads/writes directly via dalgo.
type userExtWorkerParams struct {
	UserExt        *models4togd.UserTogetheredEntry
	UserExtUpdates []update.Update
}

// runUserExtWorker runs the worker in a read-write transaction and persists
// the user-ext record afterwards when the worker marked it as changed
// (updates for existing records, Set/Insert otherwise) — the same semantics
// as sneat-core-modules' dal4userus.RunUserExtWorker.
func (f Facade) runUserExtWorker(
	ctx context.Context,
	userID string,
	worker func(ctx context.Context, tx dal.ReadwriteTransaction, params *userExtWorkerParams) error,
) error {
	return f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) (err error) {
		params := userExtWorkerParams{
			UserExt: models4togd.NewUserTogetheredEntry(userID),
		}
		if err = worker(ctx, tx, &params); err != nil {
			return fmt.Errorf("failed to execute user ext worker: %w", err)
		}
		if params.UserExt.Record.HasChanged() {
			if params.UserExt.Record.Exists() {
				if len(params.UserExtUpdates) > 0 {
					if err = tx.Update(ctx, params.UserExt.Key, params.UserExtUpdates); err != nil {
						return fmt.Errorf("failed to update user's extension record: %w", err)
					}
				} else if err = tx.Set(ctx, params.UserExt.Record); err != nil {
					return fmt.Errorf("failed to rewrite user's extension record: %w", err)
				}
			} else if err = tx.Insert(ctx, params.UserExt.Record); err != nil {
				return fmt.Errorf("failed to insert user's extension record: %w", err)
			}
		} else if len(params.UserExtUpdates) > 0 {
			return fmt.Errorf("len(params.UserExtUpdates) > 0 but params.UserExt.Record.HasChanged() == false")
		}
		return err
	})
}
