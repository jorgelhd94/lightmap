package sqlite

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/flow"
	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/process"
	"github.com/jorgelhd94/lightmap/internal/domain/project"
	"github.com/jorgelhd94/lightmap/internal/domain/trace"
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

	seq := 0
	mint := func() string {
		seq++
		return "b-" + string(rune('0'+seq))
	}
	p, err := plan.NewPlan(plan.Draft{
		ProjectID: "src-1",
		Title:     "Add idempotency to POST /payments",
		Blocks: []plan.BlockDraft{
			{Type: plan.BlockHeading, Payload: json.RawMessage(`{"level":2,"text":"Idempotency middleware"}`)},
			{Type: plan.BlockOpenQuestion, Payload: json.RawMessage(`{"questions":[{"q":"TTL?"}]}`)},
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
	if len(loaded.Blocks) != 3 {
		t.Fatalf("expected 3 blocks, got %d", len(loaded.Blocks))
	}
	// Document order is the only structure, so position is what has to survive the round trip.
	if loaded.Blocks[0].Type != plan.BlockHeading {
		t.Errorf("first block = %s, want the heading that opens the document", loaded.Blocks[0].Type)
	}

	var payload struct {
		Questions []struct {
			Question string `json:"q"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(loaded.Blocks[1].Payload, &payload); err != nil {
		t.Fatalf("block payload is not JSON: %v", err)
	}
	if len(payload.Questions) != 1 || payload.Questions[0].Question != "TTL?" {
		t.Errorf("payload not preserved: %#v", payload)
	}
}

func TestSaveReplacesBlocksAndKeepsPlanIdentity(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	p, repo := seedPlan(t, db)

	doc := &plan.Document{Title: p.Title, Summary: p.Summary, Language: p.Language}
	doc.Add(plan.BlockDraft{Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"rewritten"}`)})
	if err := p.ApplyDocument(doc, func() string { return "b-new" }, time.Now().UTC()); err != nil {
		t.Fatalf("applying document: %v", err)
	}
	if err := repo.Save(ctx, p); err != nil {
		t.Fatalf("saving plan: %v", err)
	}

	loaded, err := repo.Get(ctx, "p-1")
	if err != nil {
		t.Fatalf("loading plan: %v", err)
	}
	if loaded.ID != "p-1" || len(loaded.Blocks) != 1 {
		t.Fatalf("plan identity or blocks lost: %s with %d blocks", loaded.ID, len(loaded.Blocks))
	}
}

func TestReplacingBlocksDetachesOrphanedComments(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	p, repo := seedPlan(t, db)

	comments := NewCommentRepo(db)
	anchored, err := plan.NewComment(plan.NewCommentParams{
		ID: "c-1", PlanID: "p-1", BlockID: p.Blocks[0].ID,
		AuthorID: "u-1", Body: "Make it configurable", Now: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("building comment: %v", err)
	}
	if err := comments.Add(ctx, anchored); err != nil {
		t.Fatalf("adding comment: %v", err)
	}

	doc := &plan.Document{Title: p.Title, Summary: p.Summary, Language: p.Language}
	doc.Add(plan.BlockDraft{Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"TTL is configurable"}`)})
	if err := p.ApplyDocument(doc, func() string { return "b-9" }, time.Now().UTC()); err != nil {
		t.Fatalf("replacing blocks: %v", err)
	}
	if err := repo.Save(ctx, p); err != nil {
		t.Fatalf("saving plan: %v", err)
	}

	// The comment outlives the block it was anchored to: losing it would lose the feedback.
	reloaded, err := comments.Get(ctx, "c-1")
	if err != nil {
		t.Fatalf("loading comment: %v", err)
	}
	if reloaded.BlockID != "" {
		t.Errorf("expected the block anchor to be dropped, got %q", reloaded.BlockID)
	}
	if reloaded.Body != "Make it configurable" {
		t.Errorf("the comment itself must survive, got %q", reloaded.Body)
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
	if got.ProjectName != "payments" {
		t.Errorf("source name = %q", got.ProjectName)
	}
	if got.CreatedByName != "Jorge" {
		t.Errorf("author name = %q", got.CreatedByName)
	}
	if got.BlockCount != 3 {
		t.Errorf("block count = %d, want 3", got.BlockCount)
	}
	if got.OpenQuestions != 1 {
		t.Errorf("open questions = %d, want 1", got.OpenQuestions)
	}
	if got.UnresolvedComments != 1 {
		t.Errorf("unresolved comments = %d, want 1", got.UnresolvedComments)
	}
	// A plan with nothing to warn about carries no tone, and must not be laundered into a quiet one.
	if got.Alert != nil {
		t.Errorf("alert = %q, want nothing at all", *got.Alert)
	}
}

func TestTheAlertIsTheLoudestCallout(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	p, repo := seedPlan(t, db)

	doc := &plan.Document{Title: p.Title, Summary: p.Summary, Language: p.Language}
	// Ordered least to loudest on purpose: the query must rank, not take the first it finds.
	for _, payload := range []string{
		`{"tone":"success","text":"the migration is additive"}`,
		`{"tone":"warning","text":"a retry could double-charge"}`,
		`{"tone":"danger","text":"the key comparison is the safety property"}`,
	} {
		doc.Add(plan.BlockDraft{Type: plan.BlockCallout, Payload: json.RawMessage(payload)})
	}
	n := 0
	if err := p.ApplyDocument(doc, func() string { n++; return fmt.Sprintf("b-callout-%d", n) }, time.Now().UTC()); err != nil {
		t.Fatalf("applying document: %v", err)
	}
	if err := repo.Save(ctx, p); err != nil {
		t.Fatalf("saving plan: %v", err)
	}

	summaries, err := repo.List(ctx, app.PlanFilter{Limit: 10})
	if err != nil {
		t.Fatalf("listing plans: %v", err)
	}
	if got := summaries[0].Alert; got == nil || *got != "danger" {
		t.Fatalf("alert = %v, want danger", got)
	}
}

func TestAQuietCalloutRaisesNoAlert(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	p, repo := seedPlan(t, db)

	doc := &plan.Document{Title: p.Title, Summary: p.Summary, Language: p.Language}
	doc.Add(plan.BlockDraft{Type: plan.BlockCallout, Payload: json.RawMessage(`{"tone":"info","text":"the stack is Go and SQLite"}`)})
	if err := p.ApplyDocument(doc, func() string { return "b-info" }, time.Now().UTC()); err != nil {
		t.Fatalf("applying document: %v", err)
	}
	if err := repo.Save(ctx, p); err != nil {
		t.Fatalf("saving plan: %v", err)
	}

	summaries, err := repo.List(ctx, app.PlanFilter{Limit: 10})
	if err != nil {
		t.Fatalf("listing plans: %v", err)
	}
	if got := summaries[0].Alert; got != nil {
		t.Fatalf("alert = %q, want nothing: info is not an alarm", *got)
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
		ID: "p-orphan", ProjectID: "does-not-exist", Title: "Orphan", Status: plan.StatusDraft,
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := NewPlanRepo(db).Create(context.Background(), orphan); err == nil {
		t.Fatal("expected the foreign key on project_id to reject the insert")
	}
}

// The page and its total have to be cut from the same query, and the counts have to see plans the
// page never loaded — that is the whole reason they are their own statement.
func TestCountMatchesTheFilterAndCountsBeyondThePage(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	seeded, repo := seedPlan(t, db)

	for i := range 4 {
		extra := *seeded
		extra.ID = fmt.Sprintf("p-extra-%d", i)
		extra.Title = fmt.Sprintf("Another plan %d", i)
		extra.Blocks = nil
		if err := repo.Create(ctx, &extra); err != nil {
			t.Fatalf("seeding extra plan: %v", err)
		}
	}

	page, err := repo.List(ctx, app.PlanFilter{Limit: 2})
	if err != nil {
		t.Fatalf("listing: %v", err)
	}
	total, err := repo.Count(ctx, app.PlanFilter{Limit: 2})
	if err != nil {
		t.Fatalf("counting: %v", err)
	}
	if len(page) != 2 || total != 5 {
		t.Fatalf("page = %d of %d, want 2 of 5", len(page), total)
	}

	narrowed, err := repo.Count(ctx, app.PlanFilter{Query: "Another"})
	if err != nil {
		t.Fatalf("counting a filtered queue: %v", err)
	}
	if narrowed != 4 {
		t.Errorf("filtered count = %d, want 4", narrowed)
	}
}

func TestCountsReportTheShapeOfTheQueue(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	seeded, repo := seedPlan(t, db)

	archived := *seeded
	archived.ID = "p-archived"
	archived.Blocks = nil
	when := seeded.CreatedAt
	archived.ArchivedAt = &when
	if err := repo.Create(ctx, &archived); err != nil {
		t.Fatalf("seeding archived plan: %v", err)
	}

	counts, err := repo.Counts(ctx, "")
	if err != nil {
		t.Fatalf("counting: %v", err)
	}
	if got := counts.ByStatus[seeded.Status]; got != 1 {
		t.Errorf("%s = %d, want 1 (the archived one is out of circulation)", seeded.Status, got)
	}
	if counts.Archived != 1 {
		t.Errorf("archived = %d, want 1", counts.Archived)
	}
	if got := counts.ByProject["src-1"]; got != 1 {
		t.Errorf("project count = %d, want 1", got)
	}

	// A scope the queue is empty in must answer zero, not everything.
	elsewhere, err := repo.Counts(ctx, "src-nope")
	if err != nil {
		t.Fatalf("counting another project: %v", err)
	}
	if len(elsewhere.ByStatus) != 0 || elsewhere.Archived != 0 {
		t.Errorf("a project with no plans reported %v / %d archived", elsewhere.ByStatus, elsewhere.Archived)
	}
}

// A flow is a graph, and the round trip has to bring back the same one: node order is the reading
// order, and an edge pointing at the wrong node draws a different process entirely.
func TestFlowRoundTripKeepsTheGraph(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	seedPlan(t, db)
	repo := NewFlowRepo(db)

	seq := 0
	built, err := flow.New(flow.Draft{
		ProjectID: "src-1",
		Name:      "bank payout",
		Entry:     "POST /bank-payouts",
		Gaps:      "El flujo de OTP.",
		Commit:    "abc1234",
		Nodes: []flow.Node{
			{Key: "r", Kind: flow.KindEntry, Label: "POST /bank-payouts", File: "routes.go", Symbol: "Register", Line: 241, Service: "revo"},
			{Key: "h", Kind: flow.KindStep, Label: "CreateBankPayout", File: "handler.go", Line: 259, Service: "revo"},
			{Key: "q", Kind: flow.KindEnqueue, Label: "antifraud:order-validation", File: "service.go", Line: 479, Service: "revo"},
			{Key: "w", Kind: flow.KindStep, Label: "PerformFiatTransfer", File: "worker.go", Line: 12, Service: "ep-gw"},
		},
		Edges: []flow.Edge{
			{From: "r", To: "h"},
			{From: "h", To: "q"},
			{From: "q", To: "w", Kind: flow.EdgeQueue},
		},
	}, "f-1", func() string { seq++; return fmt.Sprintf("n-%d", seq) }, time.Now().UTC())
	if err != nil {
		t.Fatalf("building flow: %v", err)
	}
	if err := repo.Create(ctx, built); err != nil {
		t.Fatalf("creating flow: %v", err)
	}

	loaded, err := repo.Get(ctx, "f-1")
	if err != nil {
		t.Fatalf("loading flow: %v", err)
	}

	if len(loaded.Nodes) != 4 || loaded.Nodes[0].Key != "r" || loaded.Nodes[3].Key != "w" {
		t.Fatalf("node order is the reading order, got %v", loaded.Nodes)
	}
	if loaded.Nodes[0].Symbol != "Register" || loaded.Nodes[0].Line != 241 {
		t.Errorf("the citation did not survive: %+v", loaded.Nodes[0])
	}
	if loaded.Gaps == "" || loaded.Commit != "abc1234" {
		t.Errorf("gaps and commit are what a refresh needs, got %q / %q", loaded.Gaps, loaded.Commit)
	}

	queue := 0
	for _, e := range loaded.Edges {
		if e.Kind == flow.EdgeQueue {
			queue++
			if from, ok := loaded.Node(e.From); !ok || from.Kind != flow.KindEnqueue {
				t.Errorf("the queue hop leaves the enqueue, got %+v", e)
			}
		}
	}
	if queue != 1 {
		t.Errorf("queue edges = %d, want 1", queue)
	}

	if crosses := loaded.Crosses(); len(crosses) != 2 || crosses[1] != "ep-gw" {
		t.Errorf("Crosses() = %v", crosses)
	}
}

func TestDeletingAFlowTakesItsGraphWithIt(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	seedPlan(t, db)
	repo := NewFlowRepo(db)

	built, _ := flow.New(flow.Draft{
		ProjectID: "src-1", Name: "x", Entry: "GET /x", Gaps: "todo",
		Nodes: []flow.Node{{Key: "a", Kind: flow.KindEntry, Label: "GET /x", File: "r.go", Line: 1}},
	}, "f-2", func() string { return "n-1" }, time.Now().UTC())
	if err := repo.Create(ctx, built); err != nil {
		t.Fatalf("creating: %v", err)
	}
	if err := repo.Delete(ctx, "f-2"); err != nil {
		t.Fatalf("deleting: %v", err)
	}

	var orphans int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM flow_nodes WHERE flow_id = 'f-2'`).Scan(&orphans); err != nil {
		t.Fatalf("counting: %v", err)
	}
	if orphans != 0 {
		t.Errorf("%d nodes outlived their flow", orphans)
	}
}

// The lifecycle is the layer a flowchart cannot hold, and its two answers — what is stuck and what
// nothing emits — have to survive the round trip or they are opinions rather than findings.
func TestProcessRoundTripKeepsStatesTransitionsAndTheirMarks(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	seedPlan(t, db)
	repo := NewProcessRepo(db)

	seq := 0
	built, err := process.New(process.Draft{
		ProjectID: "src-1",
		Name:      "Bank payout",
		Entity:    "AccountOrderState",
		Commit:    "533872b",
		States: []process.State{
			{Key: "created", Name: "Created", Kind: process.KindInitial, File: "order.go", Symbol: "State", Line: 181},
			{Key: "validating", Name: "Validating", Kind: process.KindWaiting, File: "order.go", Line: 184},
			{Key: "settled", Name: "Settled", Kind: process.KindSuccess, File: "order.go", Line: 191},
		},
		Transitions: []process.Transition{
			{From: "created", To: "validating", Trigger: "POST /bank-payouts", Flow: "create", File: "s.go", Line: 835},
			{From: "validating", To: "settled", Trigger: "revo:bankpayoutleg:validationapproved", File: "p.go", Line: 596, Unwired: true},
		},
	}, "pr-1", func() string { seq++; return fmt.Sprintf("st-%d", seq) }, time.Now().UTC())
	if err != nil {
		t.Fatalf("building process: %v", err)
	}
	if err := repo.Create(ctx, built); err != nil {
		t.Fatalf("creating process: %v", err)
	}

	loaded, err := repo.Get(ctx, "pr-1")
	if err != nil {
		t.Fatalf("loading process: %v", err)
	}

	if len(loaded.States) != 3 || loaded.States[0].Key != "created" {
		t.Fatalf("state order is the reading order, got %v", loaded.States)
	}
	if loaded.States[0].Symbol != "State" || loaded.States[0].Line != 181 {
		t.Errorf("the citation did not survive: %+v", loaded.States[0])
	}

	if len(loaded.Unwired()) != 1 {
		t.Fatalf("the unwired mark did not survive: %v", loaded.Transitions)
	}
	// The only way out of validating is a move nothing emits, so an order in it never leaves.
	stuck := loaded.Stuck()
	if len(stuck) != 1 || stuck[0].Key != "validating" {
		t.Fatalf("Stuck() = %v", stuck)
	}
	if flows := loaded.Flows(); len(flows) != 1 || flows[0] != "create" {
		t.Errorf("Flows() = %v", flows)
	}
}

// Re-recording keeps the id, which is the whole reason it exists: a lifecycle transition names
// the flow, the sidebar links to it, and somebody has the URL open.
func TestReplacingAFlowKeepsItsIdentityAndSwapsItsGraph(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	seedPlan(t, db)
	repo := NewFlowRepo(db)
	changes := NewTraceChangeRepo(db)

	// Explicit instants: two recordings are seconds apart in the product, and on Windows two
	// time.Now() calls in a row can land on the same one.
	first := time.Date(2026, 8, 9, 10, 0, 0, 0, time.UTC)
	second := first.Add(time.Minute)

	build := func(at time.Time, extra ...flow.Node) *flow.Flow {
		t.Helper()
		seq := 0
		nodes := append([]flow.Node{
			{Key: "r", Kind: flow.KindEntry, Label: "POST /bank-payouts", File: "routes.go", Line: 241},
		}, extra...)
		f, err := flow.New(flow.Draft{
			ProjectID: "src-1", Name: "payout", Entry: "POST /x", Gaps: "todo", Nodes: nodes,
		}, "f-1", func() string { seq++; return fmt.Sprintf("n-%d", seq) }, at)
		if err != nil {
			t.Fatalf("building: %v", err)
		}
		return f
	}

	before := build(first)
	if err := repo.Create(ctx, before); err != nil {
		t.Fatalf("creating: %v", err)
	}

	after := build(second, flow.Node{
		Key: "q", Kind: flow.KindEnqueue, Label: "antifraud", File: "service.go", Line: 479,
	})
	seq := 0
	diff := flow.Diff(before, after, after.UpdatedAt, func() string { seq++; return fmt.Sprintf("c-%d", seq) })
	if err := repo.Replace(ctx, after, diff); err != nil {
		t.Fatalf("replacing: %v", err)
	}

	loaded, err := repo.Get(ctx, "f-1")
	if err != nil {
		t.Fatalf("loading: %v", err)
	}
	if len(loaded.Nodes) != 2 {
		t.Fatalf("the old graph must be gone, not merged: %v", loaded.Nodes)
	}

	// The record of what moved is keyed on the moment of the recording, so a re-trace that
	// changed nothing does not keep showing the batch before it.
	recorded, err := changes.Latest(ctx, trace.SubjectFlow, "f-1", after.UpdatedAt)
	if err != nil {
		t.Fatalf("reading changes: %v", err)
	}
	if len(recorded) != 1 || recorded[0].Kind != trace.Added {
		t.Fatalf("expected one added node, got %v", recorded)
	}
	if other, _ := changes.Latest(ctx, trace.SubjectFlow, "f-1", before.UpdatedAt); len(other) != 0 {
		t.Errorf("a recording that changed nothing reports nothing, got %v", other)
	}
}
