package app

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/project"
)

type harness struct {
	svc      *PlanService
	sources  *memProjects
	sourceID string
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	clock := newClock()
	sources := newMemProjects()
	src, err := project.New(project.NewParams{ID: "src-1", Name: "payments", Now: clock.Now()})
	if err != nil {
		t.Fatalf("seeding source: %v", err)
	}
	if err := sources.Create(context.Background(), src); err != nil {
		t.Fatalf("seeding source: %v", err)
	}
	return &harness{
		svc:      NewPlanService(newMemPlans(), newMemComments(), sources, newMemChanges(), clock, &seqIDs{}, "http://lightmap.internal:8080"),
		sources:  sources,
		sourceID: src.ID,
	}
}

func (h *harness) createPublished(t *testing.T) *plan.Plan {
	t.Helper()
	p, err := h.svc.CreatePlan(context.Background(), CreatePlanInput{
		ProjectID: h.sourceID,
		Title:     "Add idempotency to POST /payments",
		Blocks: []plan.BlockDraft{
			{Type: plan.BlockHeading, Payload: json.RawMessage(`{"level":2,"text":"Idempotency middleware"}`)},
			{Type: plan.BlockOpenQuestion, Payload: json.RawMessage(`{"questions":[{"q":"Key TTL: 24h or configurable?"}]}`)},
		},
		CreatedBy: "u-agent",
		Publish:   true,
	})
	if err != nil {
		t.Fatalf("creating plan: %v", err)
	}
	return p
}

func TestPlanFeedbackLoop(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)

	p := h.createPublished(t)
	if p.Status != plan.StatusInReview {
		t.Fatalf("expected a published plan to be in_review, got %s", p.Status)
	}

	comment, err := h.svc.AddComment(ctx, AddCommentInput{
		PlanID: p.ID, BlockID: p.Blocks[0].ID, AuthorID: "u-human",
		Body: "TTL must be configurable per client",
	})
	if err != nil {
		t.Fatalf("adding comment: %v", err)
	}

	if _, err := h.svc.Decide(ctx, p.ID, DecisionRequestChanges, "u-human"); err != nil {
		t.Fatalf("requesting changes: %v", err)
	}

	pending, err := h.svc.Feedback(ctx, p.ID, nil)
	if err != nil {
		t.Fatalf("reading feedback: %v", err)
	}
	if len(pending) != 1 || pending[0].Anchor() != "block:"+p.Blocks[0].ID {
		t.Fatalf("expected one comment anchored to the heading, got %+v", pending)
	}

	// The agent answers the feedback by revising the block the reviewer commented on.
	newTitle := `{"level":2,"text":"Idempotency middleware, TTL configurable"}`
	revised, err := h.svc.UpdateBlocks(ctx, p.ID, plan.BlockPatch{
		Edit: []plan.BlockEdit{{BlockID: p.Blocks[0].ID, Payload: json.RawMessage(newTitle)}},
	})
	if err != nil {
		t.Fatalf("revising the block: %v", err)
	}
	if !strings.Contains(string(revised.Blocks[0].Payload), "TTL configurable") {
		t.Fatalf("the revision was not applied: %s", revised.Blocks[0].Payload)
	}

	if _, err := h.svc.ResolveComment(ctx, comment.ID, "Made it configurable, defaulting to 24h"); err != nil {
		t.Fatalf("resolving comment: %v", err)
	}
	pending, err = h.svc.Feedback(ctx, p.ID, nil)
	if err != nil {
		t.Fatalf("reading feedback: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("expected no pending feedback, got %d", len(pending))
	}

	if _, err := h.svc.PublishPlan(ctx, p.ID); err != nil {
		t.Fatalf("republishing: %v", err)
	}
	approved, err := h.svc.Decide(ctx, p.ID, DecisionApprove, "u-human")
	if err != nil {
		t.Fatalf("approving: %v", err)
	}
	if !approved.Status.UnlocksImplementation() {
		t.Fatalf("expected approval to unlock implementation, got %s", approved.Status)
	}
	if approved.DecidedBy != "u-human" {
		t.Fatalf("expected the approver to be recorded, got %q", approved.DecidedBy)
	}
}

func TestApprovedPlanIsFrozen(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p := h.createPublished(t)

	if _, err := h.svc.Decide(ctx, p.ID, DecisionApprove, "u-human"); err != nil {
		t.Fatalf("approving: %v", err)
	}

	sneaky := plan.BlockPatch{Edit: []plan.BlockEdit{{BlockID: p.Blocks[0].ID, Payload: json.RawMessage(`{"level":2,"text":"Sneaky rewrite"}`)}}}
	if _, err := h.svc.UpdateBlocks(ctx, p.ID, sneaky); err == nil {
		t.Fatal("expected editing an approved plan to be refused")
	}
}

func TestCreatePlanRejectsUnknownSource(t *testing.T) {
	h := newHarness(t)
	_, err := h.svc.CreatePlan(context.Background(), CreatePlanInput{
		ProjectID: "src-404",
		Title:     "Whatever",
		Blocks:    []plan.BlockDraft{{Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"Do it"}`)}},
	})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestCommentCannotAnchorToAnUnknownBlock(t *testing.T) {
	h := newHarness(t)
	p := h.createPublished(t)

	_, err := h.svc.AddComment(context.Background(), AddCommentInput{
		PlanID: p.ID, BlockID: "b404", AuthorID: "u-human", Body: "?",
	})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestResolvingTwiceIsRefused(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p := h.createPublished(t)

	c, err := h.svc.AddComment(ctx, AddCommentInput{PlanID: p.ID, AuthorID: "u-human", Body: "Rename the table"})
	if err != nil {
		t.Fatalf("adding comment: %v", err)
	}
	if _, err := h.svc.ResolveComment(ctx, c.ID, "Renamed"); err != nil {
		t.Fatalf("resolving: %v", err)
	}
	if _, err := h.svc.ResolveComment(ctx, c.ID, "Renamed again"); err == nil {
		t.Fatal("expected the second resolve to be refused")
	}
}

func TestPlanURLIsAbsoluteForTheAgent(t *testing.T) {
	h := newHarness(t)
	if got := h.svc.PlanURL("p-1"); got != "http://lightmap.internal:8080/plans/p-1" {
		t.Fatalf("unexpected plan url: %q", got)
	}
}

func TestMovePlanRefilesEvenWhenTheStatusIsFrozen(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	p := h.createPublished(t)

	if _, err := h.svc.Decide(ctx, p.ID, DecisionApprove, "reviewer"); err != nil {
		t.Fatalf("approving: %v", err)
	}

	other, err := project.New(project.NewParams{ID: "src-2", Name: "orders", Now: time.Now()})
	if err != nil {
		t.Fatalf("building source: %v", err)
	}
	if err := h.sources.Create(ctx, other); err != nil {
		t.Fatalf("seeding source: %v", err)
	}

	moved, err := h.svc.MovePlan(ctx, p.ID, other.ID)
	if err != nil {
		t.Fatalf("moving an approved plan must be allowed: %v", err)
	}
	if moved.ProjectID != other.ID {
		t.Fatalf("plan still filed under %q", moved.ProjectID)
	}

	reloaded, err := h.svc.GetPlan(ctx, p.ID)
	if err != nil {
		t.Fatalf("reloading: %v", err)
	}
	if reloaded.ProjectID != other.ID {
		t.Fatalf("the move was not persisted: %q", reloaded.ProjectID)
	}
}

func TestMovePlanRejectsAnUnknownSource(t *testing.T) {
	h := newHarness(t)
	p := h.createPublished(t)

	if _, err := h.svc.MovePlan(context.Background(), p.ID, "src-nope"); err == nil {
		t.Fatal("moving to a source that does not exist must fail")
	}
}

func TestEditingAndDeletingReviewComments(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p := h.createPublished(t)

	add := func(body string) *plan.Comment {
		t.Helper()
		c, err := h.svc.AddComment(ctx, AddCommentInput{PlanID: p.ID, AuthorID: "u-human", Body: body})
		if err != nil {
			t.Fatalf("adding comment: %v", err)
		}
		return c
	}

	edited, err := h.svc.EditComment(ctx, add("Cambiar esto").ID, "Renombrar el campo a approved_by")
	if err != nil {
		t.Fatalf("EditComment: %v", err)
	}
	if edited.Body != "Renombrar el campo a approved_by" || edited.EditedAt == nil {
		t.Errorf("comment = %+v, want the new body and an edit stamp", edited)
	}

	removed := add("Un despiste")
	if err := h.svc.DeleteComment(ctx, removed.ID); err != nil {
		t.Fatalf("DeleteComment: %v", err)
	}
	comments, err := h.svc.ListComments(ctx, p.ID)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	for _, c := range comments {
		if c.ID == removed.ID {
			t.Fatal("deleted comment is still listed")
		}
	}

	closed := add("Ya contestado")
	if _, err := h.svc.ResolveComment(ctx, closed.ID, "Hecho"); err != nil {
		t.Fatalf("ResolveComment: %v", err)
	}
	if err := h.svc.DeleteComment(ctx, closed.ID); !errors.Is(err, plan.ErrCommentResolved) {
		t.Errorf("DeleteComment on a resolved comment = %v, want ErrCommentResolved", err)
	}

	if _, err := h.svc.EditComment(ctx, "nope", "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("EditComment on a missing comment = %v, want ErrNotFound", err)
	}
}

func TestUpdatingPlanLevelBlocksIsRecordedAsAChange(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)

	p, err := h.svc.CreatePlan(ctx, CreatePlanInput{
		ProjectID: h.sourceID,
		Title:     "Freeze part of the balance",
		Blocks: []plan.BlockDraft{
			{Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"the field is frozen_balance"}`)},
			{Type: plan.BlockCallout, Payload: json.RawMessage(`{"tone":"warning","text":"concurrent payouts"}`)},
			{Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"first"}`)},
		},
		CreatedBy: "u-agent",
		Publish:   true,
	})
	if err != nil {
		t.Fatalf("creating plan: %v", err)
	}

	first := p.Blocks[0]

	updated, err := h.svc.UpdateBlocks(ctx, p.ID, plan.BlockPatch{
		Edit: []plan.BlockEdit{{BlockID: first.ID, Payload: json.RawMessage(`{"text":"the field is frozen_amount"}`)}},
		Add: []plan.BlockInsert{
			{Draft: plan.BlockDraft{Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"renamed after review"}`)}},
		},
	})
	if err != nil {
		t.Fatalf("UpdateBlocks: %v", err)
	}
	if len(updated.Blocks) != 4 || updated.Blocks[0].ID != first.ID {
		t.Fatalf("blocks = %+v, want the edited one kept in place and one appended", updated.Blocks)
	}

	changes, err := h.svc.ChangesSinceReview(ctx, updated)
	if err != nil {
		t.Fatalf("ChangesSinceReview: %v", err)
	}
	kinds := map[plan.ChangeKind]int{}
	for _, c := range changes {
		kinds[c.Kind]++
	}
	if kinds[plan.ChangeBlockEdited] != 1 || kinds[plan.ChangeBlockAdded] != 1 || len(changes) != 2 {
		t.Errorf("changes = %+v, want exactly one edit and one addition", changes)
	}
}

func TestEditingABlockFromTheUIIsAlsoRecorded(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p := h.createPublished(t)

	updated, _, err := h.svc.UpdateBlockPayload(ctx, p.ID, p.Blocks[1].ID,
		json.RawMessage(`{"questions":[{"q":"Key TTL: 24h, configurable, or per client?"}]}`))
	if err != nil {
		t.Fatalf("UpdateBlockPayload: %v", err)
	}

	changes, err := h.svc.ChangesSinceReview(ctx, updated)
	if err != nil {
		t.Fatalf("ChangesSinceReview: %v", err)
	}
	if len(changes) != 1 || changes[0].Kind != plan.ChangeBlockEdited {
		t.Errorf("changes = %+v, want one block_edited", changes)
	}
}

// A page that stops at the limit and a total that counts the whole queue: without the second, a
// list of fifty out of two hundred looks exactly like a list of everything there is.
func TestListPlansPagesAndReportsTheWholeQueue(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	for range 7 {
		h.createPublished(t)
	}

	first, err := h.svc.ListPlans(ctx, PlanFilter{Limit: 3})
	if err != nil {
		t.Fatalf("listing: %v", err)
	}
	if len(first.Items) != 3 || first.Total != 7 {
		t.Fatalf("first page = %d items of %d, want 3 of 7", len(first.Items), first.Total)
	}

	last, err := h.svc.ListPlans(ctx, PlanFilter{Limit: 3, Offset: 6})
	if err != nil {
		t.Fatalf("listing the tail: %v", err)
	}
	if len(last.Items) != 1 || last.Total != 7 {
		t.Fatalf("last page = %d items of %d, want 1 of 7", len(last.Items), last.Total)
	}

	// The total answers the filter, not the table.
	none, err := h.svc.ListPlans(ctx, PlanFilter{Limit: 3, Query: "nothing matches this"})
	if err != nil {
		t.Fatalf("listing a filtered queue: %v", err)
	}
	if none.Total != 0 {
		t.Errorf("filtered total = %d, want 0", none.Total)
	}
}

// The navigation counts without downloading the queue, which is the only way its numbers stay
// right once the queue is longer than a page.
func TestPlanCountsDoNotComeFromAPage(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	for range 4 {
		h.createPublished(t)
	}
	archived := h.createPublished(t)
	if _, err := h.svc.ArchivePlan(ctx, archived.ID); err != nil {
		t.Fatalf("archiving: %v", err)
	}

	counts, err := h.svc.PlanCounts(ctx, "")
	if err != nil {
		t.Fatalf("counting: %v", err)
	}
	if got := counts.ByStatus[plan.StatusInReview]; got != 4 {
		t.Errorf("in_review = %d, want 4", got)
	}
	if counts.Archived != 1 {
		t.Errorf("archived = %d, want 1", counts.Archived)
	}
	if got := counts.ByProject[h.sourceID]; got != 4 {
		t.Errorf("project count = %d, want 4 (an archived plan is out of circulation)", got)
	}
}
