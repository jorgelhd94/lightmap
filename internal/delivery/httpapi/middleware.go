package httpapi

import (
	"context"
	"net/http"

	"github.com/jorgelhd94/lightmap/internal/domain/user"
)

type contextKey string

const identityKey contextKey = "lightmap.identity"

func withIdentity(ctx context.Context, u *user.User) context.Context {
	return context.WithValue(ctx, identityKey, u)
}

func identityFrom(ctx context.Context) (*user.User, bool) {
	u, ok := ctx.Value(identityKey).(*user.User)
	return u, ok
}

func (h *Handler) identity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		local, err := h.users.EnsureUser(r.Context(), h.localLogin, "", "")
		if err != nil {
			writeError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(withIdentity(r.Context(), local)))
	})
}
