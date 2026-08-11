package asynqscan_test

import (
	"testing"

	"github.com/jorgelhd94/lightmap/internal/domain/tasks"
	"github.com/jorgelhd94/lightmap/internal/infra/asynqscan"
)

func scanFixture(t *testing.T) tasks.Registry {
	t.Helper()
	r, err := asynqscan.Scan([]string{"testdata/queue"})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	return r
}

func task(t *testing.T, r tasks.Registry, name string) tasks.Task {
	t.Helper()
	for _, candidate := range r.Tasks {
		if candidate.Name() == name {
			return candidate
		}
	}
	t.Fatalf("no task %q in %d found", name, len(r.Tasks))
	return tasks.Task{}
}

// The join is the whole point: neither side calls the other, and the constant is the only thing
// they share. A call graph reaches the enqueue and stops.
func TestTheTwoHalvesOfTheQueueAreJoinedByTheirType(t *testing.T) {
	r := scanFixture(t)

	payin := task(t, r, "ledger:fund:received")
	if payin.Handler != "p.HandlePayinReceived" {
		t.Errorf("handler = %q", payin.Handler)
	}
	if payin.HandlerAt.File != "worker.go" || payin.HandlerAt.Line == 0 {
		t.Errorf("the handler must be citable, got %s", payin.HandlerAt)
	}
}

// How many paths a payin can take is the question, so every place that creates the work counts.
func TestEveryPlaceThatCreatesTheWorkIsListed(t *testing.T) {
	payin := task(t, scanFixture(t), "ledger:fund:received")

	if len(payin.Producers) != 2 {
		t.Fatalf("producers = %v, want the enqueue and the retry", payin.Producers)
	}
	funcs := []string{payin.Producers[0].Func, payin.Producers[1].Func}
	for _, want := range []string{"EnqueuePayinReceived", "RetryPayinReceived"} {
		if funcs[0] != want && funcs[1] != want {
			t.Errorf("missing producer %q, got %v", want, funcs)
		}
	}
}

// Work that is created and never run: nothing fails, nothing logs, and the request that queued it
// returns successfully. It is the reason to read this list at all.
func TestWorkNobodyRunsIsReported(t *testing.T) {
	dropped := scanFixture(t).Dropped()

	if len(dropped) != 1 || dropped[0].Name() != "ledger:audit:trail" {
		t.Fatalf("dropped = %v, want only the audit trail", names(dropped))
	}
	if !dropped[0].Produced() || dropped[0].Handled() {
		t.Error("dropped means created and not run")
	}
}

func TestAHandlerNobodyFeedsIsReported(t *testing.T) {
	unreachable := scanFixture(t).Unreachable()

	if len(unreachable) != 1 || unreachable[0].Name() != "ledger:legacy:sweep" {
		t.Fatalf("unreachable = %v, want only the legacy sweep", names(unreachable))
	}
}

func TestTheRegistryIsCounted(t *testing.T) {
	c := scanFixture(t).Counts()
	if c.Total != 4 || c.Handled != 3 || c.Dropped != 1 || c.Unreachable != 1 {
		t.Fatalf("counts = %+v", c)
	}
	if c.Producers != 4 {
		t.Errorf("producers = %d, want 4", c.Producers)
	}
}

// A constant resolves to the string the queue actually carries, which is what a reader recognises
// in a dashboard and what the two halves are matched on.
func TestATypeReadsAsTheValueTheQueueCarries(t *testing.T) {
	for _, tk := range scanFixture(t).Tasks {
		if tk.Value == "" {
			t.Errorf("%s did not resolve to its literal", tk.Type)
		}
	}
}

func names(list []tasks.Task) []string {
	out := make([]string, 0, len(list))
	for _, t := range list {
		out = append(out, t.Name())
	}
	return out
}
