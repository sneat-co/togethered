// Copyright 2026 Sneat
// Package invite exposes the narrow invite presentation model used by
// Togethered bot delivery.
package invite

import "github.com/sneat-co/sneat-core-modules/invitus/dbo4invitus"

type (
	InviteDbo     = dbo4invitus.InviteDbo
	InviteBase    = dbo4invitus.InviteBase
	InviteFrom    = dbo4invitus.InviteFrom
	InviteContact = dbo4invitus.InviteContact
	InviteStatus  = dbo4invitus.InviteStatus
	InviteType    = dbo4invitus.InviteType
	InviteChannel = dbo4invitus.InviteChannel
)

const (
	InviteStatusSending = dbo4invitus.InviteStatusSending
	InviteStatusSent    = dbo4invitus.InviteStatusSent
	InviteTypeMass      = dbo4invitus.InviteTypeMass
)
