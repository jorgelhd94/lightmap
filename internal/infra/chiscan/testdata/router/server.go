package router

import "github.com/go-chi/chi/v5"

// The composition root: two routers, one mounted under the other, and the prefix the admin routes
// answer on exists only here.
func NewServer(deps Deps, conf Config) chi.Router {
	app := chi.NewRouter()

	RegisterPublicRoutes(app, deps, conf)

	adminRouter := chi.NewRouter()
	RegisterAdminRoutes(adminRouter, deps)
	app.Mount("/api/v1/admin", adminRouter)

	// Registered straight onto the root, outside any registration function.
	app.Get("/healthz", deps.Handler.Anything)

	return app
}
