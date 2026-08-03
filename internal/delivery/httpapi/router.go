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
	// RealIP is deliberately not used: it trusts X-Forwarded-For unconditionally,
	// and nothing here needs the client address.
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", cfg.Handler.health)

		r.Group(func(r chi.Router) {
			r.Use(cfg.Handler.identity)

			r.Get("/me", cfg.Handler.me)
			r.Get("/sources", cfg.Handler.listSources)

			r.Route("/plans", func(r chi.Router) {
				r.Get("/", cfg.Handler.listPlans)
				r.Post("/", cfg.Handler.createPlan)
				r.Get("/{planID}", cfg.Handler.getPlan)
				r.Post("/{planID}/publish", cfg.Handler.publishPlan)
				r.Post("/{planID}/decision", cfg.Handler.decidePlan)
				r.Post("/{planID}/archive", cfg.Handler.archivePlan)
				r.Post("/{planID}/unarchive", cfg.Handler.unarchivePlan)
				r.Delete("/{planID}", cfg.Handler.deletePlan)
				r.Get("/{planID}/comments", cfg.Handler.listComments)
				r.Post("/{planID}/comments", cfg.Handler.addComment)
				r.Post("/{planID}/blocks/{blockID}/answer", cfg.Handler.answerQuestion)
				r.Patch("/{planID}/blocks/{blockID}", cfg.Handler.updateBlock)
			})

			r.Post("/comments/{commentID}/resolve", cfg.Handler.resolveComment)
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

// spaHandler serves the embedded build and falls back to index.html so client
// side routes survive a reload.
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
		// Both are content-addressed: hashed bundle names, and Excalidraw font
		// files that carry their own digest.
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
