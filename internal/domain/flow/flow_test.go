package flow_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/flow"
)

func node(key string, kind flow.Kind, label string) flow.Node {
	return flow.Node{Key: key, Kind: kind, Label: label, File: "handler.go", Symbol: "Create", Line: 12}
}

func draft(mutate func(d *flow.Draft)) flow.Draft {
	d := flow.Draft{
		ProjectID: "prj-1",
		Name:      "bank payout",
		Entry:     "POST /account/bank-payouts",
		Gaps:      "El interior de validateAndGetBankPayoutSetup.",
		Nodes: []flow.Node{
			node("r", flow.KindEntry, "POST /bank-payouts"),
			node("h", flow.KindStep, "CreateBankPayout"),
		},
		Edges: []flow.Edge{{From: "r", To: "h"}},
	}
	if mutate != nil {
		mutate(&d)
	}
	return d
}

func build(t *testing.T, d flow.Draft) *flow.Flow {
	t.Helper()
	seq := 0
	f, err := flow.New(d, "f-1", func() string { seq++; return fmt.Sprintf("n-%d", seq) }, time.Now())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return f
}

func refuses(t *testing.T, d flow.Draft, field string) {
	t.Helper()
	_, err := flow.New(d, "f-1", func() string { return "n" }, time.Now())
	if err == nil {
		t.Fatalf("expected %s to be refused", field)
	}
	if !strings.Contains(err.Error(), field) {
		t.Fatalf("expected the error to name %s, got: %v", field, err)
	}
}

// The rule the whole model rests on. A box a reader cannot jump to may have been invented, and one
// invented box costs the document all of its credit — so the domain refuses it rather than a
// prompt asking for it, which a model follows unreliably.
func TestANodeWithoutACitationIsRefused(t *testing.T) {
	refuses(t, draft(func(d *flow.Draft) { d.Nodes[1].File = "" }), "nodes[1].file")
	refuses(t, draft(func(d *flow.Draft) { d.Nodes[1].Line = 0 }), "nodes[1].line")
}

// A trace claiming no gaps is claiming to have read every branch of every function it passed.
func TestATraceMustSayWhatItDidNotFollow(t *testing.T) {
	refuses(t, draft(func(d *flow.Draft) { d.Gaps = "  " }), "gaps")
}

func TestEdgesAreRewrittenFromKeysOntoIDs(t *testing.T) {
	f := build(t, draft(nil))

	if len(f.Edges) != 1 {
		t.Fatalf("edges = %d", len(f.Edges))
	}
	from, ok := f.Node(f.Edges[0].From)
	if !ok || from.Kind != flow.KindEntry {
		t.Fatalf("the edge does not point at the entry node: %+v", f.Edges[0])
	}
	if f.Edges[0].Kind != flow.EdgeCall {
		t.Errorf("an edge with no kind is a call, got %q", f.Edges[0].Kind)
	}
}

func TestAnEdgeToANodeThatIsNotThereIsRefused(t *testing.T) {
	refuses(t, draft(func(d *flow.Draft) { d.Edges[0].To = "nope" }), "edges[0].to")
}

func TestARepeatedKeyIsRefusedBecauseEdgesWouldBeAmbiguous(t *testing.T) {
	refuses(t, draft(func(d *flow.Draft) { d.Nodes[1].Key = "r" }), "nodes[1].key")
}

func TestAQueueHopIsItsOwnKindOfEdge(t *testing.T) {
	f := build(t, draft(func(d *flow.Draft) {
		d.Nodes = append(d.Nodes, node("w", flow.KindEnqueue, "antifraud:order-validation"))
		d.Edges = append(d.Edges, flow.Edge{From: "h", To: "w", Kind: flow.EdgeQueue})
	}))

	var queued int
	for _, e := range f.Edges {
		if e.Kind == flow.EdgeQueue {
			queued++
		}
	}
	if queued != 1 {
		t.Errorf("nothing calls across a queue, so the hop cannot be drawn as a call")
	}
}

// A flow that crosses two services is the common case once a queue is involved, and the canvas
// has to be able to say which side of it a node is on.
func TestAFlowReportsTheServicesItCrossesInOrder(t *testing.T) {
	f := build(t, draft(func(d *flow.Draft) {
		d.Nodes[0].Service = "ledger"
		d.Nodes[1].Service = "ledger"
		d.Nodes = append(d.Nodes, flow.Node{
			Key: "w", Kind: flow.KindStep, Label: "PerformFiatTransfer",
			File: "worker.go", Line: 3, Service: "payout-gw",
		})
		d.Edges = append(d.Edges, flow.Edge{From: "h", To: "w", Kind: flow.EdgeQueue})
	}))

	crosses := f.Crosses()
	if len(crosses) != 2 || crosses[0] != "ledger" || crosses[1] != "payout-gw" {
		t.Fatalf("Crosses() = %v", crosses)
	}
}

// The files are what a refresh compares against a git diff, so each one is listed once.
func TestFilesAreListedOnceForTheRefreshToCheck(t *testing.T) {
	f := build(t, draft(func(d *flow.Draft) {
		d.Nodes[1].File = "service.go"
		d.Nodes = append(d.Nodes, node("x", flow.KindExit, "201"))
	}))

	files := f.Files()
	if len(files) != 2 {
		t.Fatalf("Files() = %v, want handler.go and service.go once each", files)
	}
}

func TestALabelIsALabelNotASentence(t *testing.T) {
	refuses(t, draft(func(d *flow.Draft) {
		d.Nodes[0].Label = strings.Repeat("a", flow.MaxLabelLen+1)
	}), "nodes[0].label")
}

func TestAnUnknownKindIsRefused(t *testing.T) {
	refuses(t, draft(func(d *flow.Draft) { d.Nodes[0].Kind = "sidebar" }), "nodes[0].kind")
}
