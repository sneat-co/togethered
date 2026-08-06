// Package scheduling4togd owns the server-to-server scheduling boundary for
// ToGethered. It deliberately accepts no browser identity or browser claims:
// the host supplies a trusted authority implementation for both calls.
package scheduling4togd

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/models4togd"
)

var (
	ErrCommandConflict       = errors.New("togethered scheduling: command conflicts with an existing request")
	ErrConfirmationMissing   = errors.New("togethered scheduling: no trusted confirmation recorded")
	ErrConfirmationMismatch  = errors.New("togethered scheduling: confirmation does not match the scheduling request")
	ErrInvalidSchedule       = errors.New("togethered scheduling: invalid schedule request")
	ErrUntrustedServerCaller = errors.New("togethered scheduling: server caller was not authorized")
)

// Request is the immutable Competios-to-Togethered scheduling request. CommandID
// is the idempotency identity; CompetitionID and ContestID bind it to exactly
// one contest. It intentionally has no actor, user, session, or browser-claim
// field: those are not scheduling authority.
type Request struct {
	CommandID      string
	CompetitionID  string
	ContestID      string
	WindowStartsAt time.Time
	WindowEndsAt   time.Time
	DeadlineAt     time.Time
}

func (r Request) Validate() error {
	for field, value := range map[string]string{
		"commandID": r.CommandID, "competitionID": r.CompetitionID, "contestID": r.ContestID,
	} {
		if strings.TrimSpace(value) == "" || strings.TrimSpace(value) != value {
			return fmt.Errorf("%w: %s is required and must be trimmed", ErrInvalidSchedule, field)
		}
	}
	if r.WindowStartsAt.IsZero() || r.WindowEndsAt.IsZero() || r.DeadlineAt.IsZero() ||
		!r.WindowStartsAt.Before(r.WindowEndsAt) || r.DeadlineAt.Before(r.WindowStartsAt) || r.DeadlineAt.After(r.WindowEndsAt) {
		return fmt.Errorf("%w: invalid scheduling window or deadline", ErrInvalidSchedule)
	}
	return nil
}

// ConfirmationAuthorization is the identity Competios supplies when it asks
// Togethered whether a time is confirmed. It contains no proof because the
// proof is consumed only while Togethered records the agreement.
type ConfirmationAuthorization struct {
	RequestID     string
	CommandID     string
	CompetitionID string
	ContestID     string
	StartsAt      time.Time
}

func (a ConfirmationAuthorization) Validate() error {
	for field, value := range map[string]string{
		"requestID": a.RequestID, "commandID": a.CommandID, "competitionID": a.CompetitionID, "contestID": a.ContestID,
	} {
		if strings.TrimSpace(value) == "" || strings.TrimSpace(value) != value {
			return fmt.Errorf("%w: %s is required and must be trimmed", ErrInvalidSchedule, field)
		}
	}
	if a.StartsAt.IsZero() {
		return fmt.Errorf("%w: startsAt is required", ErrInvalidSchedule)
	}
	return nil
}

// ConfirmationEvidence is presented by a server-side ToGethered agreement
// flow. Proof is opaque to this package and must be verified by Authority;
// it must never be a browser claim or a client-selected actor identity.
type ConfirmationEvidence struct {
	ConfirmationAuthorization
	Proof string
}

func (e ConfirmationEvidence) Validate() error {
	if err := e.ConfirmationAuthorization.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(e.Proof) == "" || strings.TrimSpace(e.Proof) != e.Proof {
		return fmt.Errorf("%w: proof is required and must be trimmed", ErrInvalidSchedule)
	}
	return nil
}

// Authority is a server-only capability supplied by the host. Its
// implementation verifies the caller and stored representative agreement; a
// browser session is neither an input nor an acceptable implementation.
type Authority interface {
	AuthorizeSchedulingRequest(context.Context, Request) error
	VerifyScheduleConfirmation(context.Context, ConfirmationEvidence) error
}

// Service is Togethered's durable server-to-server scheduling contract.
type Service struct {
	db        dal.DB
	authority Authority
}

// NewService fails closed when the host has not wired the server authority.
func NewService(db dal.DB, authority Authority) (Service, error) {
	if db == nil || authority == nil {
		return Service{}, errors.New("togethered scheduling: database and server authority are required")
	}
	return Service{db: db, authority: authority}, nil
}

// CreateSchedulingRequest creates one durable request. The same command and
// payload replay to the same request ID; reusing that command for any changed
// competition, contest, window, or deadline fails closed.
func (s Service) CreateSchedulingRequest(ctx context.Context, request Request) (string, error) {
	if err := request.Validate(); err != nil {
		return "", err
	}
	if err := s.authority.AuthorizeSchedulingRequest(ctx, request); err != nil {
		return "", fmt.Errorf("%w: %v", ErrUntrustedServerCaller, err)
	}
	entry := models4togd.NewCompetitionSchedulingRequestEntry(request.CommandID)
	entry.Data.RequestID = requestID(request.CommandID)
	entry.Data.CommandID = request.CommandID
	entry.Data.CompetitionID = request.CompetitionID
	entry.Data.ContestID = request.ContestID
	entry.Data.WindowStartsAt = request.WindowStartsAt.UTC()
	entry.Data.WindowEndsAt = request.WindowEndsAt.UTC()
	entry.Data.DeadlineAt = request.DeadlineAt.UTC()

	err := s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		if err := tx.Get(ctx, entry.Record); err != nil {
			if !record.IsNotFound(err) {
				return fmt.Errorf("load scheduling request: %w", err)
			}
			return tx.Insert(ctx, entry.Record)
		}
		if !sameRequest(entry.Data, request) {
			return ErrCommandConflict
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return entry.Data.RequestID, nil
}

// RecordScheduleConfirmation stores a confirmation only after the host's
// trusted authority verifies its opaque proof. It rechecks the complete bound
// identity in one transaction, so an evidence token for another contest cannot
// authorize this contest.
func (s Service) RecordScheduleConfirmation(ctx context.Context, evidence ConfirmationEvidence) error {
	if err := evidence.Validate(); err != nil {
		return err
	}
	if err := s.authority.VerifyScheduleConfirmation(ctx, evidence); err != nil {
		return fmt.Errorf("%w: %v", ErrUntrustedServerCaller, err)
	}
	entry := models4togd.NewCompetitionSchedulingRequestEntry(evidence.CommandID)
	return s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		if err := tx.Get(ctx, entry.Record); err != nil {
			return fmt.Errorf("load scheduling request: %w", err)
		}
		if !matchesEvidence(entry.Data, evidence) {
			return ErrConfirmationMismatch
		}
		if evidence.StartsAt.Before(entry.Data.WindowStartsAt) || evidence.StartsAt.After(entry.Data.WindowEndsAt) {
			return ErrConfirmationMismatch
		}
		if entry.Data.ConfirmedStartsAt != nil {
			if entry.Data.ConfirmedStartsAt.Equal(evidence.StartsAt) {
				return nil
			}
			return ErrConfirmationMismatch
		}
		startsAt := evidence.StartsAt.UTC()
		entry.Data.ConfirmedStartsAt = &startsAt
		return tx.Set(ctx, entry.Record)
	})
}

// AuthorizeScheduleConfirmation is the Competios callback check. It grants no
// authority from the caller: the requested identity and proposed time must
// exactly match an already verified, durable Togethered confirmation.
func (s Service) AuthorizeScheduleConfirmation(ctx context.Context, authorization ConfirmationAuthorization) error {
	if err := authorization.Validate(); err != nil {
		return err
	}
	entry := models4togd.NewCompetitionSchedulingRequestEntry(authorization.CommandID)
	if err := s.db.Get(ctx, entry.Record); err != nil {
		return fmt.Errorf("load scheduling request: %w", err)
	}
	if !matchesAuthorization(entry.Data, authorization) || entry.Data.ConfirmedStartsAt == nil || !entry.Data.ConfirmedStartsAt.Equal(authorization.StartsAt) {
		if entry.Data.ConfirmedStartsAt == nil {
			return ErrConfirmationMissing
		}
		return ErrConfirmationMismatch
	}
	return nil
}

func requestID(commandID string) string {
	sum := sha256.Sum256([]byte(commandID))
	return fmt.Sprintf("togd-schedule-%x", sum[:16])
}

func sameRequest(stored *models4togd.CompetitionSchedulingRequestDbo, request Request) bool {
	return stored != nil && stored.CommandID == request.CommandID && stored.CompetitionID == request.CompetitionID &&
		stored.ContestID == request.ContestID && stored.WindowStartsAt.Equal(request.WindowStartsAt) &&
		stored.WindowEndsAt.Equal(request.WindowEndsAt) && stored.DeadlineAt.Equal(request.DeadlineAt)
}

func matchesEvidence(stored *models4togd.CompetitionSchedulingRequestDbo, evidence ConfirmationEvidence) bool {
	return matchesAuthorization(stored, evidence.ConfirmationAuthorization)
}

func matchesAuthorization(stored *models4togd.CompetitionSchedulingRequestDbo, authorization ConfirmationAuthorization) bool {
	return stored != nil && stored.RequestID == authorization.RequestID && stored.CommandID == authorization.CommandID &&
		stored.CompetitionID == authorization.CompetitionID && stored.ContestID == authorization.ContestID
}
