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

// Open applies the pragmas the design doc fixes (WAL, foreign keys) through the
// DSN so they survive every pooled connection, not just the first one.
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
	// schema.sql only creates tables that do not exist yet, so a database from
	// an earlier version needs its new columns added here. Keep these additive
	// and idempotent; anything that rewrites data belongs in a real migration.
	columns := []struct{ table, column, definition string }{
		{"plans", "language", "TEXT NOT NULL DEFAULT 'en'"},
		{"plans", "archived_at", "TEXT"},
	}
	for _, c := range columns {
		if err := db.addColumn(ctx, c.table, c.column, c.definition); err != nil {
			return err
		}
	}

	// Bearer tokens are gone: lighten runs on the machine of the person using
	// it, so there was nobody to authenticate. Dropping the table means the
	// hashes do not linger in a database nothing reads them from any more.
	if _, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS tokens`); err != nil {
		return fmt.Errorf("dropping tokens: %w", err)
	}
	return nil
}

// addColumn is a no-op when the column is already there. SQLite has no
// ADD COLUMN IF NOT EXISTS, hence the lookup first.
func (db *DB) addColumn(ctx context.Context, table, column, definition string) error {
	var present int
	query := `SELECT count(*) FROM pragma_table_info(?) WHERE name = ?`
	if err := db.QueryRowContext(ctx, query, table, column).Scan(&present); err != nil {
		return fmt.Errorf("inspecting %s: %w", table, err)
	}
	if present > 0 {
		return nil
	}
	// Identifiers cannot be bound as parameters, and all three arguments are
	// compile-time constants from this file, never user input.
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
