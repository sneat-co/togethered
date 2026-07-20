package integration4togd

import (
	"context"
	"log/slog"

	"github.com/sneat-co/togethered/backend/facade4togd"
)

// attentionRaiser maps the extension's AttentionRaiser port onto the platform's
// attention system. The real attention-system wiring comes after the paymentus
// facade rework; for now the adapter logs a structured event and returns nil so
// the port contract is satisfied and the wiring point is established.
type attentionRaiser struct{}

func (attentionRaiser) RaiseAttention(ctx context.Context, spotID, outingID string) error {
	slog.InfoContext(ctx, "attention raised",
		"spotID", spotID,
		"outingID", outingID,
		"action", "raise",
	)
	return nil
}

func (attentionRaiser) ResolveAttention(ctx context.Context, spotID, outingID string) error {
	slog.InfoContext(ctx, "attention resolved",
		"spotID", spotID,
		"outingID", outingID,
		"action", "resolve",
	)
	return nil
}

// NewAttentionRaiser returns the host's AttentionRaiser adapter.
func NewAttentionRaiser() facade4togd.AttentionRaiser { return attentionRaiser{} }
