package process_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/process"
	"github.com/jorgelhd94/lightmap/internal/domain/trace"
)

func diff(t *testing.T, before, after process.Draft) []trace.Change {
	t.Helper()
	seq := 0
	return process.Diff(build(t, before), build(t, after), time.Now(),
		func() string { seq++; return fmt.Sprintf("c-%d", seq) })
}

func kinds(changes []trace.Change) map[trace.Kind]int {
	out := map[trace.Kind]int{}
	for _, c := range changes {
		out[c.Kind]++
	}
	return out
}

func TestARerecordingThatChangedNothingReportsNothing(t *testing.T) {
	if got := diff(t, draft(nil), draft(nil)); len(got) != 0 {
		t.Fatalf("expected no changes, got %v", got)
	}
}

// The row the whole exercise is for. Nothing fails when an event simply stops being published:
// no test goes red, no log fires, and orders quietly pile up in a state nothing can leave.
func TestATransitionThatLostItsProducerIsReported(t *testing.T) {
	after := draft(func(d *process.Draft) { d.Transitions[1].Unwired = true })

	got := diff(t, draft(nil), after)
	if len(got) != 1 || got[0].Kind != trace.Unwired {
		t.Fatalf("expected one unwired move, got %v", got)
	}
	if !got[0].Structural() {
		t.Error("a move that can no longer happen is a change to the process")
	}
}

func TestATransitionThatGotItsProducerBackIsReported(t *testing.T) {
	before := draft(func(d *process.Draft) { d.Transitions[1].Unwired = true })

	got := diff(t, before, draft(nil))
	if len(got) != 1 || got[0].Kind != trace.Wired {
		t.Fatalf("expected one wired move, got %v", got)
	}
}

func TestANewStateAndANewMoveAreReported(t *testing.T) {
	after := draft(func(d *process.Draft) {
		d.States = append(d.States, state("reversing", "Reversing", process.KindActive))
		d.Transitions = append(d.Transitions, move("settled", "reversing", "reembolso admin"))
	})

	got := diff(t, draft(nil), after)
	if counts := kinds(got); counts[trace.Added] != 1 || counts[trace.Linked] != 1 {
		t.Fatalf("expected a state and the move into it, got %v", got)
	}
}

func TestAMoveThatDisappearedIsReported(t *testing.T) {
	after := draft(func(d *process.Draft) { d.Transitions = d.Transitions[:2] })

	got := diff(t, draft(nil), after)
	if len(got) != 1 || got[0].Kind != trace.Unlinked {
		t.Fatalf("expected one unlinked move, got %v", got)
	}
}

// A move is the same move when it joins the same two states on the same trigger. Changing the
// trigger makes it a different one, which is what a reader would say too.
func TestChangingTheTriggerIsADifferentMove(t *testing.T) {
	after := draft(func(d *process.Draft) { d.Transitions[1].Trigger = "ledger:bankpayoutleg:settled" })

	counts := kinds(diff(t, draft(nil), after))
	if counts[trace.Linked] != 1 || counts[trace.Unlinked] != 1 {
		t.Fatalf("expected the old move gone and a new one, got %v", counts)
	}
}

func TestAStateThatChangedKindIsRetyped(t *testing.T) {
	after := draft(func(d *process.Draft) { d.States[1].Kind = process.KindWaiting })

	got := diff(t, draft(nil), after)
	if len(got) != 1 || got[0].Kind != trace.Retyped {
		t.Fatalf("expected one retyped state, got %v", got)
	}
}
