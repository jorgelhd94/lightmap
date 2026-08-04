package plan

import (
	"encoding/json"
	"testing"
	"time"
)

func planWithBlocks(t *testing.T, ids ...string) *Plan {
	t.Helper()
	p := &Plan{
		ID:     "p1",
		Status: StatusInReview,
		Steps:  []Step{{ID: "s1", Title: "One", Position: 0}},
	}
	for i, id := range ids {
		p.Blocks = append(p.Blocks, Block{
			ID: id, StepID: "s1", Type: BlockNote, Position: i,
			Payload: json.RawMessage(`{"text":"` + id + `"}`),
		})
	}
	return p
}

func kindsOf(changes []Change) map[ChangeKind]int {
	counts := map[ChangeKind]int{}
	for _, c := range changes {
		counts[c.Kind]++
	}
	return counts
}

func diffFor(before, after *Plan) []Change {
	n := 0
	return Diff(before, after, time.Unix(0, 0), func() string { n++; return "c" + string(rune('0'+n)) })
}

// The complaint that started this: one move must not report every block after it as changed.
func TestDraggingOneBlockReportsOneReorder(t *testing.T) {
	before := planWithBlocks(t, "a", "b", "c", "d", "e")
	after := planWithBlocks(t, "b", "c", "d", "e", "a")

	changes := diffFor(before, after)
	counts := kindsOf(changes)

	if counts[ChangeBlockReordered] != 1 {
		t.Fatalf("expected exactly 1 block_reordered, got %d (%v)", counts[ChangeBlockReordered], changes)
	}
	if counts[ChangeBlockEdited]+counts[ChangeBlockAdded]+counts[ChangeBlockRemoved] != 0 {
		t.Fatalf("a move is not an edit, an add or a removal: %v", changes)
	}
	if changes[0].BlockID != "a" {
		t.Fatalf("expected the moved block to be reported, got %q", changes[0].BlockID)
	}
}

func TestRemovingOneBlockDoesNotCascade(t *testing.T) {
	before := planWithBlocks(t, "a", "b", "c", "d")
	after := planWithBlocks(t, "a", "c", "d")

	counts := kindsOf(diffFor(before, after))
	if counts[ChangeBlockRemoved] != 1 {
		t.Fatalf("expected 1 block_removed, got %d", counts[ChangeBlockRemoved])
	}
	if len(counts) != 1 {
		t.Fatalf("a removal must be the only change reported, got %v", counts)
	}
}

func TestRetypingABlockKeepsItsIdentity(t *testing.T) {
	before := planWithBlocks(t, "a")
	after := planWithBlocks(t, "a")
	after.Blocks[0].Type = BlockCallout
	after.Blocks[0].Payload = json.RawMessage(`{"tone":"info","text":"a"}`)

	changes := diffFor(before, after)
	if len(changes) != 1 || changes[0].Kind != ChangeBlockRetyped {
		t.Fatalf("expected one block_retyped, got %v", changes)
	}
	if changes[0].Before != string(BlockNote) || changes[0].After != string(BlockCallout) {
		t.Fatalf("a retype must name both types, got %q -> %q", changes[0].Before, changes[0].After)
	}
}

func TestMovingABlockToAnotherStepReadsAsOneMove(t *testing.T) {
	before := planWithBlocks(t, "a", "b")
	before.Steps = append(before.Steps, Step{ID: "s2", Title: "Two", Position: 1})

	after := planWithBlocks(t, "a", "b")
	after.Steps = append(after.Steps, Step{ID: "s2", Title: "Two", Position: 1})
	after.Blocks[1].StepID = "s2"

	changes := diffFor(before, after)
	if len(changes) != 1 || changes[0].Kind != ChangeBlockMoved {
		t.Fatalf("expected one block_moved, got %v", changes)
	}
	if changes[0].Before != "One" || changes[0].After != "Two" {
		t.Fatalf("a move must name both owners, got %q -> %q", changes[0].Before, changes[0].After)
	}
}

func TestReorderingStepsReportsOneMove(t *testing.T) {
	before := &Plan{ID: "p1", Status: StatusInReview, Steps: []Step{
		{ID: "s1", Title: "One", Position: 0},
		{ID: "s2", Title: "Two", Position: 1},
		{ID: "s3", Title: "Three", Position: 2},
	}}
	after := &Plan{ID: "p1", Status: StatusInReview, Steps: []Step{
		{ID: "s3", Title: "Three", Position: 0},
		{ID: "s1", Title: "One", Position: 1},
		{ID: "s2", Title: "Two", Position: 2},
	}}

	changes := diffFor(before, after)
	if len(changes) != 1 || changes[0].Kind != ChangeStepReordered {
		t.Fatalf("expected one step_reordered, got %v", changes)
	}
	if changes[0].StepID != "s3" {
		t.Fatalf("expected the moved step, got %q", changes[0].StepID)
	}
}
