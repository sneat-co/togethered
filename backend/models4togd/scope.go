package models4togd

import "github.com/strongo/validation"

type Scope string

const (
	ScopePublic    Scope = "public"    // For anyone
	ScopePrivate   Scope = "private"   // For creator and explicitly assigned users
	ScopeProtected Scope = "protected" // For creator and friends of the creator
)

func GetScopeEmoji(v Scope) string {
	switch v {
	case ScopePublic:
		return "🌍"
	case ScopePrivate:
		return "🔒"
	case ScopeProtected:
		return "🛡️"
	default:
		return ""
	}
}

func validateScopeField(name string, scope Scope) error {
	switch scope {
	case ScopePrivate, ScopeProtected, ScopePublic:
		return nil // OK
	case "":
		return validation.NewErrRecordIsMissingRequiredField(name)
	default:
		return validation.NewErrBadRecordFieldValue(name, string(scope))
	}
}
