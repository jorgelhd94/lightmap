package sqlite

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"net/url"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

const timeLayout = time.RFC3339Nano

type DB struct {
	*sql.DB
}

// Open applies the pragmas the design doc fixes (WAL, foreign keys) through the DSN.
func Open(path string) (*DB, error) {
	dsn := path
	if path != ":memory:" {
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, fmt.Errorf("resolving database path: %w", err)
		}
		dsn = "file:" + filepath.ToSlash(abs)
	}
	params := url.Values{}
	params.Add("_pragma", "journal_mode(WAL)")
	params.Add("_pragma", "foreign_keys(1)")
	params.Add("_pragma", "busy_timeout(5000)")
	params.Add("_pragma", "synchronous(NORMAL)")

	handle, err := sql.Open("sqlite", dsn+"?"+params.Encode())
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}
	handle.SetMaxOpenConns(1)

	if err := handle.PingContext(context.Background()); err != nil {
		handle.Close()
		return nil, fmt.Errorf("connecting to database: %w", err)
	}
	db := &DB{DB: handle}
	if err := db.migrate(context.Background()); err != nil {
		handle.Close()
		return nil, err
	}
	return db, nil
}

func (db *DB) migrate(ctx context.Context) error {
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("applying schema: %w", err)
	}
	columns := []struct{ table, column, definition string }{
		{"plans", "language", "TEXT NOT NULL DEFAULT 'en'"},
		{"plans", "archived_at", "TEXT"},
		{"comments", "edited_at", "TEXT"},
		{"plans", "revision", "INTEGER NOT NULL DEFAULT 0"},
		{"flows", "process_id", "TEXT NOT NULL DEFAULT ''"},
		{"flows", "key", "TEXT NOT NULL DEFAULT ''"},
	}
	for _, c := range columns {
		if err := db.addColumn(ctx, c.table, c.column, c.definition); err != nil {
			return err
		}
	}

	if _, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS tokens`); err != nil {
		return fmt.Errorf("dropping tokens: %w", err)
	}
	return nil
}

func (db *DB) addColumn(ctx context.Context, table, column, definition string) error {
	var present int
	query := `SELECT count(*) FROM pragma_table_info(?) WHERE name = ?`
	if err := db.QueryRowContext(ctx, query, table, column).Scan(&present); err != nil {
		return fmt.Errorf("inspecting %s: %w", table, err)
	}
	if present > 0 {
		return nil
	}
	stmt := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, definition)
	if _, err := db.ExecContext(ctx, stmt); err != nil {
		return fmt.Errorf("adding %s.%s: %w", table, column, err)
	}
	return nil
}

func (db *DB) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func formatTime(t time.Time) string { return t.UTC().Format(timeLayout) }

func formatNullableTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return formatTime(*t)
}

func parseTime(raw string) (time.Time, error) {
	return time.Parse(timeLayout, raw)
}

func parseNullableTime(raw sql.NullString) (*time.Time, error) {
	if !raw.Valid || raw.String == "" {
		return nil, nil
	}
	t, err := parseTime(raw.String)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
