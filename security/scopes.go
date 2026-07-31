package security

type Scope string

const (
	ScopeAdminMe Scope = "admin:me"
)

// sentinelScopes are single-purpose scopes minted onto a token that
// represents a narrow, not-yet-fully-authenticated state — a forced
// password reset, a pending MFA verification, etc. A token carrying
// only sentinel scopes must never satisfy the admin:me "any
// authenticated admin" bypass in Authorize: it should be usable for
// exactly the one completion endpoint its scope names, nothing else.
var sentinelScopes = map[string]bool{
	"system:pwd_reset_required": true,
	"system:mfa_required":       true,
}

// isSentinelOnly reports whether every scope the token carries is a
// sentinel scope (and it carries at least one) — i.e. this token
// represents an incomplete login, not a real session.
func isSentinelOnly(tokenScopes []string) bool {
	if len(tokenScopes) == 0 {
		return false
	}
	for _, s := range tokenScopes {
		if !sentinelScopes[s] {
			return false
		}
	}
	return true
}
