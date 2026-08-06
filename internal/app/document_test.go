package app

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
)

// documentOf projects a plan back into the shape the editor posts: every block in order, each
// carrying the id it already has. That is what a save with no edits sends.
func documentOf(p *plan.Plan) *plan.Document {
	doc := &plan.Document{PlanID: p.ID, Title: p.Title, Summary: p.Summary, Language: p.Language}
	for _, block := range p.Blocks {
		doc.Add(plan.BlockDraft{Type: block.Type, Payload: block.Payload}.WithID(block.ID))
	}
	return doc
}

func (h *harness) planWithBlocks(t *testing.T) *plan.Plan {
	t.Helper()
	p, err := h.svc.CreatePlan(context.Background(), CreatePlanInput{
		ProjectID: h.sourceID,
		Title:     "Rework the plan document",
		Blocks: []plan.BlockDraft{
			{Type: plan.BlockHeading, Payload: json.RawMessage(`{"level":2,"text":"Context"}`)},
			{Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"one"}`)},
			{Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"two"}`)},
			{Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"three"}`)},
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
	// Drag the second block down to the end.
	blocks := doc.Blocks
	moved := blocks[1]
	doc.Blocks = append(append(append([]plan.BlockDraft{}, blocks[:1]...), blocks[2:]...), moved)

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

// A block dropped from the document is a block the reviewer deleted, and nothing else moves.
func TestRemovingOneBlockRecordsOneRemoval(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p := h.planWithBlocks(t)

	doc := documentOf(p)
	doc.Blocks = append(doc.Blocks[:1], doc.Blocks[2:]...)

	saved, err := h.svc.UpdateDocument(ctx, p.ID, doc, p.Revision)
	if err != nil {
		t.Fatalf("UpdateDocument: %v", err)
	}

	changes, err := h.svc.ChangesSinceReview(ctx, saved)
	if err != nil {
		t.Fatalf("ChangesSinceReview: %v", err)
	}
	if len(changes) != 1 || changes[0].Kind != plan.ChangeBlockRemoved {
		t.Fatalf("expected exactly one block_removed, got %+v", changes)
	}
}
