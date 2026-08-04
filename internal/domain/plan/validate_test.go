package plan

import (
	"encoding/json"
	"errors"
	"testing"
)

func draftFromDoc() Draft {
	return Draft{
		SourceID: "src-1",
		Title:    "Add idempotency to POST /payments",
		Steps: []StepDraft{
			{ID: "s1", Title: "idempotency_keys table", Risk: RiskLow, Refs: []string{"internal/storage/schema.go"}},
			{ID: "s2", ParentIDs: []string{"s1"}, Title: "Idempotency middleware", Risk: RiskMedium, Refs: []string{"internal/http/middleware.go"}},
		},
		Blocks: []BlockDraft{
			{StepID: "s2", Type: BlockOpenQuestion, Payload: json.RawMessage(`{"q":"Key TTL: 24h or configurable per client?"}`)},
			{StepID: "s2", Type: BlockFlowRef, Payload: json.RawMessage(`{"entry":"POST /payments","depth":3}`)},
		},
	}
}

func TestDraftFromDesignDocIsAccepted(t *testing.T) {
	d := draftFromDoc()
	if err := d.Validate(); err != nil {
		t.Fatalf("expected the design-doc example to validate, got %v", err)
	}
}

// Document order is the order now, so a child declared above its parent is a real error rather
// than something a topological sort quietly repaired behind the author's back.
func TestStepsMustBeDeclaredParentsBeforeChildren(t *testing.T) {
	d := draftFromDoc()
	d.Steps = []StepDraft{
		{ID: "s2", ParentIDs: []string{"s1"}, Title: "Idempotency middleware", Risk: RiskMedium},
		{ID: "s1", Title: "idempotency_keys table", Risk: RiskLow},
	}
	if err := d.Validate(); err == nil {
		t.Fatal("expected a child declared above its parent to be rejected")
	}

	d.Steps[0], d.Steps[1] = d.Steps[1], d.Steps[0]
	if err := d.Validate(); err != nil {
		t.Fatalf("parents before children must validate, got %v", err)
	}
}

func TestDraftRequiresTitleAndSource(t *testing.T) {
	d := draftFromDoc()
	d.Title = "  "
	if err := d.Validate(); err == nil {
		t.Error("expected a blank title to be rejected")
	}

	d = draftFromDoc()
	d.SourceID = ""
	if err := d.Validate(); err == nil {
		t.Error("expected a missing source to be rejected")
	}
}

func TestDraftRequiresAtLeastOneStep(t *testing.T) {
	d := draftFromDoc()
	d.Steps = nil
	if err := d.Validate(); err == nil {
		t.Fatal("expected a plan with no steps to be rejected")
	}
}

func TestSingleStepPlanIsAllowed(t *testing.T) {
	d := Draft{
		SourceID: "src-1",
		Title:    "Bump the timeout",
		Steps:    []StepDraft{{ID: "s1", Title: "Raise ctx timeout to 30s", Risk: RiskLow}},
	}
	if err := d.Validate(); err != nil {
		t.Fatalf("single-step plans must be allowed, got %v", err)
	}
}

func TestDuplicateStepIDsAreRejected(t *testing.T) {
	d := draftFromDoc()
	d.Steps[1].ID = "s1"
	if err := d.Validate(); err == nil {
		t.Fatal("expected duplicate step ids to be rejected")
	}
}

func TestUnknownParentIsRejected(t *testing.T) {
	d := draftFromDoc()
	d.Steps[1].ParentIDs = []string{"s404"}
	if err := d.Validate(); err == nil {
		t.Fatal("expected an unknown parent to be rejected")
	}
}

func TestCyclesAreRejected(t *testing.T) {
	d := draftFromDoc()
	d.Steps[0].ParentIDs = []string{"s2"}

	err := d.Validate()
	if err == nil {
		t.Fatal("expected a cycle to be rejected")
	}
	if !errors.Is(err, ErrCycle) {
		t.Fatalf("expected ErrCycle, got %v", err)
	}
}

func TestSelfParentIsRejected(t *testing.T) {
	d := draftFromDoc()
	d.Steps[0].ParentIDs = []string{"s1"}
	if err := d.Validate(); err == nil {
		t.Fatal("expected a self-referencing step to be rejected")
	}
}

func TestBlockAnchoredToUnknownStepIsRejected(t *testing.T) {
	d := draftFromDoc()
	d.Blocks[0].StepID = "s404"
	if err := d.Validate(); err == nil {
		t.Fatal("expected a block anchored to an unknown step to be rejected")
	}
}

func TestPlanLevelBlockNeedsNoStep(t *testing.T) {
	d := draftFromDoc()
	d.Blocks = append(d.Blocks, BlockDraft{Type: BlockNote, Payload: json.RawMessage(`{"text":"Rollout behind a flag"}`)})
	if err := d.Validate(); err != nil {
		t.Fatalf("plan-level blocks must be allowed, got %v", err)
	}
}

func TestInvalidBlockPayloadFailsTheWholeDraft(t *testing.T) {
	d := draftFromDoc()
	d.Blocks[0].Payload = json.RawMessage(`{}`)
	if err := d.Validate(); err == nil {
		t.Fatal("expected an invalid block payload to fail the draft")
	}
}

func TestUnknownRiskIsRejectedAndEmptyRiskDefaultsToLow(t *testing.T) {
	d := draftFromDoc()
	d.Steps[0].Risk = "spicy"
	if err := d.Validate(); err == nil {
		t.Fatal("expected an unknown risk to be rejected")
	}

	d = draftFromDoc()
	d.Steps[0].Risk = ""
	if err := d.Validate(); err != nil {
		t.Fatalf("empty risk should default, got %v", err)
	}
	if d.Steps[0].Risk != RiskLow {
		t.Fatalf("expected risk to default to low, got %q", d.Steps[0].Risk)
	}
}

func TestValidateNormalizesInPlace(t *testing.T) {
	d := draftFromDoc()
	d.Title = "  Add idempotency  "
	d.Blocks[1].Payload = json.RawMessage(`{"entry":"POST /payments"}`)

	if err := d.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.Title != "Add idempotency" {
		t.Errorf("title not trimmed: %q", d.Title)
	}

	var flow map[string]any
	if err := json.Unmarshal(d.Blocks[1].Payload, &flow); err != nil {
		t.Fatalf("payload not normalized: %v", err)
	}
	if flow["depth"] != float64(DefaultFlowDepth) {
		t.Errorf("depth not defaulted: %#v", flow["depth"])
	}
}

func TestTooManyStepsIsRejected(t *testing.T) {
	d := Draft{SourceID: "src-1", Title: "Huge"}
	for i := 0; i <= MaxSteps; i++ {
		d.Steps = append(d.Steps, StepDraft{ID: string(rune('a'+i%26)) + string(rune('0'+i/26)), Title: "x", Risk: RiskLow})
	}
	if err := d.Validate(); err == nil {
		t.Fatal("expected an oversized plan to be rejected")
	}
}
