package plan

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestLinearExtensionAcceptsParentsBeforeChildren(t *testing.T) {
	steps := []StepDraft{
		{ID: "s1"},
		{ID: "s2", ParentIDs: []string{"s1"}},
		{ID: "s3", ParentIDs: []string{"s1", "s2"}},
	}
	if err := assertLinearExtension(steps); err != nil {
		t.Fatalf("expected the document order to be accepted, got %v", err)
	}
}

func TestLinearExtensionRejectsAChildAboveItsParent(t *testing.T) {
	steps := []StepDraft{
		{ID: "s2", Title: "Wire the handler", ParentIDs: []string{"s1"}},
		{ID: "s1", Title: "Validate the payload"},
	}
	err := assertLinearExtension(steps)
	if err == nil {
		t.Fatal("expected a child placed above its parent to be rejected")
	}
	if got := err.Error(); !strings.Contains(got, "Validate the payload") || !strings.Contains(got, "Wire the handler") {
		t.Fatalf("the error must name both steps so the reviewer knows what blocks what, got %q", got)
	}
}

// A cycle can never be a linear extension, so the dedicated pass is gone but the error is not.
func TestLinearExtensionReportsACycleAsErrCycle(t *testing.T) {
	steps := []StepDraft{
		{ID: "s1", Title: "One", ParentIDs: []string{"s2"}},
		{ID: "s2", Title: "Two", ParentIDs: []string{"s1"}},
	}
	err := assertLinearExtension(steps)
	if !errors.Is(err, ErrCycle) {
		t.Fatalf("expected ErrCycle, got %v", err)
	}
}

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

