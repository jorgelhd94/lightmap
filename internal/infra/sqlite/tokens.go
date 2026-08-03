package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jorgelhd94/lighten/internal/domain/auth"
)

type TokenRepo struct {
	db *DB
}

func NewTokenRepo(db *DB) *TokenRepo { return &TokenRepo{db: db} }

func (r *TokenRepo) Create(ctx context.Context, t *auth.Token) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO tokens (id, user_id, token_hash, scope, label, created_at, expires_at, last_used_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.UserID, t.Hash, string(t.Scope), t.Label,
		formatTime(t.CreatedAt), formatNullableTime(t.ExpiresAt), formatNullableTime(t.LastUsedAt))
	if err != nil {
		return fmt.Errorf("inserting token: %w", err)
	}
	return nil
}

func (r *TokenRepo) FindByHash(ctx context.Context, hash string) (*auth.Token, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, token_hash, scope, label, created_at, expires_at, last_used_at
		FROM tokens WHERE token_hash = ?`, hash)

	t, err := scanToken(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("loading token: %w", err)
	}
	return t, nil
}

func (r *TokenRepo) TouchLastUsed(ctx context.Context, id string, at time.Time) error {
	_, err := r.db.ExecContext(ctx, `UPDATE tokens SET last_used_at = ? WHERE id = ?`, formatTime(at), id)
	return err
}

func (r *TokenRepo) ListByUser(ctx context.Context, userID string) ([]auth.Token, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, token_hash, scope, label, created_at, expires_at, last_used_at
		FROM tokens WHERE user_id = ? ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("listing tokens: %w", err)
	}
	defer rows.Close()

	tokens := []auth.Token{}
	for rows.Next() {
		t, err := scanToken(rows)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, *t)
	}
	return tokens, rows.Err()
}

func scanToken(row rowScanner) (*auth.Token, error) {
	var (
		t          auth.Token
		scope      string
		createdAt  string
		expiresAt  sql.NullString
		lastUsedAt sql.NullString
	)
	if err := row.Scan(&t.ID, &t.UserID, &t.Hash, &scope, &t.Label, &createdAt, &expiresAt, &lastUsedAt); err != nil {
		return nil, err
	}
	t.Scope = auth.Scope(scope)

	var err error
	if t.CreatedAt, err = parseTime(createdAt); err != nil {
		return nil, err
	}
	if t.ExpiresAt, err = parseNullableTime(expiresAt); err != nil {
		return nil, err
	}
	if t.LastUsedAt, err = parseNullableTime(lastUsedAt); err != nil {
		return nil, err
	}
	return &t, nil
}
