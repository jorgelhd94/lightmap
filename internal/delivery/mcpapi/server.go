package mcpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/jorgelhd94/lighten/internal/app"
	"github.com/jorgelhd94/lighten/internal/domain/auth"
)

type Server struct {
	plans   *app.PlanService
	auth    *app.AuthService
	sources app.SourceRepository
	users   app.UserRepository
	clock   app.Clock
	version string
	// Login every unauthenticated call is attributed to. Empty means a bearer
	// token is required, which is the default and the only safe setting once the
	// port is reachable by anything but the machine itself.
	openLogin string
}

func New(plans *app.PlanService, authSvc *app.AuthService, sources app.SourceRepository, users app.UserRepository, clock app.Clock, version string) *Server {
	return &Server{plans: plans, auth: authSvc, sources: sources, users: users, clock: clock, version: version}
}

// OpenTo drops the token requirement and attributes every call to login.
//
// A plan records who wrote it, so an anonymous caller still needs an identity;
// without one the review trail says nothing about where a plan came from.
func (s *Server) OpenTo(login string) *Server {
	s.openLogin = strings.TrimSpace(login)
	return s
}

func (s *Server) userNames(ctx context.Context) map[string]string {
	names := map[string]string{}
	users, err := s.users.List(ctx)
	if err != nil {
		return names
	}
	for _, u := range users {
		names[u.ID] = u.Display()
	}
	return names
}

// Handler authenticates before the protocol layer sees the request, then builds
// a server whose tools already know who is calling.
func (s *Server) Handler() http.Handler {
	inner := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		identity, ok := identityFrom(r.Context())
		if !ok {
			return nil
		}
		return s.serverFor(identity)
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})

	return s.authenticate(inner)
}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		secret := bearerToken(r)
		if secret == "" {
			// A token still wins when one is sent, so opening the endpoint does
			// not silently relabel a client that was configured properly.
			if s.openLogin == "" {
				unauthorized(w, "missing bearer token")
				return
			}
			identity, err := s.anonymousIdentity(r.Context())
			if err != nil {
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
			next.ServeHTTP(w, r.WithContext(withIdentity(r.Context(), identity)))
			return
		}
		identity, err := s.auth.Authenticate(r.Context(), secret)
		if err != nil {
			if errors.Is(err, auth.ErrNotFound) || errors.Is(err, auth.ErrExpired) {
				unauthorized(w, "invalid or expired token")
				return
			}
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		if identity.Scope != auth.ScopeMCP {
			unauthorized(w, "this token is not scoped for mcp")
			return
		}
		next.ServeHTTP(w, r.WithContext(withIdentity(r.Context(), identity)))
	})
}

// anonymousIdentity resolves the open-mode login, creating the user on first
// call so a fresh install does not need a seed step before an agent can write.
func (s *Server) anonymousIdentity(ctx context.Context) (*app.Identity, error) {
	u, err := s.auth.EnsureUser(ctx, s.openLogin, "", "")
	if err != nil {
		return nil, err
	}
	return &app.Identity{User: u, Scope: auth.ScopeMCP}, nil
}

func unauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="lighten"`)
	http.Error(w, message, http.StatusUnauthorized)
}

func bearerToken(r *http.Request) string {
	scheme, value, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "bearer") {
		return ""
	}
	return strings.TrimSpace(value)
}

type contextKey string

const identityKey contextKey = "lighten.mcp.identity"

func withIdentity(ctx context.Context, identity *app.Identity) context.Context {
	return context.WithValue(ctx, identityKey, identity)
}

func identityFrom(ctx context.Context) (*app.Identity, bool) {
	identity, ok := ctx.Value(identityKey).(*app.Identity)
	return identity, ok
}

func textResult(body string) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: body}}}, nil, nil
}

func textResultf(format string, args ...any) (*mcp.CallToolResult, any, error) {
	return textResult(fmt.Sprintf(format, args...))
}
