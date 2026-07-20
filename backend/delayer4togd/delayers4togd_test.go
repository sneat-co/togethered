package delayer4togd

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/strongo/delaying"
)

// stubDelayer is a minimal delaying.Delayer that records EnqueueWork calls.
type stubDelayer struct {
	Err  error
	mu   sync.Mutex
	args [][]any
}

func (s *stubDelayer) ID() string          { return "stub" }
func (s *stubDelayer) Implementation() any { return s }
func (s *stubDelayer) EnqueueWork(_ context.Context, _ delaying.Params, a ...any) error {
	s.mu.Lock()
	s.args = append(s.args, a)
	s.mu.Unlock()
	return s.Err
}
func (s *stubDelayer) EnqueueWorkMulti(_ context.Context, _ delaying.Params, _ ...[]any) error {
	return s.Err
}
func (s *stubDelayer) calls() [][]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([][]any, len(s.args))
	copy(out, s.args)
	return out
}

func TestDelayOnIntentCreated_NilPanics(t *testing.T) {
	orig := OnIntentCreated
	OnIntentCreated = nil
	defer func() { OnIntentCreated = orig }()

	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic when OnIntentCreated is nil")
		}
	}()
	_ = DelayOnIntentCreated(context.Background(), "spot1", "intent1")
}

func TestDelayOnIntentCreated_Success(t *testing.T) {
	stub := &stubDelayer{}
	orig := OnIntentCreated
	OnIntentCreated = stub
	defer func() { OnIntentCreated = orig }()

	if err := DelayOnIntentCreated(context.Background(), "spot1", "intent1"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	calls := stub.calls()
	if len(calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(calls))
	}
	if len(calls[0]) != 2 || calls[0][0] != "spot1" || calls[0][1] != "intent1" {
		t.Errorf("unexpected args: %v", calls[0])
	}
}

func TestDelayOnIntentCreated_Error(t *testing.T) {
	wantErr := errors.New("enqueue failed")
	stub := &stubDelayer{Err: wantErr}
	orig := OnIntentCreated
	OnIntentCreated = stub
	defer func() { OnIntentCreated = orig }()

	err := DelayOnIntentCreated(context.Background(), "spot1", "intent1")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, wantErr) {
		t.Errorf("error %v does not wrap %v", err, wantErr)
	}
}
