package app

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
)

// documentOf projects a plan back into the shape the editor posts, which is what a save with no
// edits sends: every node in order, every block carrying the id it already has.
func documentOf(p *plan.Plan) *plan.Document {
	doc := &plan.Document{PlanID: p.ID, Title: p.Title, Summary: p.Summary, Language: p.Language}
	for _, block := range p.Blocks {
		if block.StepID == "" {
			doc.Add(plan.BlockNode(plan.BlockDraft{Type: block.Type, Payload: block.Payload}.WithID(block.ID)))
		}
	}
	for _, step := range p.Steps {
		doc.Add(plan.StepNode(plan.StepDraft{
			ID: step.ID, Title: step.Title, Rationale: step.Rationale,
			Risk: step.Risk, Refs: step.Refs, ParentIDs: step.ParentIDs,
		}))
		for _, block := range p.Blocks {
			if block.StepID == step.ID {
				doc.Add(plan.BlockNode(plan.BlockDraft{Type: block.Type, Payload: block.Payload}.WithID(block.ID)))
			}
		}
	}
	return doc
}

func (h *harness) planWithBlocks(t *testing.T) *plan.Plan {
	t.Helper()
	p, err := h.svc.CreatePlan(context.Background(), CreatePlanInput{
		SourceID: h.sourceID,
		Title:    "Rework the plan document",
		Steps:    []plan.StepDraft{{ID: "s1", Title: "Mount the editor", Risk: plan.RiskLow}},
		Blocks: []plan.BlockDraft{
			{Type: plan.BlockHeading, Payload: json.RawMessage(`{"level":2,"text":"Context"}`)},
			{StepID: "s1", Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"one"}`)},
			{StepID: "s1", Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"two"}`)},
			{StepID: "s1", Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"three"}`)},
		},
		CreatedBy: "u-agent",
		Publish:   true,
	})
	if err != nil {
		t.Fatalf("creating plan: %v", err)
	}
	return p
}

func TestSavingAnUnchangedDocumentRecordsNothing(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p := h.planWithBlocks(t)

	saved, err := h.svc.UpdateDocument(ctx, p.ID, documentOf(p), p.Revision)
	if err != nil {
		t.Fatalf("UpdateDocument: %v", err)
	}

	changes, err := h.svc.ChangesSinceReview(ctx, saved)
	if err != nil {
		t.Fatalf("ChangesSinceReview: %v", err)
	}
	if len(changes) != 0 {
		t.Fatalf("a no-op save must record nothing, got %+v", changes)
	}
	for i, block := range saved.Blocks {
		if block.ID != p.Blocks[i].ID {
			t.Fatalf("block %d lost its id: %q -> %q", i, p.Blocks[i].ID, block.ID)
		}
	}
}

// The complaint that started the redesign: moving one block must read as one change.
func TestReorderingOneBlockRecordsOneChange(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p := h.planWithBlocks(t)

	doc := documentOf(p)
	// Drag the first note of the step down to the end.
	nodes := doc.Nodes
	moved := nodes[2]
	doc.Nodes = append(append(append([]plan.DocumentNode{}, nodes[:2]...), nodes[3:]...), moved)

	saved, err := h.svc.UpdateDocument(ctx, p.ID, doc, p.Revision)
	if err != nil {
		t.Fatalf("UpdateDocument: %v", err)
	}

	changes, err := h.svc.ChangesSinceReview(ctx, saved)
	if err != nil {
		t.Fatalf("ChangesSinceReview: %v", err)
	}
	if len(changes) != 1 || changes[0].Kind != plan.ChangeBlockReordered {
		t.Fatalf("expected exactly one block_reordered, got %+v", changes)
	}
}

func TestSavingAgainstAStaleRevisionIsRefused(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p := h.planWithBlocks(t)

	if _, err := h.svc.UpdateDocument(ctx, p.ID, documentOf(p), p.Revision); err != nil {
		t.Fatalf("first save: %v", err)
	}
	_, err := h.svc.UpdateDocument(ctx, p.ID, documentOf(p), p.Revision)
	if !errors.Is(err, plan.ErrStaleRevision) {
		t.Fatalf("expected ErrStaleRevision, got %v", err)
	}
}

func TestABlockDraggedIntoAStepReadsAsAMove(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p := h.planWithBlocks(t)

	doc := documentOf(p)
	// The plan-level heading is node 0; drop it below the step heading at node 1.
	doc.Nodes[0], doc.Nodes[1] = doc.Nodes[1], doc.Nodes[0]

	saved, err := h.svc.UpdateDocument(ctx, p.ID, doc, p.Revision)
	if err != nil {
		t.Fatalf("UpdateDocument: %v", err)
	}

	changes, err := h.svc.ChangesSinceReview(ctx, saved)
	if err != nil {
		t.Fatalf("ChangesSinceReview: %v", err)
	}
	if len(changes) != 1 || changes[0].Kind != plan.ChangeBlockMoved {
		t.Fatalf("expected one block_moved, got %+v", changes)
	}
	if changes[0].Before != "the plan body" || changes[0].After != "Mount the editor" {
		t.Fatalf("a move must name both owners, got %q -> %q", changes[0].Before, changes[0].After)
	}
}
