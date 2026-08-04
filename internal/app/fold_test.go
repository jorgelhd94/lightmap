package app

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
)

// Autosave writes on every pause, so the same edit arrives many times. The reviewer must see one
// change, with the text they last read on the left and the current text on the right.
func TestRepeatedEditsToOneBlockFoldIntoOneChange(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p := h.planWithBlocks(t)

	note := p.Blocks[1]
	for _, text := range []string{"second", "third", "fourth"} {
		if _, _, err := h.svc.UpdateBlockPayload(ctx, p.ID, note.ID, json.RawMessage(`{"text":"`+text+`"}`)); err != nil {
			t.Fatalf("UpdateBlock(%s): %v", text, err)
		}
	}

	changes, err := h.svc.ChangesSinceReview(ctx, p)
	if err != nil {
		t.Fatalf("ChangesSinceReview: %v", err)
	}
	if len(changes) != 1 {
		t.Fatalf("expected one folded change, got %d: %+v", len(changes), changes)
	}
	if changes[0].Kind != plan.ChangeBlockEdited || changes[0].BlockID != note.ID {
		t.Fatalf("wrong change: %+v", changes[0])
	}
}

// Two different blocks are two different things to look at, and must not collapse together.
func TestEditsToDifferentBlocksStayApart(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	p := h.planWithBlocks(t)

	for _, block := range p.Blocks[1:3] {
		if _, _, err := h.svc.UpdateBlockPayload(ctx, p.ID, block.ID, json.RawMessage(`{"text":"edited"}`)); err != nil {
			t.Fatalf("UpdateBlock: %v", err)
		}
	}

	changes, err := h.svc.ChangesSinceReview(ctx, p)
	if err != nil {
		t.Fatalf("ChangesSinceReview: %v", err)
	}
	if len(changes) != 2 {
		t.Fatalf("expected two changes, got %d: %+v", len(changes), changes)
	}
}
