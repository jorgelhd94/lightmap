package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jorgelhd94/lightmap/internal/domain/user"
)

type UserRepo struct {
	db *DB
}

func NewUserRepo(db *DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Create(ctx context.Context, u *user.User) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO users (id, github_login, name, avatar_url, created_at) VALUES (?, ?, ?, ?, ?)`,
		u.ID, u.GitHubLogin, u.Name, u.AvatarURL, formatTime(u.CreatedAt))
	if err != nil {
		return fmt.Errorf("inserting user: %w", err)
	}
	return nil
}

func (r *UserRepo) Get(ctx context.Context, id string) (*user.User, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, github_login, name, avatar_url, created_at FROM users WHERE id = ?`, id)
	return scanUserRow(row)
}

func (r *UserRepo) GetByLogin(ctx context.Context, login string) (*user.User, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, github_login, name, avatar_url, created_at FROM users WHERE github_login = ?`, login)
	return scanUserRow(row)
}

func (r *UserRepo) List(ctx context.Context) ([]user.User, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, github_login, name, avatar_url, created_at FROM users ORDER BY github_login`)
	if err != nil {
		return nil, fmt.Errorf("listing users: %w", err)
	}
	defer rows.Close()

	users := []user.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	return users, rows.Err()
}

func scanUserRow(row rowScanner) (*user.User, error) {
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, user.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("loading user: %w", err)
	}
	return u, nil
}

func scanUser(row rowScanner) (*user.User, error) {
	var (
		u         user.User
		createdAt string
	)
	if err := row.Scan(&u.ID, &u.GitHubLogin, &u.Name, &u.AvatarURL, &createdAt); err != nil {
		return nil, err
	}
	var err error
	if u.CreatedAt, err = parseTime(createdAt); err != nil {
		return nil, err
	}
	return &u, nil
}
