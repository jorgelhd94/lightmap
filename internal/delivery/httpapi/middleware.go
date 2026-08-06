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

// There is no authentication anywhere in the product, by the owner's decision: every request is
// the one guest, and this exists to give the handlers below a user to attribute the action to.
func (h *Handler) identity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		guest, err := h.users.EnsureGuest(r.Context())
		if err != nil {
			writeError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(withIdentity(r.Context(), guest)))
	})
}
