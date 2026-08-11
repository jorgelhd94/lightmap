package plan

import (
	"slices"
	"testing"
)

func TestLCSKeepsTheLongestRunSoOneMoveIsOneChange(t *testing.T) {
	before := []string{"a", "b", "c", "d", "e"}
	after := []string{"b", "c", "d", "e", "a"}

	moved := movedIDs(before, after)
	if !slices.Equal(moved, []string{"a"}) {
		t.Fatalf("dragging one block to the end must report exactly one move, got %v", moved)
	}
}

func TestLCSReportsNothingWhenOrderIsUnchanged(t *testing.T) {
	ids := []string{"a", "b", "c"}
	if moved := movedIDs(ids, ids); len(moved) != 0 {
		t.Fatalf("expected no moves, got %v", moved)
	}
}

func TestLCSIgnoresAddedAndRemovedIDs(t *testing.T) {
	before := []string{"a", "b", "c"}
	after := []string{"a", "x", "b", "c"}

	if moved := movedIDs(before, after); len(moved) != 0 {
		t.Fatalf("inserting a new block must not report the ones after it as moved, got %v", moved)
	}
}

func TestLCSReportsASwapAsOneMove(t *testing.T) {
	before := []string{"a", "b", "c", "d"}
	after := []string{"a", "c", "b", "d"}

	if moved := movedIDs(before, after); len(moved) != 1 {
		t.Fatalf("swapping two neighbours must report one move, got %v", moved)
	}
}
