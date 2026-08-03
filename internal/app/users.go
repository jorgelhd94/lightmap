package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/jorgelhd94/lighten/internal/domain/user"
)

// UserService resolves who is acting. There is no authentication behind it:
// lighten runs on the machine of the person using it, and the identity exists
// so a plan records an author, not to keep anyone out. Real authentication
// arrives with the GitHub App, and it will not look like a bearer token.
type UserService struct {
	users UserRepository
	clock Clock
	ids   IDGenerator
}

func NewUserService(users UserRepository, clock Clock, ids IDGenerator) *UserService {
	return &UserService{users: users, clock: clock, ids: ids}
}

// EnsureUser returns the user for a login, creating it on first sight so a
// fresh install needs no setup step before an agent or the UI can write.
func (s *UserService) EnsureUser(ctx context.Context, login, name, avatarURL string) (*user.User, error) {
	existing, err := s.users.GetByLogin(ctx, login)
	switch {
	case err == nil:
		return existing, nil
	case !errors.Is(err, user.ErrNotFound):
		return nil, err
	}

	created, err := user.New(s.ids.NewID(), login, name, avatarURL, s.clock.Now())
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrValidation, err)
	}
	if err := s.users.Create(ctx, created); err != nil {
		return nil, err
	}
	return created, nil
}
