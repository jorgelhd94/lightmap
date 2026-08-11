package httpapi

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type RouterConfig struct {
	Handler    *Handler
	MCPHandler http.Handler
	UI         fs.FS
}

func NewRouter(cfg RouterConfig) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", cfg.Handler.health)

		r.Group(func(r chi.Router) {
			r.Use(cfg.Handler.identity)

			r.Get("/me", cfg.Handler.me)
			r.Get("/projects", cfg.Handler.listProjects)
			r.Post("/projects", cfg.Handler.createProject)
			r.Patch("/projects/{projectID}", cfg.Handler.updateProject)
			r.Delete("/projects/{projectID}", cfg.Handler.deleteProject)

			r.Route("/processes", func(r chi.Router) {
				r.Get("/", cfg.Handler.listProcesses)
				r.Get("/{processID}", cfg.Handler.getProcess)
				r.Delete("/{processID}", cfg.Handler.deleteProcess)
			})

			r.Route("/flows", func(r chi.Router) {
				r.Get("/", cfg.Handler.listFlows)
				r.Get("/{flowID}", cfg.Handler.getFlow)
				r.Delete("/{flowID}", cfg.Handler.deleteFlow)
			})

			r.Route("/plans", func(r chi.Router) {
				r.Get("/", cfg.Handler.listPlans)
				r.Get("/counts", cfg.Handler.planCounts)
				r.Post("/", cfg.Handler.createPlan)
				r.Get("/{planID}", cfg.Handler.getPlan)
				r.Patch("/{planID}", cfg.Handler.updatePlan)
				r.Get("/{planID}/markdown", cfg.Handler.getPlanMarkdown)
				r.Put("/{planID}/markdown", cfg.Handler.updatePlanMarkdown)
				r.Put("/{planID}/document", cfg.Handler.updatePlanDocument)
				r.Post("/{planID}/publish", cfg.Handler.publishPlan)
				r.Post("/{planID}/decision", cfg.Handler.decidePlan)
				r.Post("/{planID}/archive", cfg.Handler.archivePlan)
				r.Post("/{planID}/unarchive", cfg.Handler.unarchivePlan)
				r.Delete("/{planID}", cfg.Handler.deletePlan)
				r.Get("/{planID}/comments", cfg.Handler.listComments)
				r.Post("/{planID}/comments", cfg.Handler.addComment)
				r.Patch("/{planID}/blocks/{blockID}", cfg.Handler.updateBlock)
			})

			r.Post("/comments/{commentID}/resolve", cfg.Handler.resolveComment)
			r.Patch("/comments/{commentID}", cfg.Handler.editComment)
			r.Delete("/comments/{commentID}", cfg.Handler.deleteComment)
		})
	})

	if cfg.MCPHandler != nil {
		r.Handle("/mcp", cfg.MCPHandler)
		r.Handle("/mcp/*", cfg.MCPHandler)
	}

	if cfg.UI != nil {
		r.NotFound(spaHandler(cfg.UI))
	}
	return r
}

func spaHandler(ui fs.FS) http.HandlerFunc {
	files := http.FileServer(http.FS(ui))

	return func(w http.ResponseWriter, r *http.Request) {
		requested := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if requested == "" {
			requested = "index.html"
		}
		if _, err := fs.Stat(ui, requested); err != nil {
			serveIndex(w, r, ui)
			return
		}
		if strings.HasPrefix(requested, "assets/") || strings.HasPrefix(requested, "fonts/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		files.ServeHTTP(w, r)
	}
}

func serveIndex(w http.ResponseWriter, r *http.Request, ui fs.FS) {
	index, err := fs.ReadFile(ui, "index.html")
	if err != nil {
		http.Error(w, "UI not built: run the frontend build before compiling the binary", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, "index.html", time.Time{}, strings.NewReader(string(index)))
}
