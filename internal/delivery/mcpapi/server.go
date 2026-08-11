package mcpapi

import (
	"context"
	"fmt"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/user"
)

type Server struct {
	plans     *app.PlanService
	flows     *app.FlowService
	processes *app.ProcessService
	users     *app.UserService
	projects  *app.ProjectService
	repo      app.UserRepository
	clock     app.Clock
	version   string
}

func New(plans *app.PlanService, flows *app.FlowService, processes *app.ProcessService, users *app.UserService, projects *app.ProjectService, repo app.UserRepository, clock app.Clock, version string) *Server {
	return &Server{
		plans: plans, flows: flows, processes: processes, users: users, projects: projects, repo: repo,
		clock: clock, version: version,
	}
}

func (s *Server) userNames(ctx context.Context) map[string]string {
	names := map[string]string{}
	users, err := s.repo.List(ctx)
	if err != nil {
		return names
	}
	for _, u := range users {
		names[u.ID] = u.Display()
	}
	return names
}

func (s *Server) Handler() http.Handler {
	inner := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		caller, ok := callerFrom(r.Context())
		if !ok {
			return nil
		}
		return s.serverFor(caller)
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})

	return s.withCaller(inner)
}

func (s *Server) withCaller(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		caller, err := s.users.EnsureGuest(r.Context())
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		next.ServeHTTP(w, r.WithContext(withCaller(r.Context(), caller)))
	})
}

type contextKey string

const callerKey contextKey = "lightmap.mcp.caller"

func withCaller(ctx context.Context, u *user.User) context.Context {
	return context.WithValue(ctx, callerKey, u)
}

func callerFrom(ctx context.Context) (*user.User, bool) {
	u, ok := ctx.Value(callerKey).(*user.User)
	return u, ok
}

func textResult(body string) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: body}}}, nil, nil
}

func textResultf(format string, args ...any) (*mcp.CallToolResult, any, error) {
	return textResult(fmt.Sprintf(format, args...))
}
