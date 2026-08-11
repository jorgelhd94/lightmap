package plan

import (
	"encoding/json"
	"testing"
	"time"
)

func planWithBlocks(t *testing.T, ids ...string) *Plan {
	t.Helper()
	p := &Plan{ID: "p1", Status: StatusInReview}
	for i, id := range ids {
		p.Blocks = append(p.Blocks, Block{
			ID: id, Type: BlockNote, Position: i,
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

// A block that keeps its id keeps its comments, so a retype is one change, not a death and a birth.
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

func TestInsertingABlockDoesNotReportItsNeighboursAsMoved(t *testing.T) {
	before := planWithBlocks(t, "a", "b", "c")
	after := planWithBlocks(t, "a", "x", "b", "c")

	counts := kindsOf(diffFor(before, after))
	if counts[ChangeBlockAdded] != 1 {
		t.Fatalf("expected 1 block_added, got %v", counts)
	}
	if counts[ChangeBlockReordered] != 0 {
		t.Fatalf("an insertion must not push its neighbours out of the LCS: %v", counts)
	}
}
