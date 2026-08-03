package httpapi

import (
	"context"
	"net/http"

	"github.com/jorgelhd94/lighten/internal/domain/user"
)

type contextKey string

const identityKey contextKey = "lighten.identity"

func withIdentity(ctx context.Context, u *user.User) context.Context {
	return context.WithValue(ctx, identityKey, u)
}

func identityFrom(ctx context.Context) (*user.User, bool) {
	u, ok := ctx.Value(identityKey).(*user.User)
	return u, ok
}

// identity stamps every request with the local user. lighten runs on the machine
// of the person using it, so there is nobody to authenticate; the identity is
// here to record who decided what. GitHub login is what replaces this.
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
