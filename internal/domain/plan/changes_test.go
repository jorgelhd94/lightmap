package plan

import (
	"encoding/json"
	"testing"
	"time"
)

func fixedIDs() IDMinter {
	n := 0
	return func() string {
		n++
		return "c" + string(rune('0'+n))
	}
}

func samplePlan() *Plan {
	return &Plan{
		ID:        "p1",
		ProjectID: "src-1",
		Title:     "Title",
		Summary:   "Summary",
		Blocks: []Block{
			{ID: "b1", Type: BlockNote, Position: 0, Payload: json.RawMessage(`{"text":"one"}`)},
			{ID: "b2", Type: BlockCallout, Position: 1, Payload: json.RawMessage(`{"tone":"info","text":"x"}`)},
			{ID: "b3", Type: BlockNote, Position: 2, Payload: json.RawMessage(`{"text":"plan level"}`)},
		},
	}
}

func diffOf(t *testing.T, mutate func(p *Plan)) []Change {
	t.Helper()
	before := samplePlan()
	after := before.Clone()
	mutate(after)
	return Diff(before, after, time.Unix(0, 0), fixedIDs())
}

func onlyChange(t *testing.T, changes []Change) Change {
	t.Helper()
	if len(changes) != 1 {
		t.Fatalf("expected exactly one change, got %d: %+v", len(changes), changes)
	}
	return changes[0]
}

func TestDiffReportsNothingWhenNothingChanged(t *testing.T) {
	if changes := diffOf(t, func(*Plan) {}); len(changes) != 0 {
		t.Fatalf("expected no changes, got %+v", changes)
	}
}

func TestCloneDoesNotShareBlockState(t *testing.T) {
	before := samplePlan()
	after := before.Clone()
	after.Blocks[0].Payload = json.RawMessage(`{"text":"two"}`)

	if string(before.Blocks[0].Payload) != `{"text":"one"}` {
		t.Fatalf("clone shared block payload: %s", before.Blocks[0].Payload)
	}
}

func TestDiffReportsAddedRemovedAndRetypedBlocks(t *testing.T) {
	added := onlyChange(t, diffOf(t, func(p *Plan) {
		p.Blocks = append(p.Blocks, Block{ID: "b4", Type: BlockNote, Payload: json.RawMessage(`{"text":"new"}`)})
	}))
	if added.Kind != ChangeBlockAdded || added.BlockID != "b4" {
		t.Fatalf("expected b4 added, got %+v", added)
	}

	removed := onlyChange(t, diffOf(t, func(p *Plan) {
		p.Blocks = append(p.Blocks[:1], p.Blocks[2:]...)
	}))
	if removed.Kind != ChangeBlockRemoved || removed.BlockID != "b2" {
		t.Fatalf("expected b2 removed, got %+v", removed)
	}

	// A block that keeps its id keeps its comments, so a retype is one change, not a death and a birth.
	retyped := onlyChange(t, diffOf(t, func(p *Plan) {
		p.Blocks[1].Type = BlockQuote
	}))
	if retyped.Kind != ChangeBlockRetyped || retyped.BlockID != "b2" {
		t.Fatalf("expected b2 retyped, got %+v", retyped)
	}
}

func TestDiffReportsPlanTitleAndSummary(t *testing.T) {
	changes := diffOf(t, func(p *Plan) {
		p.Title = "New title"
		p.Summary = "New summary"
	})

	if len(changes) != 2 {
		t.Fatalf("expected title and summary changes, got %+v", changes)
	}
	if changes[0].Kind != ChangePlanEdited || changes[0].Field != "title" || changes[1].Field != "summary" {
		t.Fatalf("unexpected plan changes: %+v", changes)
	}
}
