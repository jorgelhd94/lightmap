package chiscan_test

import (
	"strings"
	"testing"

	"github.com/jorgelhd94/lightmap/internal/domain/endpoints"
	"github.com/jorgelhd94/lightmap/internal/infra/chiscan"
)

func scanFixture(t *testing.T) endpoints.Inventory {
	t.Helper()
	inv, err := chiscan.Scan("testdata/router")
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	return inv
}

func find(t *testing.T, inv endpoints.Inventory, method, path string) endpoints.Endpoint {
	t.Helper()
	for _, e := range inv.Endpoints {
		if e.Method == method && e.Path == path {
			return e
		}
	}
	t.Fatalf("no %s %s in:\n%s", method, path, list(inv))
	return endpoints.Endpoint{}
}

func list(inv endpoints.Inventory) string {
	var b strings.Builder
	for _, e := range inv.Endpoints {
		b.WriteString("  " + e.String() + "\n")
	}
	return b.String()
}

func TestScanFindsEveryRouteAndNothingElse(t *testing.T) {
	inv := scanFixture(t)

	want := []string{
		"GET /healthz",
		"GET /api/v1/status",
		"POST /api/v1/auth/login",
		"POST /api/v1/callback/provider",
		"POST /api/v1/payouts",
		"GET /api/v1/kyc-mock/errors",
		"GET /api/v1/me",
		"GET /api/v1/accounts/{accountId}",
		"PUT /api/v1/accounts/{accountId}",
		"DELETE /api/v1/accounts/{accountId}/holds/{holdId}",
		"POST /api/v1/admin/imports/csv-payins-upload",
		"GET /api/v1/admin/merchants",
		"PATCH /api/v1/admin/merchants/{id}",
	}

	if len(inv.Endpoints) != len(want) {
		t.Fatalf("found %d endpoints, want %d:\n%s", len(inv.Endpoints), len(want), list(inv))
	}
	for _, w := range want {
		parts := strings.SplitN(w, " ", 2)
		find(t, inv, parts[0], parts[1])
	}
}

// The prefix these answer on is in the Mount, in another function, in another file. Getting this
// wrong silently reports a whole admin surface at the wrong paths.
func TestAMountedRouterCarriesThePrefixFromItsMount(t *testing.T) {
	inv := scanFixture(t)
	e := find(t, inv, "POST", "/api/v1/admin/imports/csv-payins-upload")
	if !e.Protected() {
		t.Errorf("app.Use above it authenticates the whole router, guards: %v", e.Guards)
	}
}

func TestUseAppliesToTheScopeAndDoesNotEscapeIt(t *testing.T) {
	inv := scanFixture(t)

	if find(t, inv, "GET", "/api/v1/me").Protected() != true {
		t.Error("Use inside the Group authenticates everything after it")
	}
	// Registered before the Group, in the same Route scope.
	if find(t, inv, "GET", "/api/v1/status").Protected() {
		t.Error("a Use inside a nested Group must not reach back out of it")
	}
	if find(t, inv, "POST", "/api/v1/auth/login").Protected() {
		t.Error("login is the endpoint that cannot require being logged in")
	}
}

func TestWithWrapsOneCallAndChains(t *testing.T) {
	inv := scanFixture(t)

	callback := find(t, inv, "POST", "/api/v1/callback/provider")
	if len(callback.Guards) != 1 || callback.Guards[0].Kind != endpoints.GuardUnknown {
		t.Errorf("a signature check is not a recognised guard kind, got %v", callback.Guards)
	}

	payouts := find(t, inv, "POST", "/api/v1/payouts")
	if !payouts.Protected() {
		t.Error("the first With authenticates")
	}
	if len(payouts.GuardsOf(endpoints.GuardIdempotency)) != 1 {
		t.Errorf("the second With adds idempotency, got %v", payouts.Guards)
	}

	// A With on one call must not leak onto the next route in the same scope.
	if got := find(t, inv, "GET", "/api/v1/status").Guards; len(got) != 0 {
		t.Errorf("With wraps its own call only, got %v", got)
	}
}

// Two routes on the same path differ only by what wraps them, which is exactly the case an
// inventory has to keep apart.
func TestGuardsAccumulateFromEveryEnclosingScope(t *testing.T) {
	inv := scanFixture(t)

	read := find(t, inv, "GET", "/api/v1/accounts/{accountId}")
	write := find(t, inv, "PUT", "/api/v1/accounts/{accountId}")

	if !read.Protected() || len(read.GuardsOf(endpoints.GuardBinding)) != 1 {
		t.Errorf("read inherits auth from the Group and the binding from its Route: %v", read.Guards)
	}
	if read.Authorized() {
		t.Error("the read has no permission check")
	}
	if !write.Authorized() {
		t.Errorf("the write adds one with With: %v", write.Guards)
	}
}

func TestARouteBehindAConditionSaysSo(t *testing.T) {
	inv := scanFixture(t)

	if !find(t, inv, "GET", "/api/v1/kyc-mock/errors").Conditional {
		t.Error("a route registered inside an if may not exist in a deployment")
	}
	if find(t, inv, "GET", "/api/v1/status").Conditional {
		t.Error("an unconditional route must not be marked")
	}
}

func TestEveryEndpointCanBeCited(t *testing.T) {
	inv := scanFixture(t)
	for _, e := range inv.Endpoints {
		if e.File == "" || e.Line == 0 {
			t.Errorf("%s has no citation", e)
		}
		if e.Handler == "" {
			t.Errorf("%s names no handler", e)
		}
	}
}

func TestTheSurfaceIsCounted(t *testing.T) {
	c := scanFixture(t).Counts()
	if c.Total != 13 {
		t.Fatalf("total = %d, want 13", c.Total)
	}
	if c.Open != 5 {
		t.Errorf("open = %d, want 5 (healthz, status, login, provider callback, kyc-mock)", c.Open)
	}
	if c.Conditional != 1 {
		t.Errorf("conditional = %d, want 1", c.Conditional)
	}
}

// The citation a route carries is where it is registered. What a reader wants is where the
// handler is written, and resolving it is the difference between reading the trace and searching
// for it — in a real router the same method name sits on five different types.
func TestTheHandlerBodyIsResolvedThroughTheDepsStruct(t *testing.T) {
	inv := scanFixture(t)
	e := find(t, inv, "GET", "/api/v1/status")

	if e.HandlerAt.File == "" {
		t.Fatalf("%s did not resolve its handler %q", e, e.Handler)
	}
	if e.HandlerAt.Line == e.Line {
		t.Errorf("the handler body is not the registration line")
	}
	if e.HandlerAt.File != "routes.go" {
		t.Errorf("HandlerAt = %s:%d", e.HandlerAt.File, e.HandlerAt.Line)
	}
}
