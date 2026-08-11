// Package router is a fixture, not code that runs. It exercises every chi registration shape
// the scanner has to survive: prefixed and unprefixed, chained, grouped, flag-gated and mounted.
package router

import "github.com/go-chi/chi/v5"

type Deps struct {
	AuthMdw             Auth
	AdminAuthMdw        Auth
	AuthorizerMdw       Authorizer
	IdempotencyMdw      Idempotency
	AccountParamMdw     Params
	SignatureMiddleware Signature
	Handler             Handlers
}

type (
	Auth        struct{}
	Authorizer  struct{}
	Idempotency struct{}
	Params      struct{}
	Signature   struct{}
	Handlers    struct{}
)

func (Auth) Authenticate(next chi.Handler) chi.Handler                    { return next }
func (Authorizer) RequirePermission(string) func(chi.Handler) chi.Handler { return nil }
func (Idempotency) IdempotencyKey(next chi.Handler) chi.Handler           { return next }
func (Params) AccountCtx(next chi.Handler) chi.Handler                    { return next }
func (Signature) VerifySignature() func(chi.Handler) chi.Handler          { return nil }
func (Handlers) Anything(w, r any)                                        {}

type Config interface{ MockEnabled() bool }

// RegisterPublicRoutes prefixes itself, so its routes are absolute wherever it is called from.
func RegisterPublicRoutes(app chi.Router, deps Deps, conf Config) {
	app.Route("/api/v1", func(r chi.Router) {
		r.Get("/status", deps.Handler.Anything)
		r.Post("/auth/login", deps.Handler.Anything)

		// One middleware attached to a single call, which is the dominant shape.
		r.With(deps.SignatureMiddleware.VerifySignature()).Post("/callback/provider", deps.Handler.Anything)

		// Two of them, chained.
		r.With(deps.AuthMdw.Authenticate).With(deps.IdempotencyMdw.IdempotencyKey).
			Post("/payouts", deps.Handler.Anything)

		// Behind a flag: it may not exist in a given deployment.
		if conf.MockEnabled() {
			r.Route("/kyc-mock", func(r chi.Router) {
				r.Get("/errors", deps.Handler.Anything)
			})
		}

		// A scope that authenticates everything after it.
		r.Group(func(r chi.Router) {
			r.Use(deps.AuthMdw.Authenticate)
			r.Get("/me", deps.Handler.Anything)

			r.Route("/accounts/{accountId}", func(r chi.Router) {
				r.Use(deps.AccountParamMdw.AccountCtx)
				// "/" is the scope's own root and contributes no segment.
				r.Get("/", deps.Handler.Anything)
				r.With(deps.AuthorizerMdw.RequirePermission("accounts.write")).
					Put("/", deps.Handler.Anything)
				r.Delete("/holds/{holdId}", deps.Handler.Anything)
			})
		})
	})
}

// RegisterAdminRoutes carries no prefix of its own: the one it answers on lives in the Mount, in
// another function, in another file.
func RegisterAdminRoutes(app chi.Router, deps Deps) {
	app.Use(deps.AdminAuthMdw.Authenticate)
	app.Post("/imports/csv-payins-upload", deps.Handler.Anything)

	app.Route("/merchants", func(r chi.Router) {
		r.Get("/", deps.Handler.Anything)
		r.Patch("/{id}", deps.Handler.Anything)
	})
}
