package scheduling4togd

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

type testAuthority struct {
	requestErr      error
	confirmationErr error
	requestCalls    int
	confirmCalls    int
}

func (a *testAuthority) AuthorizeSchedulingRequest(_ context.Context, _ Request) error {
	a.requestCalls++
	return a.requestErr
}

func (a *testAuthority) VerifyScheduleConfirmation(_ context.Context, _ ConfirmationEvidence) error {
	a.confirmCalls++
	return a.confirmationErr
}

func newTestService(t *testing.T) (Service, *testAuthority) {
	t.Helper()
	authority := new(testAuthority)
	service, err := NewService(sneatcoretesting.NewMemoryDB(), authority)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	return service, authority
}

func validRequest() Request {
	start := time.Date(2026, 8, 7, 18, 0, 0, 0, time.UTC)
	return Request{
		CommandID: "competition-command-1", CompetitionID: "crcc-season-1", ContestID: "round-1-contest-1",
		WindowStartsAt: start, WindowEndsAt: start.Add(48 * time.Hour), DeadlineAt: start.Add(24 * time.Hour),
	}
}

func evidenceFor(request Request, requestID string) ConfirmationEvidence {
	return ConfirmationEvidence{
		ConfirmationAuthorization: ConfirmationAuthorization{
			RequestID: requestID, CommandID: request.CommandID, CompetitionID: request.CompetitionID,
			ContestID: request.ContestID, StartsAt: request.WindowStartsAt.Add(time.Hour),
		},
		Proof: "server-verified-agreement",
	}
}

func TestCreateSchedulingRequestIsIdempotentAndRejectsCommandReuse(t *testing.T) {
	service, authority := newTestService(t)
	request := validRequest()
	first, err := service.CreateSchedulingRequest(context.Background(), request)
	if err != nil {
		t.Fatalf("CreateSchedulingRequest: %v", err)
	}
	replay, err := service.CreateSchedulingRequest(context.Background(), request)
	if err != nil {
		t.Fatalf("CreateSchedulingRequest replay: %v", err)
	}
	if replay != first || first == "" {
		t.Fatalf("replay ID = %q, first = %q", replay, first)
	}
	if authority.requestCalls != 2 {
		t.Fatalf("server authorization calls = %d, want 2", authority.requestCalls)
	}
	request.WindowEndsAt = request.WindowEndsAt.Add(time.Hour)
	if _, err = service.CreateSchedulingRequest(context.Background(), request); !errors.Is(err, ErrCommandConflict) {
		t.Fatalf("conflicting command reuse error = %v, want ErrCommandConflict", err)
	}
}

func TestCreateSchedulingRequestRejectsUntrustedServerCaller(t *testing.T) {
	service, authority := newTestService(t)
	authority.requestErr = errors.New("browser session is not a service principal")
	if _, err := service.CreateSchedulingRequest(context.Background(), validRequest()); !errors.Is(err, ErrUntrustedServerCaller) {
		t.Fatalf("CreateSchedulingRequest error = %v, want ErrUntrustedServerCaller", err)
	}
}

func TestCreateSchedulingRequestRejectsMalformedPayloadBeforeAuthority(t *testing.T) {
	service, authority := newTestService(t)
	for name, request := range map[string]Request{
		"missing command": {
			CompetitionID: "crcc-season-1", ContestID: "round-1-contest-1",
			WindowStartsAt: time.Now(), WindowEndsAt: time.Now().Add(time.Hour), DeadlineAt: time.Now(),
		},
		"untrimmed competition": func() Request { r := validRequest(); r.CompetitionID = " crcc-season-1"; return r }(),
		"empty window":          func() Request { r := validRequest(); r.WindowStartsAt = time.Time{}; return r }(),
		"reversed window":       func() Request { r := validRequest(); r.WindowEndsAt = r.WindowStartsAt; return r }(),
		"deadline too early":    func() Request { r := validRequest(); r.DeadlineAt = r.WindowStartsAt.Add(-time.Minute); return r }(),
		"deadline too late":     func() Request { r := validRequest(); r.DeadlineAt = r.WindowEndsAt.Add(time.Minute); return r }(),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := service.CreateSchedulingRequest(context.Background(), request); !errors.Is(err, ErrInvalidSchedule) {
				t.Fatalf("CreateSchedulingRequest error = %v, want ErrInvalidSchedule", err)
			}
		})
	}
	if authority.requestCalls != 0 {
		t.Fatalf("authority called %d times for malformed requests, want 0", authority.requestCalls)
	}
}

func TestScheduleConfirmationRequiresTrustedEvidenceBoundToExactIdentity(t *testing.T) {
	service, authority := newTestService(t)
	request := validRequest()
	requestID, err := service.CreateSchedulingRequest(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	evidence := evidenceFor(request, requestID)
	if err = service.RecordScheduleConfirmation(context.Background(), evidence); err != nil {
		t.Fatalf("RecordScheduleConfirmation: %v", err)
	}
	if err = service.AuthorizeScheduleConfirmation(context.Background(), evidence.ConfirmationAuthorization); err != nil {
		t.Fatalf("AuthorizeScheduleConfirmation: %v", err)
	}
	if authority.confirmCalls != 1 {
		t.Fatalf("confirmation verifier calls = %d, want 1", authority.confirmCalls)
	}
	if err = service.RecordScheduleConfirmation(context.Background(), evidence); err != nil {
		t.Fatalf("RecordScheduleConfirmation replay: %v", err)
	}

	wrongContest := evidence.ConfirmationAuthorization
	wrongContest.ContestID = "other-contest"
	if err = service.AuthorizeScheduleConfirmation(context.Background(), wrongContest); !errors.Is(err, ErrConfirmationMismatch) {
		t.Fatalf("wrong contest authorization error = %v, want ErrConfirmationMismatch", err)
	}
	wrongCommand := evidence.ConfirmationAuthorization
	wrongCommand.CommandID = "other-command"
	if err = service.AuthorizeScheduleConfirmation(context.Background(), wrongCommand); err == nil {
		t.Fatal("wrong command was authorized")
	}
	wrongTime := evidence.ConfirmationAuthorization
	wrongTime.StartsAt = wrongTime.StartsAt.Add(time.Hour)
	if err = service.AuthorizeScheduleConfirmation(context.Background(), wrongTime); !errors.Is(err, ErrConfirmationMismatch) {
		t.Fatalf("wrong start authorization error = %v, want ErrConfirmationMismatch", err)
	}
}

func TestScheduleConfirmationRejectsMissingAndMismatchedRequestEvidence(t *testing.T) {
	service, authority := newTestService(t)
	request := validRequest()
	requestID, err := service.CreateSchedulingRequest(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	evidence := evidenceFor(request, requestID)

	missingProof := evidence
	missingProof.Proof = ""
	if err = service.RecordScheduleConfirmation(context.Background(), missingProof); !errors.Is(err, ErrInvalidSchedule) {
		t.Fatalf("missing proof error = %v, want ErrInvalidSchedule", err)
	}
	if authority.confirmCalls != 0 {
		t.Fatalf("authority called %d times for malformed evidence, want 0", authority.confirmCalls)
	}

	wrongRequest := evidence
	wrongRequest.RequestID = "togd-schedule-other"
	if err = service.RecordScheduleConfirmation(context.Background(), wrongRequest); !errors.Is(err, ErrConfirmationMismatch) {
		t.Fatalf("wrong request evidence error = %v, want ErrConfirmationMismatch", err)
	}
	wrongContest := evidence
	wrongContest.ContestID = "round-1-contest-2"
	if err = service.RecordScheduleConfirmation(context.Background(), wrongContest); !errors.Is(err, ErrConfirmationMismatch) {
		t.Fatalf("wrong contest evidence error = %v, want ErrConfirmationMismatch", err)
	}

	if err = service.RecordScheduleConfirmation(context.Background(), evidence); err != nil {
		t.Fatalf("RecordScheduleConfirmation: %v", err)
	}
	differentTime := evidence
	differentTime.StartsAt = differentTime.StartsAt.Add(time.Hour)
	if err = service.RecordScheduleConfirmation(context.Background(), differentTime); !errors.Is(err, ErrConfirmationMismatch) {
		t.Fatalf("conflicting confirmation error = %v, want ErrConfirmationMismatch", err)
	}
}

func TestScheduleConfirmationCannotUseBrowserOrOutOfWindowEvidence(t *testing.T) {
	service, authority := newTestService(t)
	request := validRequest()
	requestID, err := service.CreateSchedulingRequest(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	evidence := evidenceFor(request, requestID)
	authority.confirmationErr = errors.New("no server-side representative agreement")
	if err = service.RecordScheduleConfirmation(context.Background(), evidence); !errors.Is(err, ErrUntrustedServerCaller) {
		t.Fatalf("untrusted evidence error = %v, want ErrUntrustedServerCaller", err)
	}
	if err = service.AuthorizeScheduleConfirmation(context.Background(), evidence.ConfirmationAuthorization); !errors.Is(err, ErrConfirmationMissing) {
		t.Fatalf("unrecorded confirmation error = %v, want ErrConfirmationMissing", err)
	}

	authority.confirmationErr = nil
	evidence.StartsAt = request.WindowEndsAt.Add(time.Minute)
	if err = service.RecordScheduleConfirmation(context.Background(), evidence); !errors.Is(err, ErrConfirmationMismatch) {
		t.Fatalf("out-of-window evidence error = %v, want ErrConfirmationMismatch", err)
	}
}

func TestNewServiceFailsClosedWithoutServerAuthority(t *testing.T) {
	if _, err := NewService(sneatcoretesting.NewMemoryDB(), nil); err == nil {
		t.Fatal("NewService accepted a nil server authority")
	}
	if _, err := NewService(nil, new(testAuthority)); err == nil {
		t.Fatal("NewService accepted a nil database")
	}
}

func TestConfirmationAuthorizationValidatesAndFailsForMissingRequest(t *testing.T) {
	service, _ := newTestService(t)
	for name, authorization := range map[string]ConfirmationAuthorization{
		"missing request": {CommandID: "command", CompetitionID: "competition", ContestID: "contest", StartsAt: time.Now()},
		"missing time":    {RequestID: "request", CommandID: "command", CompetitionID: "competition", ContestID: "contest"},
	} {
		t.Run(name, func(t *testing.T) {
			if err := service.AuthorizeScheduleConfirmation(context.Background(), authorization); !errors.Is(err, ErrInvalidSchedule) {
				t.Fatalf("AuthorizeScheduleConfirmation error = %v, want ErrInvalidSchedule", err)
			}
		})
	}
	missingRequest := ConfirmationAuthorization{RequestID: "request", CommandID: "missing-command", CompetitionID: "competition", ContestID: "contest", StartsAt: time.Now()}
	if err := service.AuthorizeScheduleConfirmation(context.Background(), missingRequest); err == nil {
		t.Fatal("missing scheduling request was authorized")
	}
}

type failingGetDB struct {
	dal.DB
	getErr error
}

func (f failingGetDB) RunReadwriteTransaction(ctx context.Context, fTx func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error {
	return f.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return fTx(ctx, failingGetTx{ReadwriteTransaction: tx, getErr: f.getErr})
	}, options...)
}

type failingGetTx struct {
	dal.ReadwriteTransaction
	getErr error
}

func (f failingGetTx) Get(ctx context.Context, record dalrecord.Record) error {
	if f.getErr != nil {
		return f.getErr
	}
	return f.ReadwriteTransaction.Get(ctx, record)
}

func TestConfirmationEvidenceValidate_InvalidAuth(t *testing.T) {
	ev := ConfirmationEvidence{
		ConfirmationAuthorization: ConfirmationAuthorization{},
		Proof:                     "valid-proof",
	}
	if err := ev.Validate(); err == nil {
		t.Fatal("expected error for invalid confirmation authorization, got nil")
	}
}

func TestRecordScheduleConfirmation_NotFound(t *testing.T) {
	service, _ := newTestService(t)
	evidence := evidenceFor(validRequest(), "req-id")
	err := service.RecordScheduleConfirmation(context.Background(), evidence)
	if err == nil {
		t.Fatal("expected error for non-existent scheduling request, got nil")
	}
}

func TestCreateSchedulingRequest_GetError(t *testing.T) {
	memDB := sneatcoretesting.NewMemoryDB()
	db := failingGetDB{DB: memDB, getErr: errors.New("db disk failure")}
	service, err := NewService(db, new(testAuthority))
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.CreateSchedulingRequest(context.Background(), validRequest())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
