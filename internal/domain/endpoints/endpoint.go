// Package endpoints models the HTTP surface a codebase exposes: every route, the guards that wrap
// it, and whether anything is actually checking who is calling.
package endpoints

import (
	"fmt"
	"sort"
	"strings"
)

// GuardKind is what a piece of middleware does to a request, which is the only thing the inventory
// needs from it. Anything unrecognised stays Unknown rather than being guessed at.
type GuardKind string

const (
	// GuardAuth establishes who is calling. Its absence is what makes an endpoint open.
	GuardAuth GuardKind = "auth"
	// GuardPermission decides whether that caller may do this. It presumes GuardAuth ran.
	GuardPermission GuardKind = "permission"
	// GuardBinding loads a resource into the context. It reads the request, it does not gate it.
	GuardBinding GuardKind = "binding"
	// GuardIdempotency makes a repeat safe, which is a correctness guard rather than a security one.
	GuardIdempotency GuardKind = "idempotency"
	GuardUnknown     GuardKind = "unknown"
)

// Guard is one middleware in a route's chain, named exactly as the source names it.
type Guard struct {
	Name string
	Kind GuardKind
}

// Location is a place in the source, which is what makes a claim about it checkable.
type Location struct {
	File string
	Line int
}

// Endpoint is one route, with the whole chain that wraps it — inherited from every enclosing
// scope plus whatever was attached to the call itself.
type Endpoint struct {
	Method  string
	Path    string
	Handler string
	Guards  []Guard
	// Where the route is registered.
	File string
	Line int
	// Where the handler is written, when it could be resolved. That is the line a reader wants:
	// the registration says which handler, and this says what it does.
	HandlerAt Location
	// Registered under a condition, so it may not exist in a given deployment.
	Conditional bool
}

// Protected reports whether anything establishes who is calling. Permission without auth does not
// count: it is a check on an identity nobody verified.
func (e Endpoint) Protected() bool {
	return e.has(GuardAuth)
}

// Authorized reports whether the caller's identity is also checked against what they may do.
func (e Endpoint) Authorized() bool {
	return e.has(GuardPermission)
}

func (e Endpoint) has(kind GuardKind) bool {
	for _, g := range e.Guards {
		if g.Kind == kind {
			return true
		}
	}
	return false
}

// GuardsOf lists the guards of one kind, in the order the request meets them.
func (e Endpoint) GuardsOf(kind GuardKind) []string {
	var out []string
	for _, g := range e.Guards {
		if g.Kind == kind {
			out = append(out, g.Name)
		}
	}
	return out
}

func (e Endpoint) String() string {
	return fmt.Sprintf("%s %s", e.Method, e.Path)
}

// Inventory is the whole HTTP surface of one codebase at one moment.
type Inventory struct {
	Endpoints []Endpoint
}

// Open lists the endpoints nobody is identifying the caller of, which is the question the whole
// inventory exists to answer.
func (i Inventory) Open() []Endpoint {
	var out []Endpoint
	for _, e := range i.Endpoints {
		if !e.Protected() {
			out = append(out, e)
		}
	}
	return out
}

// Counts is the summary a reader takes in before any of the rows.
type Counts struct {
	Total       int
	Protected   int
	Open        int
	Authorized  int
	Conditional int
	ByMethod    map[string]int
}

func (i Inventory) Counts() Counts {
	c := Counts{Total: len(i.Endpoints), ByMethod: map[string]int{}}
	for _, e := range i.Endpoints {
		c.ByMethod[e.Method]++
		if e.Protected() {
			c.Protected++
		} else {
			c.Open++
		}
		if e.Authorized() {
			c.Authorized++
		}
		if e.Conditional {
			c.Conditional++
		}
	}
	return c
}

// Sort orders the inventory by path and then by method, which is how someone reads a route table
// looking for a gap rather than looking for a specific route.
func (i *Inventory) Sort() {
	sort.SliceStable(i.Endpoints, func(a, b int) bool {
		if i.Endpoints[a].Path != i.Endpoints[b].Path {
			return i.Endpoints[a].Path < i.Endpoints[b].Path
		}
		return i.Endpoints[a].Method < i.Endpoints[b].Method
	})
}

// JoinPath composes the prefixes of nested scopes into the route a client actually calls. chi
// treats "/" as the scope's own root, so it contributes nothing beyond the prefix.
func JoinPath(parts ...string) string {
	var b strings.Builder
	for _, part := range parts {
		part = strings.TrimSuffix(part, "/")
		if part == "" {
			continue
		}
		if !strings.HasPrefix(part, "/") {
			b.WriteString("/")
		}
		b.WriteString(part)
	}
	if b.Len() == 0 {
		return "/"
	}
	return b.String()
}
