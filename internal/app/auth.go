package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jorgelhd94/lighten/internal/domain/auth"
	"github.com/jorgelhd94/lighten/internal/domain/user"
)

type TokenRepository interface {
	Create(ctx context.Context, t *auth.Token) error
	FindByHash(ctx context.Context, hash string) (*auth.Token, error)
	TouchLastUsed(ctx context.Context, id string, at time.Time) error
	ListByUser(ctx context.Context, userID string) ([]auth.Token, error)
}

type SecretGenerator interface {
	NewSecret() (string, error)
}

type AuthService struct {
	tokens  TokenRepository
	users   UserRepository
	clock   Clock
	ids     IDGenerator
	secrets SecretGenerator
}

func NewAuthService(tokens TokenRepository, users UserRepository, clock Clock, ids IDGenerator, secrets SecretGenerator) *AuthService {
	return &AuthService{tokens: tokens, users: users, clock: clock, ids: ids, secrets: secrets}
}

type Identity struct {
	User  *user.User
	Scope auth.Scope
}

// IssueToken returns the plaintext exactly once; only its hash is persisted.
func (s *AuthService) IssueToken(ctx context.Context, userID string, scope auth.Scope, label string, ttl time.Duration) (string, *auth.Token, error) {
	if err := scope.Validate(); err != nil {
		return "", nil, fmt.Errorf("%w: %s", ErrValidation, err)
	}
	if _, err := s.users.Get(ctx, userID); err != nil {
		if errors.Is(err, user.ErrNotFound) {
			return "", nil, notFound("user", userID)
		}
		return "", nil, err
	}

	secret, err := s.secrets.NewSecret()
	if err != nil {
		return "", nil, fmt.Errorf("generating token: %w", err)
	}

	now := s.clock.Now()
	token := &auth.Token{
		ID:        s.ids.NewID(),
		UserID:    userID,
		Hash:      auth.HashSecret(secret),
		Scope:     scope,
		Label:     strings.TrimSpace(label),
		CreatedAt: now,
	}
	if ttl > 0 {
		expiry := now.Add(ttl)
		token.ExpiresAt = &expiry
	}
	if err := s.tokens.Create(ctx, token); err != nil {
		return "", nil, err
	}
	return secret, token, nil
}

func (s *AuthService) Authenticate(ctx context.Context, secret string) (*Identity, error) {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return nil, auth.ErrNotFound
	}

	token, err := s.tokens.FindByHash(ctx, auth.HashSecret(secret))
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	if token.IsExpired(now) {
		return nil, auth.ErrExpired
	}

	owner, err := s.users.Get(ctx, token.UserID)
	if err != nil {
		return nil, err
	}
	if err := s.tokens.TouchLastUsed(ctx, token.ID, now); err != nil {
		return nil, err
	}
	return &Identity{User: owner, Scope: token.Scope}, nil
}

func (s *AuthService) EnsureUser(ctx context.Context, login, name, avatarURL string) (*user.User, error) {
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

func (s *AuthService) ListTokens(ctx context.Context, userID string) ([]auth.Token, error) {
	return s.tokens.ListByUser(ctx, userID)
}
