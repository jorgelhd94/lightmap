package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jorgelhd94/lighten/internal/domain/source"
)

type SourceRepo struct {
	db *DB
}

func NewSourceRepo(db *DB) *SourceRepo { return &SourceRepo{db: db} }

func (r *SourceRepo) Create(ctx context.Context, s *source.Source) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO sources (id, kind, name, location, default_branch, created_at, last_indexed_at, index_status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		s.ID, string(s.Kind), s.Name, s.Location, s.DefaultBranch,
		formatTime(s.CreatedAt), formatNullableTime(s.LastIndexedAt), s.IndexStatus)
	if err != nil {
		return fmt.Errorf("inserting source: %w", err)
	}
	return nil
}

func (r *SourceRepo) Get(ctx context.Context, id string) (*source.Source, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, kind, name, location, default_branch, created_at, last_indexed_at, index_status
		FROM sources WHERE id = ?`, id)

	s, err := scanSource(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, source.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("loading source: %w", err)
	}
	return s, nil
}

func (r *SourceRepo) GetByName(ctx context.Context, name string) (*source.Source, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, kind, name, location, default_branch, created_at, last_indexed_at, index_status
		FROM sources WHERE name = ?`, name)

	s, err := scanSource(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, source.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("loading source: %w", err)
	}
	return s, nil
}

func (r *SourceRepo) List(ctx context.Context) ([]source.Source, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, kind, name, location, default_branch, created_at, last_indexed_at, index_status
		FROM sources ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("listing sources: %w", err)
	}
	defer rows.Close()

	sources := []source.Source{}
	for rows.Next() {
		s, err := scanSource(rows)
		if err != nil {
			return nil, err
		}
		sources = append(sources, *s)
	}
	return sources, rows.Err()
}

func scanSource(row rowScanner) (*source.Source, error) {
	var (
		s             source.Source
		kind          string
		createdAt     string
		lastIndexedAt sql.NullString
	)
	if err := row.Scan(&s.ID, &kind, &s.Name, &s.Location, &s.DefaultBranch,
		&createdAt, &lastIndexedAt, &s.IndexStatus); err != nil {
		return nil, err
	}
	s.Kind = source.Kind(kind)

	var err error
	if s.CreatedAt, err = parseTime(createdAt); err != nil {
		return nil, err
	}
	if s.LastIndexedAt, err = parseNullableTime(lastIndexedAt); err != nil {
		return nil, err
	}
	return &s, nil
}

// DeleteIfEmpty refuses a source that still has plans.
//
// plans.source_id cascades, so an unguarded delete would silently take every
// plan hanging off the source with it — the opposite of the two-step gate that
// deleting a single plan goes through.
func (r *SourceRepo) DeleteIfEmpty(ctx context.Context, id string) (int, error) {
	var plans int
	if err := r.db.QueryRowContext(ctx,
		`SELECT count(*) FROM plans WHERE source_id = ?`, id).Scan(&plans); err != nil {
		return 0, fmt.Errorf("counting plans: %w", err)
	}
	if plans > 0 {
		return plans, nil
	}
	res, err := r.db.ExecContext(ctx, `DELETE FROM sources WHERE id = ?`, id)
	if err != nil {
		return 0, fmt.Errorf("deleting source: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return 0, source.ErrNotFound
	}
	return 0, nil
}
