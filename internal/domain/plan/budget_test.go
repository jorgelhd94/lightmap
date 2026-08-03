package plan

import (
	"encoding/json"
	"strings"
	"testing"
)

func draftWith(mutate func(d *Draft)) *Draft {
	d := &Draft{
		SourceID: "src-1",
		Title:    "Add idempotency to POST /payments",
		Steps:    []StepDraft{{ID: "s1", Title: "Store the key", Risk: RiskLow}},
	}
	mutate(d)
	return d
}

func TestASummaryLongerThanTheBudgetIsRejectedWithTheRemedy(t *testing.T) {
	err := draftWith(func(d *Draft) { d.Summary = strings.Repeat("a", MaxSummaryLn+1) }).Validate()
	if err == nil {
		t.Fatal("an over-budget summary must be rejected")
	}
	if !strings.Contains(err.Error(), "the steps carry the rest") {
		t.Fatalf("the error must say what to do instead, got: %v", err)
	}
}

func TestAStepTitleIsALabelNotASentence(t *testing.T) {
	err := draftWith(func(d *Draft) { d.Steps[0].Title = strings.Repeat("a", MaxStepTitleLen+1) }).Validate()
	if err == nil || !strings.Contains(err.Error(), "not a sentence") {
		t.Fatalf("expected the step title budget to fire, got: %v", err)
	}
}

func TestAnEssayInARationaleIsPushedIntoABlock(t *testing.T) {
	err := draftWith(func(d *Draft) { d.Steps[0].Rationale = strings.Repeat("a", MaxRationaleLen+1) }).Validate()
	if err == nil || !strings.Contains(err.Error(), "belongs in a block") {
		t.Fatalf("expected the rationale budget to fire, got: %v", err)
	}
}

func TestProseBlocksAreBudgetedAndPointAtStructure(t *testing.T) {
	essay, _ := json.Marshal(map[string]string{"text": strings.Repeat("a", MaxProseLen+1)})

	for _, kind := range []BlockType{BlockNote, BlockRisk, BlockCallout} {
		payload := essay
		if kind == BlockRisk {
			payload, _ = json.Marshal(map[string]string{"level": "low", "text": strings.Repeat("a", MaxProseLen+1)})
		}
		if kind == BlockCallout {
			payload, _ = json.Marshal(map[string]string{"tone": "info", "text": strings.Repeat("a", MaxProseLen+1)})
		}

		_, err := ValidateBlockPayload(kind, payload)
		if err == nil {
			t.Fatalf("%s: an over-budget block must be rejected", kind)
		}
		if !strings.Contains(err.Error(), "which are not capped") {
			t.Fatalf("%s: the error must name the escape hatch, got: %v", kind, err)
		}
	}
}

// The budget has to push prose towards structure, so structure itself cannot be budgeted.
func TestStructuredBlocksAreNotBudgeted(t *testing.T) {
	long := strings.Repeat("x := 1\n", 200)

	code, _ := json.Marshal(map[string]any{"language": "go", "content": long})
	if _, err := ValidateBlockPayload(BlockCode, code); err != nil {
		t.Fatalf("a long code block must be accepted: %v", err)
	}

	diff, _ := json.Marshal(map[string]any{"filename": "main.go", "patch": long})
	if _, err := ValidateBlockPayload(BlockDiff, diff); err != nil {
		t.Fatalf("a long diff must be accepted: %v", err)
	}

	diagram, _ := json.Marshal(map[string]any{"kind": "mermaid", "source": "flowchart TD\n" + strings.Repeat("  A --> B\n", 300)})
	if _, err := ValidateBlockPayload(BlockDiagram, diagram); err != nil {
		t.Fatalf("a long diagram must be accepted: %v", err)
	}
}

func TestAPlanInsideTheBudgetPasses(t *testing.T) {
	d := draftWith(func(d *Draft) {
		d.Summary = "SEON scores in the wrong currency. Send the converted amount instead."
		d.Steps[0].Rationale = "The rule reads amount_in_eur, which SEON derives from a currency list we do not use."
	})
	if err := d.Validate(); err != nil {
		t.Fatalf("a plan within budget must pass: %v", err)
	}
}
