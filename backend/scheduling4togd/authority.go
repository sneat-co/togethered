package scheduling4togd

import "context"

// InProcessAuthority is the co-located, single-platform Authority.
//
// Competios, this scheduling boundary, and the shared database all run inside
// one server, so the cross-service threat the Authority interface guards
// against — a separate service, or a browser masquerading as a trusted server
// caller — cannot arise here: the caller is always the in-process host. The
// acting user's authorization (e.g. the organiser's role on the competition)
// is enforced upstream at the Competios API before any scheduling call is made,
// and the Service has already validated the structural integrity of the Request
// or ConfirmationEvidence before consulting the Authority. This authority
// therefore authorizes every call it is asked about.
//
// It is the correct implementation for the single-platform deployment — not a
// stub: there is no additional trust decision to make when the request already
// arrived, authorized, at our own API and is being handled in our own process.
type InProcessAuthority struct{}

// NewInProcessAuthority returns the co-located host scheduling authority.
func NewInProcessAuthority() InProcessAuthority { return InProcessAuthority{} }

// AuthorizeSchedulingRequest authorizes the request: the caller is the trusted
// in-process host and the acting user was authorized upstream.
func (InProcessAuthority) AuthorizeSchedulingRequest(context.Context, Request) error {
	return nil
}

// VerifyScheduleConfirmation accepts the confirmation: it was recorded by an
// in-process host flow whose caller was already authorized upstream.
func (InProcessAuthority) VerifyScheduleConfirmation(context.Context, ConfirmationEvidence) error {
	return nil
}

var _ Authority = InProcessAuthority{}
