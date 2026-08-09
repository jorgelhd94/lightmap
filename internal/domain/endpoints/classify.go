package endpoints

import "strings"

// Middleware names are the codebase's own, so a fixed list of them would only ever describe one
// codebase. These are the shapes Go HTTP middleware converges on instead — a name saying it
// authenticates, one saying it requires something, one binding a resource into the context — and
// they are patterns rather than a whitelist so an unfamiliar repository still classifies.
var patterns = []struct {
	match func(string) bool
	kind  GuardKind
}{
	{func(n string) bool {
		return contains(n, "authenticate", "authentication", "authmiddleware", "bearer", "jwt", "basicauth", "apikey")
	}, GuardAuth},
	{func(n string) bool {
		return contains(n, "permission", "authorize", "authorizer", "requirerole", "rbac", "scope")
	}, GuardPermission},
	{func(n string) bool { return contains(n, "idempotency", "idempotent") }, GuardIdempotency},
	{func(n string) bool { return strings.HasSuffix(n, "ctx") || contains(n, "context") }, GuardBinding},
	// Last, because "require" is the broadest signal here and the others are more specific.
	{func(n string) bool { return contains(n, "require", "verified", "mustbe") }, GuardPermission},
}

// Classify reads what a middleware does from what it is called. It answers Unknown rather than
// guessing, because an inventory that silently calls something a guard is worse than one that
// admits it does not know.
func Classify(name string) GuardKind {
	lower := strings.ToLower(lastSegment(name))
	for _, p := range patterns {
		if p.match(lower) {
			return p.kind
		}
	}
	return GuardUnknown
}

// NewGuard names a middleware and classifies it in one step.
func NewGuard(name string) Guard {
	return Guard{Name: name, Kind: Classify(name)}
}

// The selector is what carries the meaning: deps.AuthMdw.Authenticate is about Authenticate, and
// the receiver only says where it came from. Arguments are cut first, because a dot inside a
// literal — RequirePermission("accounts.write") — otherwise wins the search for the last one.
func lastSegment(name string) string {
	if i := strings.IndexByte(name, '('); i >= 0 {
		name = name[:i]
	}
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}

func contains(name string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(name, needle) {
			return true
		}
	}
	return false
}
