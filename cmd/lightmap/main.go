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

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/delivery/httpapi"
	"github.com/jorgelhd94/lightmap/internal/delivery/mcpapi"
	"github.com/jorgelhd94/lightmap/internal/infra/sqlite"
	"github.com/jorgelhd94/lightmap/internal/infra/system"
	"github.com/jorgelhd94/lightmap/internal/ui"
)

// A var, not a const: the release build stamps the tag onto it with -ldflags -X.
var version = "0.1.0"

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
	case "project":
		err = runProject(os.Args[2:])
	case "plan":
		err = runPlan(os.Args[2:])
	case "routes":
		err = runRoutes(os.Args[2:])
	case "flow":
		err = runFlow(os.Args[2:])
	case "tasks":
		err = runTasks(os.Args[2:])
	case "seed":
		err = runSeed(os.Args[2:])
	case "version":
		fmt.Println("lightmap", version)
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
	fmt.Fprint(os.Stderr, `lightmap — code map and reviewable plans for AI agents

Usage:
  lightmap serve                     Run the server (web UI + REST API + MCP, no auth)
  lightmap project add --name <name> Create a project for plans to be filed under
  lightmap project list              Show the projects plans are filed under
  lightmap project rm --name <name>  Remove a project that has no plans
  lightmap plan move --to <name>     Refile plans under another project (--from or --plan)
  lightmap routes <dir>              List the HTTP surface of a chi codebase and what guards it
  lightmap flow check <id> [repo]    Check a traced flow against the code as it stands now
  lightmap tasks <dir>               Show queued work: what enqueues it and what runs it
  lightmap seed                      Insert a demo project and four demo plans
  lightmap version

`)
}

type config struct {
	dbPath  string
	addr    string
	baseURL string
}

func loadConfig(fs *flag.FlagSet, args []string) (config, error) {
	cfg := config{
		dbPath:  envOr("LIGHTMAP_DB", filepath.Join("data", "lightmap.db")),
		addr:    ":" + envOr("LIGHTMAP_PORT", "8080"),
		baseURL: envOr("LIGHTMAP_BASE_URL", "http://localhost:8080"),
	}
	fs.StringVar(&cfg.dbPath, "db", cfg.dbPath, "path to the SQLite database")
	fs.StringVar(&cfg.addr, "addr", cfg.addr, "address to listen on")
	fs.StringVar(&cfg.baseURL, "base-url", cfg.baseURL, "public base URL, used in links handed to the agent")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	return cfg, nil
}

type services struct {
	db         *sqlite.DB
	plans      *app.PlanService
	flows      *app.FlowService
	processes  *app.ProcessService
	traceLog   *sqlite.TraceChangeRepo
	users      *app.UserService
	projects   *sqlite.ProjectRepo
	projectSvc *app.ProjectService
	userRepo   *sqlite.UserRepo
	clock      app.Clock
	ids        app.IDGenerator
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
		clock app.Clock       = system.Clock{}
		ids   app.IDGenerator = system.UUIDGenerator{}
	)
	planRepo := sqlite.NewPlanRepo(db)
	commentRepo := sqlite.NewCommentRepo(db)
	projectRepo := sqlite.NewProjectRepo(db)
	changeRepo := sqlite.NewChangeRepo(db)
	userRepo := sqlite.NewUserRepo(db)
	flowRepo := sqlite.NewFlowRepo(db)
	processRepo := sqlite.NewProcessRepo(db)
	traceChanges := sqlite.NewTraceChangeRepo(db)

	return &services{
		db:         db,
		plans:      app.NewPlanService(planRepo, commentRepo, projectRepo, changeRepo, clock, ids, cfg.baseURL),
		flows:      app.NewFlowService(flowRepo, projectRepo, clock, ids, cfg.baseURL),
		processes:  app.NewProcessService(processRepo, projectRepo, clock, ids, cfg.baseURL),
		traceLog:   traceChanges,
		users:      app.NewUserService(userRepo, clock, ids),
		projects:   projectRepo,
		projectSvc: app.NewProjectService(projectRepo, planRepo, clock, ids),
		userRepo:   userRepo,
		clock:      clock,
		ids:        ids,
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

	handler := httpapi.NewHandler(svc.plans, svc.flows, svc.processes, svc.traceLog, svc.users, svc.projectSvc, svc.userRepo)
	mcpServer := mcpapi.New(svc.plans, svc.flows, svc.processes, svc.users, svc.projectSvc, svc.userRepo, svc.clock, version)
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
		slog.Info("lightmap is listening", "addr", cfg.addr, "base_url", cfg.baseURL, "db", cfg.dbPath)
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

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
