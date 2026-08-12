package sqlite

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

const timeLayout = time.RFC3339Nano

// schemaVersion is stamped onto PRAGMA user_version; raise it with the migration that earns it.
const schemaVersion = 1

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
	if err := db.migrate(context.Background(), path); err != nil {
		handle.Close()
		return nil, err
	}
	return db, nil
}

func (db *DB) migrate(ctx context.Context, path string) error {
	var found int
	if err := db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&found); err != nil {
		return fmt.Errorf("reading the schema version: %w", err)
	}
	if found > schemaVersion {
		return fmt.Errorf(
			"the database at %s is on schema %d and this lightmap understands %d: it was written by a newer version, so upgrade the image or restore a backup",
			path, found, schemaVersion)
	}
	if found < schemaVersion {
		if err := db.backup(ctx, path, found); err != nil {
			return err
		}
	}

	// SQLite's DDL is transactional, so a failed ALTER leaves the database as it was.
	return db.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, schema); err != nil {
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
			if err := addColumn(ctx, tx, c.table, c.column, c.definition); err != nil {
				return err
			}
		}

		if _, err := tx.ExecContext(ctx, `DROP TABLE IF EXISTS tokens`); err != nil {
			return fmt.Errorf("dropping tokens: %w", err)
		}
		// A pragma takes no bound parameter.
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", schemaVersion)); err != nil {
			return fmt.Errorf("stamping the schema version: %w", err)
		}
		return nil
	})
}

// backup copies the database before an upgrade; WAL keeps committed pages outside the file.
func (db *DB) backup(ctx context.Context, path string, from int) error {
	if path == ":memory:" {
		return nil
	}
	var tables int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM sqlite_master WHERE type = 'table'`).Scan(&tables); err != nil {
		return fmt.Errorf("inspecting the database: %w", err)
	}
	if tables == 0 {
		return nil
	}

	dest := fmt.Sprintf("%s.v%d.bak", path, from)
	// An earlier attempt saved this state, and the migration it failed changed nothing.
	if _, err := os.Stat(dest); err == nil {
		return nil
	}
	if _, err := db.ExecContext(ctx, `VACUUM INTO ?`, dest); err != nil {
		return fmt.Errorf("backing the database up to %s before migrating: %w", dest, err)
	}
	slog.Info("database backed up before migrating", "from", from, "to", schemaVersion, "file", dest)
	return nil
}

func addColumn(ctx context.Context, tx *sql.Tx, table, column, definition string) error {
	var present int
	query := `SELECT count(*) FROM pragma_table_info(?) WHERE name = ?`
	if err := tx.QueryRowContext(ctx, query, table, column).Scan(&present); err != nil {
		return fmt.Errorf("inspecting %s: %w", table, err)
	}
	if present > 0 {
		return nil
	}
	stmt := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, definition)
	if _, err := tx.ExecContext(ctx, stmt); err != nil {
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
