package app

import (
	"context"
	"errors"

	"github.com/jorgelhd94/lightmap/internal/domain/user"
)

// UserService resolves who is acting.
type UserService struct {
	users UserRepository
	clock Clock
	ids   IDGenerator
}

func NewUserService(users UserRepository, clock Clock, ids IDGenerator) *UserService {
	return &UserService{users: users, clock: clock, ids: ids}
}

// EnsureGuest resolves the one identity the product has, creating its row the first time.
func (s *UserService) EnsureGuest(ctx context.Context) (*user.User, error) {
	existing, err := s.users.Get(ctx, user.GuestID)
	switch {
	case err == nil:
		return existing, nil
	case !errors.Is(err, user.ErrNotFound):
		return nil, err
	}

	guest := user.Guest(s.clock.Now())
	if err := s.users.Create(ctx, guest); err != nil {
		return nil, err
	}
	return guest, nil
}
