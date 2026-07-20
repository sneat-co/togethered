// Copyright 2026 Sneat
// Package user exposes the small user presentation model required by
// Togethered bot delivery without exposing the platform's DBO package.
package user

import "github.com/sneat-co/sneat-core-modules/userus/dbo4userus"

type UserEntry = dbo4userus.UserEntry

var NewUserEntry = dbo4userus.NewUserEntry
