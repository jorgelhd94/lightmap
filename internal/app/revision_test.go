package app

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
)

// The reviewer has the document open while the agent revises it over MCP. If that write does not
// move the revision, the reviewer's next keystroke saves the copy they loaded and the agent's
// work disappears with no trace in the change list.
func TestAnAgentRevisionMakesTheOpenEditorStale(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p := h.planWithBlocks(t)
	held := p.Revision

	if _, err := h.svc.UpdateBlocks(ctx, p.ID, plan.BlockPatch{
		Add: []plan.BlockInsert{
			{Draft: plan.BlockDraft{Type: plan.BlockNote, Payload: json.RawMessage(`{"text":"the agent answered"}`)}},
		},
	}); err != nil {
		t.Fatalf("UpdateBlocks: %v", err)
	}

	_, err := h.svc.UpdateDocument(ctx, p.ID, documentOf(p), held)
	if !errors.Is(err, plan.ErrStaleRevision) {
		t.Fatalf("expected the editor's save to be refused, got %v", err)
	}

	after, err := h.svc.GetPlan(ctx, p.ID)
	if err != nil {
		t.Fatalf("GetPlan: %v", err)
	}
	if len(after.Blocks) != len(p.Blocks)+1 {
		t.Fatalf("the agent's block is gone: %d blocks, want %d", len(after.Blocks), len(p.Blocks)+1)
	}
}

// Answering a question is a content change too, and it is the reviewer's own write.
func TestAnsweringAQuestionMovesTheRevision(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p, err := h.svc.CreatePlan(ctx, CreatePlanInput{
		ProjectID: h.sourceID,
		Title:     "Ask something",
		Blocks: []plan.BlockDraft{
			{Type: plan.BlockOpenQuestion, Payload: json.RawMessage(`{"questions":[{"q":"TTL?"}]}`)},
		},
		CreatedBy: "u-agent",
		Publish:   true,
	})
	if err != nil {
		t.Fatalf("creating plan: %v", err)
	}

	answered := json.RawMessage(`{"questions":[{"q":"TTL?","answer":"24h"}]}`)
	if _, _, err := h.svc.UpdateBlockPayload(ctx, p.ID, p.Blocks[0].ID, answered); err != nil {
		t.Fatalf("UpdateBlockPayload: %v", err)
	}
	after, err := h.svc.GetPlan(ctx, p.ID)
	if err != nil {
		t.Fatalf("GetPlan: %v", err)
	}
	if after.Revision == p.Revision {
		t.Fatalf("revision stayed at %d after an answer was written", after.Revision)
	}
}

// Deciding a plan leaves every block where it was, so an open editor is not stale.
func TestADecisionDoesNotMoveTheRevision(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p := h.planWithBlocks(t)

	if _, err := h.svc.Decide(ctx, p.ID, DecisionRequestChanges, "u-human"); err != nil {
		t.Fatalf("Decide: %v", err)
	}
	after, err := h.svc.GetPlan(ctx, p.ID)
	if err != nil {
		t.Fatalf("GetPlan: %v", err)
	}
	if after.Revision != p.Revision {
		t.Fatalf("revision moved from %d to %d on a decision", p.Revision, after.Revision)
	}
}
