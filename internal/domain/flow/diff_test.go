package flow_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/flow"
	"github.com/jorgelhd94/lightmap/internal/domain/trace"
)

func rebuild(t *testing.T, d flow.Draft, id string) *flow.Flow {
	t.Helper()
	seq := 0
	// A fresh minter every time, exactly as a re-trace gets: the ids are ours and never survive.
	f, err := flow.New(d, id, func() string { seq++; return fmt.Sprintf("%s-n%d", id, seq) }, time.Now())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return f
}

func diff(t *testing.T, before, after flow.Draft) []trace.Change {
	t.Helper()
	seq := 0
	return flow.Diff(
		rebuild(t, before, "old"), rebuild(t, after, "new"),
		time.Now(), func() string { seq++; return fmt.Sprintf("c-%d", seq) },
	)
}

func kinds(changes []trace.Change) map[trace.Kind]int {
	out := map[trace.Kind]int{}
	for _, c := range changes {
		out[c.Kind]++
	}
	return out
}

// The ids are re-minted on every recording, so matching by them would report a whole flow as
// removed and added again. The key its author chose is what makes a node the same node.
func TestARetraceThatChangedNothingReportsNothing(t *testing.T) {
	if got := diff(t, draft(nil), draft(nil)); len(got) != 0 {
		t.Fatalf("expected no changes, got %v", got)
	}
}

func TestAStepThatDisappearedIsReported(t *testing.T) {
	after := draft(func(d *flow.Draft) {
		d.Nodes = d.Nodes[:1]
		d.Edges = nil
	})

	got := diff(t, draft(nil), after)
	counts := kinds(got)
	if counts[trace.Removed] != 1 || counts[trace.Unlinked] != 1 {
		t.Fatalf("a removed node takes its edge with it, got %v", got)
	}
	if got[0].Label == "" {
		t.Error("a removal has to name what is gone; the node is not there to look up")
	}
}

func TestAStepThatChangedKindIsReportedAsRetypedNotReplaced(t *testing.T) {
	after := draft(func(d *flow.Draft) { d.Nodes[1].Kind = flow.KindEnqueue })

	got := diff(t, draft(nil), after)
	if counts := kinds(got); counts[trace.Retyped] != 1 || counts[trace.Added] != 0 {
		t.Fatalf("the same step doing something else is one change, got %v", got)
	}
}

// A re-trace of a busy file moves every citation in it, and a list where that outnumbers the real
// changes is one nobody finishes.
func TestACitationThatMovedIsNotStructural(t *testing.T) {
	after := draft(func(d *flow.Draft) { d.Nodes[1].Line = 412 })

	got := diff(t, draft(nil), after)
	if len(got) != 1 || got[0].Kind != trace.Moved {
		t.Fatalf("expected one moved citation, got %v", got)
	}
	if got[0].Structural() {
		t.Error("a line that shifted is not a change to the flow")
	}
	if len(trace.Notable(got)) != 0 {
		t.Error("Notable keeps what is worth putting in front of someone")
	}
}

func TestANewBranchIsReported(t *testing.T) {
	after := draft(func(d *flow.Draft) {
		d.Nodes = append(d.Nodes, node("e", flow.KindExit, "422 rechazado"))
		d.Edges = append(d.Edges, flow.Edge{From: "h", To: "e", Label: "sin saldo"})
	})

	got := diff(t, draft(nil), after)
	if counts := kinds(got); counts[trace.Added] != 1 || counts[trace.Linked] != 1 {
		t.Fatalf("a new branch is a node and the edge into it, got %v", got)
	}
	if len(trace.Notable(got)) != 2 {
		t.Errorf("both are structural, got %v", trace.Notable(got))
	}
}

// The one that matters most for a flow: work that used to be handed to a queue and now is not.
func TestAQueueHopThatDisappearedIsReported(t *testing.T) {
	before := draft(func(d *flow.Draft) {
		d.Nodes = append(d.Nodes, node("q", flow.KindEnqueue, "antifraud:order-validation"))
		d.Edges = append(d.Edges, flow.Edge{From: "h", To: "q", Kind: flow.EdgeQueue})
	})

	got := diff(t, before, draft(nil))
	counts := kinds(got)
	if counts[trace.Removed] != 1 || counts[trace.Unlinked] != 1 {
		t.Fatalf("the enqueue and its hop both went, got %v", got)
	}
}
