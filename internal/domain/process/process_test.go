package process_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/process"
)

func state(key, name string, kind process.StateKind) process.State {
	return process.State{Key: key, Name: name, Kind: kind, File: "account_order.go", Symbol: "AccountOrderState", Line: 180}
}

func move(from, to, trigger string) process.Transition {
	return process.Transition{From: from, To: to, Trigger: trigger, File: "processor.go", Symbol: "Handle", Line: 72}
}

func draft(mutate func(d *process.Draft)) process.Draft {
	d := process.Draft{
		ProjectID: "prj-1",
		Name:      "Bank payout",
		Entity:    "AccountOrderState",
		States: []process.State{
			state("created", "Created", process.KindInitial),
			state("validating", "Validating", process.KindActive),
			state("settled", "Settled", process.KindSuccess),
			state("failed", "Failed", process.KindFailure),
		},
		Transitions: []process.Transition{
			move("created", "validating", "antifraud:order-validation"),
			move("validating", "settled", "ledger:bankpayoutleg:pending"),
			move("validating", "failed", "ledger:bankpayoutleg:failed"),
		},
	}
	if mutate != nil {
		mutate(&d)
	}
	return d
}

func build(t *testing.T, d process.Draft) *process.Process {
	t.Helper()
	seq := 0
	p, err := process.New(d, "p-1", func() string { seq++; return fmt.Sprintf("s-%d", seq) }, time.Now())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return p
}

func refuses(t *testing.T, d process.Draft, field string) {
	t.Helper()
	_, err := process.New(d, "p-1", func() string { return "s" }, time.Now())
	if err == nil {
		t.Fatalf("expected %s to be refused", field)
	}
	if !strings.Contains(err.Error(), field) {
		t.Fatalf("the error must name %s, got: %v", field, err)
	}
}

// The same rule flows carry: a state a reader cannot jump to may have been invented.
func TestAStateWithoutACitationIsRefused(t *testing.T) {
	refuses(t, draft(func(d *process.Draft) { d.States[1].File = "" }), "states[1].file")
	refuses(t, draft(func(d *process.Draft) { d.States[1].Line = 0 }), "states[1].line")
}

func TestATransitionMustSayWhatCausesIt(t *testing.T) {
	refuses(t, draft(func(d *process.Draft) { d.Transitions[0].Trigger = " " }), "transitions[0].trigger")
}

// A lifecycle with no start cannot be read from anywhere, and one with no ending claims the thing
// never finishes. Both are the author having stopped halfway.
func TestALifecycleNeedsOneStartAndAnEnding(t *testing.T) {
	refuses(t, draft(func(d *process.Draft) { d.States[0].Kind = process.KindActive }), "initial")
	refuses(t, draft(func(d *process.Draft) { d.States[1].Kind = process.KindInitial }), "initial")
	refuses(t, draft(func(d *process.Draft) {
		d.States[2].Kind = process.KindActive
		d.States[3].Kind = process.KindActive
	}), "ending")
}

func TestATransitionBetweenStatesThatAreNotThereIsRefused(t *testing.T) {
	refuses(t, draft(func(d *process.Draft) { d.Transitions[0].To = "nope" }), "transitions[0].to")
}

// The question a lifecycle exists to answer and no chain of flows can: where does a thing sit
// with nothing able to move it, and no ending to call it finished.
func TestStuckFindsAStateNothingLeaves(t *testing.T) {
	p := build(t, draft(func(d *process.Draft) {
		d.States = append(d.States, state("reversing", "Reversing", process.KindActive))
		// Nothing leaves reversing, and it is not an ending.
		d.Transitions = append(d.Transitions, move("settled", "reversing", "refund requested"))
	}))

	stuck := p.Stuck()
	if len(stuck) != 1 || stuck[0].Key != "reversing" {
		t.Fatalf("Stuck() = %v", stuck)
	}
	// A clean lifecycle reports none.
	if got := build(t, draft(nil)).Stuck(); len(got) != 0 {
		t.Errorf("nothing should be stuck, got %v", got)
	}
}

// A move nothing emits is still drawn — the code intends it — but it cannot happen, and a state
// whose only way out is unwired is stuck however many arrows leave it on paper.
func TestAnUnwiredMoveIsReportedAndDoesNotRescueAStuckState(t *testing.T) {
	p := build(t, draft(func(d *process.Draft) {
		d.Transitions[1].Unwired = true
		d.Transitions[2].Unwired = true
	}))

	if len(p.Unwired()) != 2 {
		t.Fatalf("Unwired() = %v", p.Unwired())
	}
	stuck := p.Stuck()
	if len(stuck) != 1 || stuck[0].Key != "validating" {
		t.Fatalf("validating has two ways out and nothing emits either, got %v", stuck)
	}
}

func TestFlowsAreListedOnceForTheLifecycleToLinkTo(t *testing.T) {
	p := build(t, draft(func(d *process.Draft) {
		d.Transitions[0].Flow = "create"
		d.Transitions[1].Flow = "settle"
		d.Transitions[2].Flow = "settle"
	}))

	flows := p.Flows()
	if len(flows) != 2 || flows[0] != "create" || flows[1] != "settle" {
		t.Fatalf("Flows() = %v", flows)
	}
}

func TestTerminalKindsAreTheEndings(t *testing.T) {
	for _, k := range []process.StateKind{process.KindSuccess, process.KindFailure} {
		if !k.Terminal() {
			t.Errorf("%s is an ending", k)
		}
	}
	for _, k := range []process.StateKind{process.KindInitial, process.KindActive, process.KindWaiting} {
		if k.Terminal() {
			t.Errorf("%s is not an ending", k)
		}
	}
}
