// Copyright 2026 Sneat
// Package bot4togd is the Togethered-owned application boundary for bot
// delivery.  It deliberately re-exports only the presentation models that
// delivery needs, keeping platform persistence packages out of sneat-bots.
package bot4togd

import (
	"github.com/sneat-co/sneat-core-modules/invitus/dbo4invitus"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
)

type (
	UserEntry     = dbo4userus.UserEntry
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

var NewUserEntry = dbo4userus.NewUserEntry
