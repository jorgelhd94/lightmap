package plan

import (
	"encoding/json"
	"strings"
	"testing"
)

func draftWith(mutate func(d *Draft)) *Draft {
	d := &Draft{
		ProjectID: "src-1",
		Title:     "Add idempotency to POST /payments",
		Blocks:    []BlockDraft{{Type: BlockNote, Payload: json.RawMessage(`{"text":"Store the key"}`)}},
	}
	mutate(d)
	return d
}

func TestASummaryLongerThanTheBudgetIsRejectedWithTheRemedy(t *testing.T) {
	err := draftWith(func(d *Draft) { d.Summary = strings.Repeat("a", MaxSummaryLn+1) }).Validate()
	if err == nil {
		t.Fatal("an over-budget summary must be rejected")
	}
	if !strings.Contains(err.Error(), "the blocks carry the rest") {
		t.Fatalf("the error must say what to do instead, got: %v", err)
	}
}

// The tightest prose budget in the product moved from the step title onto the heading, which is
// now the only thing that names a part of the document.
func TestAHeadingIsALabelNotASentence(t *testing.T) {
	long, _ := json.Marshal(map[string]any{"level": 2, "text": strings.Repeat("a", MaxHeadingLen+1)})
	err := draftWith(func(d *Draft) {
		d.Blocks = append(d.Blocks, BlockDraft{Type: BlockHeading, Payload: long})
	}).Validate()
	if err == nil || !strings.Contains(err.Error(), "not a sentence") {
		t.Fatalf("expected the heading budget to fire, got: %v", err)
	}
}

func TestProseBlocksAreBudgetedAndPointAtStructure(t *testing.T) {
	essay, _ := json.Marshal(map[string]string{"text": strings.Repeat("a", MaxProseLen+1)})

	for _, kind := range []BlockType{BlockNote, BlockQuote, BlockCallout} {
		payload := essay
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

// A callout is the one line they must not miss. At the note's budget it becomes a highlighted
// paragraph, which is the thing it exists to avoid, so its own budget is much tighter.
func TestACalloutIsALineNotAHighlightedParagraph(t *testing.T) {
	paragraph, _ := json.Marshal(map[string]string{"tone": "danger", "text": strings.Repeat("a", MaxCalloutLen+1)})
	if _, err := ValidateBlockPayload(BlockCallout, paragraph); err == nil {
		t.Fatal("a callout over its budget must be rejected")
	}

	line, _ := json.Marshal(map[string]string{"tone": "danger", "text": strings.Repeat("a", MaxCalloutLen)})
	if _, err := ValidateBlockPayload(BlockCallout, line); err != nil {
		t.Fatalf("a callout inside its budget must pass: %v", err)
	}

	// A note of the same length is fine: the note is where the paragraph belongs.
	note, _ := json.Marshal(map[string]string{"text": strings.Repeat("a", MaxCalloutLen+1)})
	if _, err := ValidateBlockPayload(BlockNote, note); err != nil {
		t.Fatalf("the same text as a note must pass: %v", err)
	}
}

// The context for a question lives in the blocks above it; the question is the decision itself.
func TestAQuestionIsTheDecisionNotItsContext(t *testing.T) {
	long, _ := json.Marshal(map[string]any{
		"questions": []map[string]any{{"q": strings.Repeat("a", MaxQuestionLen+1)}},
	})
	if _, err := ValidateBlockPayload(BlockOpenQuestion, long); err == nil {
		t.Fatal("a question over its budget must be rejected")
	}

	ok, _ := json.Marshal(map[string]any{
		"questions": []map[string]any{{"q": strings.Repeat("a", MaxQuestionLen)}},
	})
	if _, err := ValidateBlockPayload(BlockOpenQuestion, ok); err != nil {
		t.Fatalf("a question inside its budget must pass: %v", err)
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

// A budget counted in bytes is a different budget in every language, and plan prose is written in
// the reviewer's. "retención" costs 10 in Spanish and 9 in the error message that reports it.
func TestBudgetsCountCharactersNotBytes(t *testing.T) {
	accented := strings.Repeat("ó", MaxCalloutLen)
	callout, _ := json.Marshal(map[string]string{"tone": "info", "text": accented})
	if _, err := ValidateBlockPayload(BlockCallout, callout); err != nil {
		t.Fatalf("a callout of exactly the budget in accented prose must pass: %v", err)
	}

	heading, _ := json.Marshal(map[string]any{"level": 2, "text": strings.Repeat("ñ", MaxHeadingLen)})
	if _, err := ValidateBlockPayload(BlockHeading, heading); err != nil {
		t.Fatalf("a heading of exactly the budget in accented prose must pass: %v", err)
	}

	d := draftWith(func(d *Draft) {
		d.Title = strings.Repeat("á", MaxTitleLen)
		d.Summary = strings.Repeat("é", MaxSummaryLn)
	})
	if err := d.Validate(); err != nil {
		t.Fatalf("a title and summary of exactly the budget in accented prose must pass: %v", err)
	}
}

func TestAPlanInsideTheBudgetPasses(t *testing.T) {
	d := draftWith(func(d *Draft) {
		d.Summary = "The score arrives in the wrong currency. Send the converted amount instead."
		heading, _ := json.Marshal(map[string]any{"level": 2, "text": "The conversion"})
		d.Blocks = append(d.Blocks, BlockDraft{Type: BlockHeading, Payload: heading})
	})
	if err := d.Validate(); err != nil {
		t.Fatalf("a plan within budget must pass: %v", err)
	}
}
