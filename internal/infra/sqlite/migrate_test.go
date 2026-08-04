package sqlite

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/source"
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

	src, err := source.New(source.NewParams{ID: "src-1", Kind: source.KindPlaceholder, Name: "payments", Now: now})
	if err != nil {
		t.Fatalf("building source: %v", err)
	}
	if err := NewSourceRepo(db).Create(ctx, src); err != nil {
		t.Fatalf("creating source: %v", err)
	}
	author, err := user.New("u-1", "jorge", "Jorge", "", now)
	if err != nil {
		t.Fatalf("building user: %v", err)
	}
	if err := NewUserRepo(db).Create(ctx, author); err != nil {
		t.Fatalf("creating user: %v", err)
	}

	draft := plan.Draft{
		SourceID: src.ID,
		Title:    "Reintentar los webhooks",
		Language: language,
		Blocks:   []plan.BlockDraft{{Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"Tabla de intentos"}`)}},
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
