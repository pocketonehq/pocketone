// Package granttypesv1 holds what an API token grants: its owner, scopes (with values) and audience, the rules for
// reading and combining scope lists, and a token check's verdict. It isn't a contract: api-tokens/v1 issues
// grants, api-tokens.verify/v1 and instance.tokens/v1 answer with them.
package granttypesv1

import (
	"regexp"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Grant is what a verified token allows.
type Grant struct {
	TokenID         string   `json:"tokenId"`
	Name            string   `json:"name,omitempty"` // the token's label
	OwnerCollection string   `json:"ownerCollection"`
	OwnerID         string   `json:"ownerId"`
	Scopes          []string `json:"scopes"`             // empty: the owner's full rights
	Audience        string   `json:"audience,omitempty"` // the resource it's bound to (RFC 8707), or ""
	ClientID        string   `json:"clientId,omitempty"` // the OAuth client it was issued to, or ""

	Owner *core.Record `json:"-"` // the owner's record (inside the app)
}

// HasScope reports whether the token may act with scope: unscoped tokens have every scope. A bare name ("instances")
// is held by "instances" and by any "instances=<value>"; "instances=abc" is held by "instances" or "instances=abc".
func (g *Grant) HasScope(scope string) bool { return HoldsScope(g.Scopes, scope) }

// HasScopeFor reports whether the token may act with scope on value: it holds the scope with no value (every value),
// or holds "scope=value". Unscoped tokens may.
func (g *Grant) HasScopeFor(scope, value string) bool {
	return HoldsScope(g.Scopes, JoinScope(scope, value))
}

// ScopeValues lists the values the token holds scope for. all is true when it holds the scope for every value (an
// unscoped token, or the bare name); otherwise values may be empty (it doesn't hold the scope).
func (g *Grant) ScopeValues(scope string) (values []string, all bool) {
	return ValuesOf(g.Scopes, scope)
}

var scopeValueRe = regexp.MustCompile(`^[A-Za-z0-9._:@/+-]{1,200}$`)

// ValidScopeValue reports whether value may follow a scope name ("name=value"): 1–200 letters, digits and . _ : @ / + -.
func ValidScopeValue(value string) bool { return scopeValueRe.MatchString(value) }

// ScopeValueSep joins a scope name and a value in a token's scope list: "instances=abc123".
const ScopeValueSep = "="

// SplitScope splits a token scope into its name and value ("" when it has none).
func SplitScope(scope string) (name, value string) {
	name, value, _ = strings.Cut(scope, ScopeValueSep)
	return name, value
}

// JoinScope is "name=value", or name when value is "".
func JoinScope(name, value string) string {
	if value == "" {
		return name
	}
	return name + ScopeValueSep + value
}

// HoldsScope reports whether a token with these scopes may act with scope (see [Grant.HasScope]). No scopes: every
// scope.
func HoldsScope(scopes []string, scope string) bool {
	if len(scopes) == 0 {
		return true
	}
	return holds(scopes, scope)
}

// holds is HoldsScope for a non-empty list (an empty one holds nothing).
func holds(scopes []string, scope string) bool {
	name, value := SplitScope(scope)
	for _, s := range scopes {
		n, v := SplitScope(s)
		if n == name && (v == "" || value == "" || v == value) {
			return true
		}
	}
	return false
}

// CoversScope reports whether a token with these scopes may hand out scope to a token it creates: "instances" covers
// "instances" and "instances=abc"; "instances=abc" covers only "instances=abc". No scopes: everything.
func CoversScope(scopes []string, scope string) bool {
	if len(scopes) == 0 {
		return true
	}
	name, value := SplitScope(scope)
	for _, s := range scopes {
		n, v := SplitScope(s)
		if n == name && (v == "" || v == value) {
			return true
		}
	}
	return false
}

// ValuesOf is [Grant.ScopeValues] for a scope list. No scopes: every value.
func ValuesOf(scopes []string, scope string) (values []string, all bool) {
	if len(scopes) == 0 {
		return nil, true
	}
	for _, s := range scopes {
		n, v := SplitScope(s)
		if n != scope {
			continue
		}
		if v == "" {
			return nil, true
		}
		if !slices.Contains(values, v) {
			values = append(values, v)
		}
	}
	return values, false
}

// IntersectScopes is what both lists allow (both non-empty: an empty list here means nothing, not full rights):
// "instances" ∩ "instances=abc" is "instances=abc". The result is sorted.
func IntersectScopes(a, b []string) []string {
	out := []string{}
	add := func(s string) {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	for _, s := range b {
		name, value := SplitScope(s)
		if CoversScope(a, s) && len(a) > 0 {
			add(s)
			continue
		}
		if value == "" { // b holds every value: keep a's values of it
			for _, x := range a {
				if n, _ := SplitScope(x); n == name {
					add(x)
				}
			}
		}
	}
	slices.Sort(out)
	return out
}

// Verification is whether the token is valid and, when it is, what it grants.
type Verification struct {
	Valid bool `json:"valid"`
	// Reason says why a token isn't valid: "invalid" (unknown, malformed or revoked) or "expired".
	Reason string `json:"reason,omitempty"`
	Grant  *Grant `json:"grant,omitempty"`
}

// Reasons a token isn't valid.
const (
	Invalid = "invalid"
	Expired = "expired"
)
