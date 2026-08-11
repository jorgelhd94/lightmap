package endpoints_test

import (
	"testing"

	"github.com/jorgelhd94/lightmap/internal/domain/endpoints"
)

func guarded(names ...string) endpoints.Endpoint {
	e := endpoints.Endpoint{Method: "POST", Path: "/api/v1/payouts"}
	for _, name := range names {
		e.Guards = append(e.Guards, endpoints.NewGuard(name))
	}
	return e
}

// Names shaped the way Go middleware is conventionally named, which is what the patterns read.
func TestClassifyReadsWhatAMiddlewareDoesFromItsName(t *testing.T) {
	cases := map[string]endpoints.GuardKind{
		"deps.AuthMdw.Authenticate":                        endpoints.GuardAuth,
		"deps.SessionAuthMdw.Authenticate":                 endpoints.GuardAuth,
		"deps.AuthorizerMdw.RequirePermission":             endpoints.GuardPermission,
		"deps.ComplianceAuthorizer.RequireVerifiedProfile": endpoints.GuardPermission,
		"deps.IdempotencyMdw.IdempotencyKey":               endpoints.GuardIdempotency,
		"deps.AccountParamMdw.AccountCtx":                  endpoints.GuardBinding,
		"deps.TenantParamMdw.TenantCtx":                    endpoints.GuardBinding,
		"deps.SignatureMiddleware.VerifySignature":         endpoints.GuardUnknown,
		"middleware.Logger":                                endpoints.GuardUnknown,
	}

	for name, want := range cases {
		if got := endpoints.Classify(name); got != want {
			t.Errorf("Classify(%q) = %q, want %q", name, got, want)
		}
	}
}

// Binding middleware reads the request, it does not gate it. Counting a *Ctx as protection is how
// an inventory ends up reporting a surface far safer than it is.
func TestBindingIsNotProtection(t *testing.T) {
	if guarded("deps.AccountParamMdw.AccountCtx").Protected() {
		t.Error("loading a resource into the context identifies nobody")
	}
	if !guarded("deps.AuthMdw.Authenticate", "deps.AccountParamMdw.AccountCtx").Protected() {
		t.Error("the chain does authenticate, whatever else is in it")
	}
}

// A permission check on an identity nobody established is not a protected endpoint.
func TestPermissionWithoutAuthDoesNotProtect(t *testing.T) {
	only := guarded("deps.AuthorizerMdw.RequirePermission")
	if only.Protected() {
		t.Error("checking what an unverified caller may do protects nothing")
	}
	if !only.Authorized() {
		t.Error("the permission check is still there and should be reported")
	}
}

func TestGuardsOfListsThemInTheOrderTheRequestMeetsThem(t *testing.T) {
	e := guarded("deps.AuthMdw.Authenticate", "deps.AccountParamMdw.UserCtx", "deps.AuthorizerMdw.RequirePermission")
	got := e.GuardsOf(endpoints.GuardAuth)
	if len(got) != 1 || got[0] != "deps.AuthMdw.Authenticate" {
		t.Fatalf("GuardsOf(auth) = %v", got)
	}
}

func TestCountsSummariseTheSurface(t *testing.T) {
	open := endpoints.Endpoint{Method: "GET", Path: "/api/v1/status"}
	conditional := endpoints.Endpoint{Method: "GET", Path: "/api/v1/kyc-mock/errors", Conditional: true}
	inv := endpoints.Inventory{Endpoints: []endpoints.Endpoint{
		guarded("deps.AuthMdw.Authenticate"),
		guarded("deps.AuthMdw.Authenticate", "deps.AuthorizerMdw.RequirePermission"),
		open,
		conditional,
	}}

	c := inv.Counts()
	if c.Total != 4 || c.Protected != 2 || c.Open != 2 || c.Authorized != 1 || c.Conditional != 1 {
		t.Fatalf("counts = %+v", c)
	}
	if c.ByMethod["POST"] != 2 || c.ByMethod["GET"] != 2 {
		t.Errorf("ByMethod = %v", c.ByMethod)
	}
	if len(inv.Open()) != 2 {
		t.Errorf("Open() returned %d endpoints", len(inv.Open()))
	}
}

// chi nests scopes, and "/" means the scope's own root rather than a segment of its own.
func TestJoinPathComposesNestedScopes(t *testing.T) {
	cases := []struct {
		parts []string
		want  string
	}{
		{[]string{"/api/v1", "/accounts", "/{id}"}, "/api/v1/accounts/{id}"},
		{[]string{"/api/v1", "/status"}, "/api/v1/status"},
		{[]string{"/api/v1/accounts", "/"}, "/api/v1/accounts"},
		{[]string{"/api/v1", "", "/x"}, "/api/v1/x"},
		{[]string{"api/v1", "accounts"}, "/api/v1/accounts"},
		{[]string{"/"}, "/"},
		{nil, "/"},
	}
	for _, c := range cases {
		if got := endpoints.JoinPath(c.parts...); got != c.want {
			t.Errorf("JoinPath(%v) = %q, want %q", c.parts, got, c.want)
		}
	}
}

func TestSortReadsLikeARouteTable(t *testing.T) {
	inv := endpoints.Inventory{Endpoints: []endpoints.Endpoint{
		{Method: "POST", Path: "/b"},
		{Method: "GET", Path: "/a"},
		{Method: "DELETE", Path: "/a"},
	}}
	inv.Sort()

	got := []string{inv.Endpoints[0].String(), inv.Endpoints[1].String(), inv.Endpoints[2].String()}
	want := []string{"DELETE /a", "GET /a", "POST /b"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sorted = %v, want %v", got, want)
		}
	}
}
