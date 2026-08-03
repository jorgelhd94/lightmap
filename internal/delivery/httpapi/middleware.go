package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/jorgelhd94/lighten/internal/app"
	"github.com/jorgelhd94/lighten/internal/domain/auth"
	"github.com/jorgelhd94/lighten/internal/domain/user"
)

type contextKey string

const identityKey contextKey = "lighten.identity"

func withIdentity(ctx context.Context, id *app.Identity) context.Context {
	return context.WithValue(ctx, identityKey, id)
}

func identityFrom(ctx context.Context) (*app.Identity, bool) {
	id, ok := ctx.Value(identityKey).(*app.Identity)
	return id, ok
}

// identity accepts a bearer token and, when the server runs with a configured
// local user, falls back to it so the UI is usable before GitHub login exists.
func (h *Handler) identity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if secret := bearerToken(r); secret != "" {
			id, err := h.auth.Authenticate(r.Context(), secret)
			if err != nil {
				status := http.StatusUnauthorized
				if !errors.Is(err, auth.ErrNotFound) && !errors.Is(err, auth.ErrExpired) && !errors.Is(err, user.ErrNotFound) {
					status = http.StatusInternalServerError
				}
				writeJSON(w, status, errorResponse{Error: "invalid or expired token"})
				return
			}
			next.ServeHTTP(w, r.WithContext(withIdentity(r.Context(), id)))
			return
		}

		if h.localLogin == "" {
			writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "missing Authorization header"})
			return
		}

		local, err := h.auth.EnsureUser(r.Context(), h.localLogin, "", "")
		if err != nil {
			writeError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(withIdentity(r.Context(), &app.Identity{User: local, Scope: auth.ScopeUI})))
	})
}

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if header == "" {
		return ""
	}
	scheme, value, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "bearer") {
		return ""
	}
	return strings.TrimSpace(value)
}
