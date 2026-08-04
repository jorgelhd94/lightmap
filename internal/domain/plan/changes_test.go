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
		ID:       "p1",
		SourceID: "src-1",
		Title:    "Title",
		Summary:  "Summary",
		Steps: []Step{
			{ID: "s1", Title: "First", Rationale: "because", Risk: RiskLow},
			{ID: "s2", Title: "Second", Risk: RiskHigh, ParentIDs: []string{"s1"}},
		},
		Blocks: []Block{
			{ID: "b1", StepID: "s1", Type: BlockNote, Payload: json.RawMessage(`{"text":"one"}`)},
			{ID: "b2", StepID: "s1", Type: BlockRisk, Payload: json.RawMessage(`{"level":"low","text":"x"}`)},
			{ID: "b3", Type: BlockNote, Payload: json.RawMessage(`{"text":"plan level"}`)},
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

func TestCloneDoesNotShareStepOrBlockState(t *testing.T) {
	before := samplePlan()
	after := before.Clone()
	after.Steps[0].Title = "Rewritten"
	after.Steps[1].ParentIDs[0] = "sX"
	after.Blocks[0].Payload = json.RawMessage(`{"text":"two"}`)

	if before.Steps[0].Title != "First" || before.Steps[1].ParentIDs[0] != "s1" {
		t.Fatalf("clone shared step state: %+v", before.Steps)
	}
	if string(before.Blocks[0].Payload) != `{"text":"one"}` {
		t.Fatalf("clone shared block payload: %s", before.Blocks[0].Payload)
	}
}

func TestDiffReportsEditedStepFields(t *testing.T) {
	changes := diffOf(t, func(p *Plan) {
		p.Steps[0].Rationale = "different"
		p.Steps[0].Risk = RiskHigh
	})

	if len(changes) != 2 {
		t.Fatalf("expected two field changes, got %+v", changes)
	}
	for _, change := range changes {
		if change.Kind != ChangeStepEdited || change.StepID != "s1" || change.StepTitle != "First" {
			t.Fatalf("unexpected change: %+v", change)
		}
	}
	if changes[0].Field != "rationale" || changes[0].Before != "because" || changes[0].After != "different" {
		t.Fatalf("rationale change lost its values: %+v", changes[0])
	}
	if changes[1].Field != "risk" || changes[1].After != "high" {
		t.Fatalf("risk change lost its values: %+v", changes[1])
	}
}

func TestDiffReportsAddedAndRemovedSteps(t *testing.T) {
	added := onlyChange(t, diffOf(t, func(p *Plan) {
		p.Steps = append(p.Steps, Step{ID: "s3", Title: "Third", Risk: RiskLow})
	}))
	if added.Kind != ChangeStepAdded || added.StepID != "s3" {
		t.Fatalf("expected s3 added, got %+v", added)
	}

	removed := onlyChange(t, diffOf(t, func(p *Plan) {
		p.Steps = p.Steps[:1]
	}))
	if removed.Kind != ChangeStepRemoved || removed.StepID != "s2" {
		t.Fatalf("expected s2 removed, got %+v", removed)
	}
}

// The whole point of spliceStepBlocks: rewriting a step's blocks reuses their ids, so a single
// edit reads as one edit instead of the owner being removed and re-added wholesale.
func TestRewritingAStepKeepsItsBlockIDs(t *testing.T) {
	p := samplePlan()
	p.SourceID, p.Status = "src-1", StatusInReview
	before := p.Clone()

	rewritten := []BlockDraft{
		{Type: BlockNote, Payload: json.RawMessage(`{"text":"rewritten"}`)},
		{Type: BlockRisk, Payload: json.RawMessage(`{"level":"low","text":"x"}`)},
	}
	if _, err := p.UpdateStep("s1", StepPatch{Blocks: &rewritten}, func() string { return "must-not-mint" }, time.Unix(0, 0)); err != nil {
		t.Fatalf("UpdateStep: %v", err)
	}

	change := onlyChange(t, Diff(before, p, time.Unix(0, 0), fixedIDs()))
	if change.Kind != ChangeBlockEdited || change.BlockID != "b1" {
		t.Fatalf("expected b1 edited, got %+v", change)
	}
}

func TestDiffSeparatesPlanLevelBlocksFromStepBlocks(t *testing.T) {
	change := onlyChange(t, diffOf(t, func(p *Plan) {
		p.Blocks[2].Payload = json.RawMessage(`{"text":"changed"}`)
	}))

	if change.Kind != ChangeBlockEdited || change.StepID != "" {
		t.Fatalf("expected a plan-level block edit, got %+v", change)
	}
}

func TestDiffReportsAddedRemovedAndRetypedBlocks(t *testing.T) {
	added := onlyChange(t, diffOf(t, func(p *Plan) {
		p.Blocks = append(p.Blocks, Block{ID: "b4", StepID: "s2", Type: BlockNote, Payload: json.RawMessage(`{}`)})
	}))
	if added.Kind != ChangeBlockAdded || added.StepID != "s2" {
		t.Fatalf("expected an added block on s2, got %+v", added)
	}

	removed := onlyChange(t, diffOf(t, func(p *Plan) {
		p.Blocks = append(p.Blocks[:1], p.Blocks[2:]...)
	}))
	if removed.Kind != ChangeBlockRemoved || removed.BlockID != "b2" {
		t.Fatalf("expected b2 removed, got %+v", removed)
	}

	// A block that keeps its id keeps its comments, so a retype is one change, not a death and a birth.
	retyped := onlyChange(t, diffOf(t, func(p *Plan) {
		p.Blocks[1].Type = BlockCallout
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

func TestUpdateStepKeepsReplacedBlocksOnTheStep(t *testing.T) {
	p := samplePlan()
	p.Status = StatusInReview

	if _, err := p.UpdateStep("s1", StepPatch{
		Blocks: &[]BlockDraft{{Type: BlockNote, Payload: json.RawMessage(`{"text":"replacement"}`)}},
	}, fixedIDs(), time.Unix(0, 0)); err != nil {
		t.Fatalf("updating step: %v", err)
	}

	for _, block := range p.Blocks {
		if string(block.Payload) == `{"text":"replacement"}` && block.StepID != "s1" {
			t.Fatalf("a replaced block escaped to plan level: %+v", block)
		}
	}
	if len(p.Blocks) != 2 {
		t.Fatalf("expected the plan-level block plus one replacement, got %+v", p.Blocks)
	}
}
