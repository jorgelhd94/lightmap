package sqlite

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/source"
	"github.com/jorgelhd94/lightmap/internal/domain/user"
)

func openTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "lightmap.db"))
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func seedPlan(t *testing.T, db *DB) (*plan.Plan, *PlanRepo) {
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

	seq := 0
	mint := func() string {
		seq++
		return "b-" + string(rune('0'+seq))
	}
	p, err := plan.NewPlan(plan.Draft{
		SourceID: "src-1",
		Title:    "Add idempotency to POST /payments",
		Steps: []plan.StepDraft{
			{ID: "s2", ParentIDs: []string{"s1"}, Title: "Idempotency middleware", Risk: plan.RiskHigh, Refs: []string{"internal/http/middleware.go"}},
			{ID: "s1", Title: "idempotency_keys table", Risk: plan.RiskLow},
		},
		Blocks: []plan.BlockDraft{
			{StepID: "s2", Type: plan.BlockOpenQuestion, Payload: json.RawMessage(`{"q":"TTL?"}`)},
			{Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"Behind a flag"}`)},
		},
	}, plan.NewPlanParams{ID: "p-1", CreatedBy: "u-1", Now: now, MintBlockID: mint})
	if err != nil {
		t.Fatalf("building plan: %v", err)
	}

	repo := NewPlanRepo(db)
	if err := repo.Create(ctx, p); err != nil {
		t.Fatalf("creating plan: %v", err)
	}
	return p, repo
}

func TestPlanRoundTripPreservesGraphAndBlocks(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	_, repo := seedPlan(t, db)

	loaded, err := repo.Get(ctx, "p-1")
	if err != nil {
		t.Fatalf("loading plan: %v", err)
	}

	if loaded.Status != plan.StatusDraft {
		t.Errorf("status = %s, want draft", loaded.Status)
	}
	if len(loaded.Steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(loaded.Steps))
	}
	if loaded.Steps[0].ID != "s1" || loaded.Steps[1].ID != "s2" {
		t.Errorf("steps not in topological order: %s, %s", loaded.Steps[0].ID, loaded.Steps[1].ID)
	}
	if got := loaded.Steps[1].ParentIDs; len(got) != 1 || got[0] != "s1" {
		t.Errorf("parents not preserved: %v", got)
	}
	if got := loaded.Steps[1].Refs; len(got) != 1 || got[0] != "internal/http/middleware.go" {
		t.Errorf("refs not preserved: %v", got)
	}
	if len(loaded.Blocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(loaded.Blocks))
	}

	var payload map[string]any
	if err := json.Unmarshal(loaded.Blocks[0].Payload, &payload); err != nil {
		t.Fatalf("block payload is not JSON: %v", err)
	}
	if payload["q"] != "TTL?" {
		t.Errorf("payload not preserved: %#v", payload)
	}
}

func TestSaveReplacesStepsAndKeepsPlanIdentity(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	p, repo := seedPlan(t, db)

	title := "Idempotency middleware with configurable TTL"
	mint := func() string { return "b-new" }
	if _, err := p.UpdateStep("s2", plan.StepPatch{Title: &title}, mint, time.Now().UTC()); err != nil {
		t.Fatalf("updating step: %v", err)
	}
	if err := repo.Save(ctx, p); err != nil {
		t.Fatalf("saving plan: %v", err)
	}

	loaded, err := repo.Get(ctx, "p-1")
	if err != nil {
		t.Fatalf("loading plan: %v", err)
	}
	step, ok := loaded.Step("s2")
	if !ok {
		t.Fatal("step s2 disappeared")
	}
	if step.Title != title {
		t.Errorf("title = %q, want %q", step.Title, title)
	}
	if len(loaded.Steps) != 2 {
		t.Errorf("expected the plan to still have 2 steps, got %d", len(loaded.Steps))
	}
}

func TestReplacingBlocksDetachesOrphanedComments(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	p, repo := seedPlan(t, db)

	comments := NewCommentRepo(db)
	anchored, err := plan.NewComment(plan.NewCommentParams{
		ID: "c-1", PlanID: "p-1", StepID: "s2", BlockID: p.Blocks[0].ID,
		AuthorID: "u-1", Body: "Make it configurable", Now: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("building comment: %v", err)
	}
	if err := comments.Add(ctx, anchored); err != nil {
		t.Fatalf("adding comment: %v", err)
	}

	replacement := []plan.BlockDraft{{StepID: "s2", Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"TTL is configurable"}`)}}
	if _, err := p.UpdateStep("s2", plan.StepPatch{Blocks: &replacement}, func() string { return "b-9" }, time.Now().UTC()); err != nil {
		t.Fatalf("replacing blocks: %v", err)
	}
	if err := repo.Save(ctx, p); err != nil {
		t.Fatalf("saving plan: %v", err)
	}

	reloaded, err := comments.Get(ctx, "c-1")
	if err != nil {
		t.Fatalf("loading comment: %v", err)
	}
	if reloaded.BlockID != "" {
		t.Errorf("expected the block anchor to be dropped, got %q", reloaded.BlockID)
	}
	if reloaded.StepID != "s2" {
		t.Errorf("expected the step anchor to survive, got %q", reloaded.StepID)
	}
}

func TestListSummarizesRiskQuestionsAndFeedback(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	seedPlan(t, db)
	repo := NewPlanRepo(db)

	comments := NewCommentRepo(db)
	c, err := plan.NewComment(plan.NewCommentParams{
		ID: "c-1", PlanID: "p-1", AuthorID: "u-1", Body: "Needs a rollback plan", Now: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("building comment: %v", err)
	}
	if err := comments.Add(ctx, c); err != nil {
		t.Fatalf("adding comment: %v", err)
	}

	summaries, err := repo.List(ctx, app.PlanFilter{Limit: 10})
	if err != nil {
		t.Fatalf("listing plans: %v", err)
	}
	if len(summaries) != 1 {
		t.Fatalf("expected 1 plan, got %d", len(summaries))
	}

	got := summaries[0]
	if got.SourceName != "payments" {
		t.Errorf("source name = %q", got.SourceName)
	}
	if got.CreatedByName != "Jorge" {
		t.Errorf("author name = %q", got.CreatedByName)
	}
	if got.StepCount != 2 {
		t.Errorf("step count = %d, want 2", got.StepCount)
	}
	if got.OpenQuestions != 1 {
		t.Errorf("open questions = %d, want 1", got.OpenQuestions)
	}
	if got.UnresolvedComments != 1 {
		t.Errorf("unresolved comments = %d, want 1", got.UnresolvedComments)
	}
	if got.HighestRisk != plan.RiskHigh {
		t.Errorf("highest risk = %q, want high", got.HighestRisk)
	}
}

func TestStatusFilterNarrowsTheList(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	seedPlan(t, db)
	repo := NewPlanRepo(db)

	approved, err := repo.List(ctx, app.PlanFilter{Statuses: []plan.Status{plan.StatusApproved}, Limit: 10})
	if err != nil {
		t.Fatalf("listing plans: %v", err)
	}
	if len(approved) != 0 {
		t.Fatalf("expected no approved plans, got %d", len(approved))
	}

	drafts, err := repo.List(ctx, app.PlanFilter{Statuses: []plan.Status{plan.StatusDraft}, Limit: 10})
	if err != nil {
		t.Fatalf("listing plans: %v", err)
	}
	if len(drafts) != 1 {
		t.Fatalf("expected 1 draft, got %d", len(drafts))
	}
}

func TestGetMissingPlanReportsNotFound(t *testing.T) {
	db := openTestDB(t)
	if _, err := NewPlanRepo(db).Get(context.Background(), "nope"); !errors.Is(err, plan.ErrNotFound) {
		t.Fatalf("expected plan.ErrNotFound, got %v", err)
	}
}

func TestForeignKeysAreEnforced(t *testing.T) {
	db := openTestDB(t)
	orphan := &plan.Plan{
		ID: "p-orphan", SourceID: "does-not-exist", Title: "Orphan", Status: plan.StatusDraft,
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := NewPlanRepo(db).Create(context.Background(), orphan); err == nil {
		t.Fatal("expected the foreign key on source_id to reject the insert")
	}
}
