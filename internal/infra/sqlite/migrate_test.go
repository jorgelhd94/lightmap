package sqlite

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/project"
	"github.com/jorgelhd94/lightmap/internal/domain/user"
)

// schema.sql only creates tables that do not exist, so the only thing standing
// between an existing database and a new column is migrate(). This walks that path.
// path for real: build a database, take the column away, reopen it.
func TestMigrateAddsLanguageToAnExistingDatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "lightmap.db")

	old, err := Open(path)
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	if _, err := old.ExecContext(ctx, `ALTER TABLE plans DROP COLUMN language`); err != nil {
		t.Fatalf("removing the column to simulate an older database: %v", err)
	}
	if err := old.Close(); err != nil {
		t.Fatalf("closing database: %v", err)
	}

	db, err := Open(path)
	if err != nil {
		t.Fatalf("reopening database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	var present int
	err = db.QueryRowContext(ctx,
		`SELECT count(*) FROM pragma_table_info('plans') WHERE name = 'language'`).Scan(&present)
	if err != nil {
		t.Fatalf("inspecting plans: %v", err)
	}
	if present != 1 {
		t.Fatalf("language column present = %d, want 1", present)
	}

	// Rows written before the upgrade must read back as English rather than as
	// an empty tag, which would land in an HTML lang attribute.
	p := writeMigratedPlan(t, db, "")
	if p.Language != plan.DefaultLanguage {
		t.Errorf("language of a pre-upgrade plan = %q, want %q", p.Language, plan.DefaultLanguage)
	}
}

func TestPlanLanguageRoundTrips(t *testing.T) {
	db := openTestDB(t)
	if got := writeMigratedPlan(t, db, "es-419").Language; got != "es-419" {
		t.Errorf("language = %q, want %q", got, "es-419")
	}
}

func writeMigratedPlan(t *testing.T, db *DB, language string) *plan.Plan {
	t.Helper()
	ctx := context.Background()
	now := time.Date(2026, 8, 2, 12, 0, 0, 0, time.UTC)

	src, err := project.New(project.NewParams{ID: "src-1", Name: "payments", Now: now})
	if err != nil {
		t.Fatalf("building source: %v", err)
	}
	if err := NewProjectRepo(db).Create(ctx, src); err != nil {
		t.Fatalf("creating source: %v", err)
	}
	author, err := user.New("u-1", "Jorge", now)
	if err != nil {
		t.Fatalf("building user: %v", err)
	}
	if err := NewUserRepo(db).Create(ctx, author); err != nil {
		t.Fatalf("creating user: %v", err)
	}

	draft := plan.Draft{
		ProjectID: src.ID,
		Title:     "Reintentar los webhooks",
		Language:  language,
		Blocks:    []plan.BlockDraft{{Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"Tabla de intentos"}`)}},
	}
	built, err := plan.NewPlan(draft, plan.NewPlanParams{
		ID: "p-1", CreatedBy: author.ID, Now: now, MintBlockID: func() string { return "b-1" },
	})
	if err != nil {
		t.Fatalf("building plan: %v", err)
	}

	repo := NewPlanRepo(db)
	if err := repo.Create(ctx, built); err != nil {
		t.Fatalf("creating plan: %v", err)
	}
	loaded, err := repo.Get(ctx, built.ID)
	if err != nil {
		t.Fatalf("loading plan: %v", err)
	}
	return loaded
}

// A rollback that opens the database writes rows the newer schema can no longer read back.
func TestARefusalToOpenADatabaseFromTheFuture(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "lightmap.db")

	db, err := Open(path)
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", schemaVersion+1)); err != nil {
		t.Fatalf("stamping a future version: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("closing database: %v", err)
	}

	reopened, err := Open(path)
	if err == nil {
		reopened.Close()
		t.Fatal("opened a database written by a newer version, want a refusal")
	}
	if !strings.Contains(err.Error(), "newer version") {
		t.Errorf("error = %q, want it to say the database came from a newer version", err)
	}
}

func TestOpeningStampsTheSchemaVersion(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "lightmap.db"))
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	var got int
	if err := db.QueryRowContext(context.Background(), `PRAGMA user_version`).Scan(&got); err != nil {
		t.Fatalf("reading the version: %v", err)
	}
	if got != schemaVersion {
		t.Errorf("user_version = %d, want %d", got, schemaVersion)
	}
}

// WAL keeps committed pages outside the file, so the copy is VACUUM INTO rather than cp.
func TestAnUpgradeLeavesABackupBehind(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "lightmap.db")

	db, err := Open(path)
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	seedPlan(t, db)
	// An unversioned database: what every install before this change looks like.
	if _, err := db.ExecContext(ctx, `PRAGMA user_version = 0`); err != nil {
		t.Fatalf("resetting the version: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("closing database: %v", err)
	}

	upgraded, err := Open(path)
	if err != nil {
		t.Fatalf("reopening database: %v", err)
	}
	t.Cleanup(func() { upgraded.Close() })

	backup := path + ".v0.bak"
	if _, err := os.Stat(backup); err != nil {
		t.Fatalf("no backup at %s: %v", backup, err)
	}

	saved, err := Open(backup)
	if err != nil {
		t.Fatalf("opening the backup: %v", err)
	}
	t.Cleanup(func() { saved.Close() })
	var plans int
	if err := saved.QueryRowContext(ctx, `SELECT count(*) FROM plans`).Scan(&plans); err != nil {
		t.Fatalf("counting plans in the backup: %v", err)
	}
	if plans != 1 {
		t.Errorf("the backup holds %d plans, want the 1 that was there before the upgrade", plans)
	}
}

// Every container restart opens a database already at the current version.
func TestNoBackupWhenThereIsNothingToMigrate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lightmap.db")

	first, err := Open(path)
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	first.Close()

	second, err := Open(path)
	if err != nil {
		t.Fatalf("reopening database: %v", err)
	}
	t.Cleanup(func() { second.Close() })

	matches, err := filepath.Glob(filepath.Join(dir, "*.bak"))
	if err != nil {
		t.Fatalf("globbing: %v", err)
	}
	if len(matches) != 0 {
		t.Errorf("backups = %v, want none: nothing was migrated", matches)
	}
}
