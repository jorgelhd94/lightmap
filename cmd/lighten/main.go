package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/jorgelhd94/lighten/internal/app"
	"github.com/jorgelhd94/lighten/internal/delivery/httpapi"
	"github.com/jorgelhd94/lighten/internal/delivery/mcpapi"
	"github.com/jorgelhd94/lighten/internal/domain/auth"
	"github.com/jorgelhd94/lighten/internal/infra/sqlite"
	"github.com/jorgelhd94/lighten/internal/infra/system"
	"github.com/jorgelhd94/lighten/internal/ui"
)

const version = "0.1.0"

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))

	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "serve":
		err = runServe(os.Args[2:])
	case "token":
		err = runToken(os.Args[2:])
	case "source":
		err = runSource(os.Args[2:])
	case "seed":
		err = runSeed(os.Args[2:])
	case "version":
		fmt.Println("lighten", version)
	default:
		usage()
		os.Exit(2)
	}

	if err != nil {
		slog.Error("command failed", "error", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `lighten — code map and reviewable plans for AI agents

Usage:
  lighten serve                     Run the server (web UI + REST API + MCP)
  lighten source add --name <name>  Register a source for plans to hang off
  lighten source list               Show the registered sources
  lighten token --login <login>     Issue a token for Claude Code or the CLI
  lighten seed                      Insert a demo source and four demo plans
  lighten version

`)
}

type config struct {
	dbPath     string
	addr       string
	baseURL    string
	localLogin string
	openMCP    bool
}

func loadConfig(fs *flag.FlagSet, args []string) (config, error) {
	cfg := config{
		dbPath:     envOr("LIGHTEN_DB", filepath.Join("data", "lighten.db")),
		addr:       ":" + envOr("LIGHTEN_PORT", "8080"),
		baseURL:    envOr("LIGHTEN_BASE_URL", "http://localhost:8080"),
		localLogin: envOr("LIGHTEN_LOCAL_USER", "local"),
		openMCP:    envOr("LIGHTEN_MCP_OPEN", "") == "true",
	}
	fs.StringVar(&cfg.dbPath, "db", cfg.dbPath, "path to the SQLite database")
	fs.StringVar(&cfg.addr, "addr", cfg.addr, "address to listen on")
	fs.StringVar(&cfg.baseURL, "base-url", cfg.baseURL, "public base URL, used in links handed to the agent")
	fs.StringVar(&cfg.localLogin, "local-user", cfg.localLogin, "identity used by the web UI until GitHub login exists; empty disables it")
	fs.BoolVar(&cfg.openMCP, "open-mcp", cfg.openMCP, "serve /mcp without a token; only safe when nothing but this machine can reach the port")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// services is the composition root: the only place that knows which concrete
// implementation sits behind each port.
type services struct {
	db      *sqlite.DB
	plans   *app.PlanService
	auth    *app.AuthService
	sources *sqlite.SourceRepo
	users   *sqlite.UserRepo
	clock   app.Clock
	ids     app.IDGenerator
}

func wire(cfg config) (*services, error) {
	if dir := filepath.Dir(cfg.dbPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("creating data directory: %w", err)
		}
	}
	db, err := sqlite.Open(cfg.dbPath)
	if err != nil {
		return nil, err
	}

	var (
		clock   app.Clock       = system.Clock{}
		ids     app.IDGenerator = system.UUIDGenerator{}
		secrets                 = system.SecretGenerator{}
	)
	planRepo := sqlite.NewPlanRepo(db)
	commentRepo := sqlite.NewCommentRepo(db)
	sourceRepo := sqlite.NewSourceRepo(db)
	userRepo := sqlite.NewUserRepo(db)
	tokenRepo := sqlite.NewTokenRepo(db)

	return &services{
		db:      db,
		plans:   app.NewPlanService(planRepo, commentRepo, sourceRepo, clock, ids, cfg.baseURL),
		auth:    app.NewAuthService(tokenRepo, userRepo, clock, ids, secrets),
		sources: sourceRepo,
		users:   userRepo,
		clock:   clock,
		ids:     ids,
	}, nil
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	cfg, err := loadConfig(fs, args)
	if err != nil {
		return err
	}

	svc, err := wire(cfg)
	if err != nil {
		return err
	}
	defer svc.db.Close()

	assets, err := ui.FS()
	if err != nil {
		return fmt.Errorf("loading embedded UI: %w", err)
	}

	handler := httpapi.NewHandler(svc.plans, svc.auth, svc.sources, svc.users, cfg.localLogin)
	mcpServer := mcpapi.New(svc.plans, svc.auth, svc.sources, svc.users, svc.clock, version)
	if cfg.openMCP {
		login := cfg.localLogin
		if login == "" {
			return errors.New("--open-mcp needs a --local-user to attribute plans to")
		}
		mcpServer.OpenTo(login)
		slog.Warn("MCP is open: any client that can reach this port can write plans",
			"attributed_to", login, "addr", cfg.addr)
	}
	router := httpapi.NewRouter(httpapi.RouterConfig{
		Handler:    handler,
		MCPHandler: mcpServer.Handler(),
		UI:         assets,
	})

	server := &http.Server{
		Addr:              cfg.addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("lighten is listening", "addr", cfg.addr, "base_url", cfg.baseURL, "db", cfg.dbPath)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

func runToken(args []string) error {
	fs := flag.NewFlagSet("token", flag.ContinueOnError)
	login := fs.String("login", "local", "GitHub login the token belongs to")
	name := fs.String("name", "", "display name, used when the user does not exist yet")
	scope := fs.String("scope", string(auth.ScopeMCP), "token scope: mcp, cli or ui")
	label := fs.String("label", "", "what this token is for")
	days := fs.Int("days", 0, "expiry in days; 0 means it never expires")

	cfg, err := loadConfig(fs, args)
	if err != nil {
		return err
	}
	svc, err := wire(cfg)
	if err != nil {
		return err
	}
	defer svc.db.Close()

	ctx := context.Background()
	owner, err := svc.auth.EnsureUser(ctx, *login, *name, "")
	if err != nil {
		return err
	}

	var ttl time.Duration
	if *days > 0 {
		ttl = time.Duration(*days) * 24 * time.Hour
	}
	secret, token, err := svc.auth.IssueToken(ctx, owner.ID, auth.Scope(*scope), *label, ttl)
	if err != nil {
		return err
	}

	fmt.Printf("token for %s (scope %s, id %s):\n\n  %s\n\nStore it now, it is not recoverable.\n",
		owner.Display(), token.Scope, token.ID, secret)
	return nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
