package integration4togd

import (
	"context"
	"testing"
)

func TestNewAttentionRaiser(t *testing.T) {
	ar := NewAttentionRaiser()
	if ar == nil {
		t.Fatal("expected non-nil AttentionRaiser")
	}
	_ = ar
}

func TestAttentionRaiser_RaiseAttention(t *testing.T) {
	ar := NewAttentionRaiser()
	if err := ar.RaiseAttention(context.Background(), "sp1", "out1"); err != nil {
		t.Fatalf("RaiseAttention: %v", err)
	}
}

func TestAttentionRaiser_ResolveAttention(t *testing.T) {
	ar := NewAttentionRaiser()
	if err := ar.ResolveAttention(context.Background(), "sp1", "out1"); err != nil {
		t.Fatalf("ResolveAttention: %v", err)
	}
}
