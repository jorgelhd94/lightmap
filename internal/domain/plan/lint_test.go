package plan

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func planOf(t *testing.T, blocks ...Block) *Plan {
	t.Helper()
	return &Plan{ID: "p1", ProjectID: "prj-1", Title: "T", Status: StatusDraft, Blocks: blocks}
}

func rules(warnings []Warning) []string {
	out := make([]string, 0, len(warnings))
	for _, w := range warnings {
		out = append(out, w.Rule)
	}
	return out
}

func contains(values []string, want string) bool { return slices.Contains(values, want) }

func TestLintIsQuietOnAPlanThatReadsWell(t *testing.T) {
	p := planOf(t,
		blockOf(t, "b1", BlockHeading, `{"level":2,"text":"The keys table"}`),
		blockOf(t, "b2", BlockNote, `{"text":"A unique index is enough. No new table."}`),
		blockOf(t, "b3", BlockCallout, `{"tone":"danger","text":"A wrong key comparison turns a retry into a second charge."}`),
	)
	if got := p.Lint(); len(got) != 0 {
		t.Fatalf("expected no warnings, got %v", got)
	}
}

func TestLintFlagsASentenceTooLongToTakeInWhole(t *testing.T) {
	long := strings.Repeat("palabra ", MaxReadableSentence+2)
	payload, _ := json.Marshal(map[string]string{"text": long + "."})
	p := planOf(t, Block{ID: "b1", Type: BlockNote, Payload: payload})

	got := p.Lint()
	if len(got) != 1 || got[0].Rule != "long_sentence" {
		t.Fatalf("expected one long_sentence warning, got %v", got)
	}
	if got[0].BlockID != "b1" {
		t.Errorf("the warning must name the block so a fix is one call, got %q", got[0].BlockID)
	}
}

// Precise prose is full of long identifiers; counting their parts would flag exactly the plans
// that name real symbols, which is the opposite of what this is for.
func TestLintCountsInlineCodeAsOneWord(t *testing.T) {
	text := "El campo `AccountTransaction.OrderLegID` es `not null` y una retencion no tiene order leg."
	payload, _ := json.Marshal(map[string]string{"text": text})
	if got := planOf(t, Block{ID: "b1", Type: BlockNote, Payload: payload}).Lint(); len(got) != 0 {
		t.Fatalf("expected no warning for prose with identifiers, got %v", got)
	}
}

func TestLintFlagsDangerInflation(t *testing.T) {
	danger := func(id string) Block {
		return blockOf(t, id, BlockCallout, `{"tone":"danger","text":"Esto pierde dinero."}`)
	}
	p := planOf(t, danger("b1"), danger("b2"), danger("b3"))

	got := p.Lint()
	if len(got) != 1 || got[0].Rule != "danger_inflation" {
		t.Fatalf("expected danger_inflation, got %v", got)
	}
	for _, id := range []string{"b1", "b2", "b3"} {
		if !strings.Contains(got[0].Message, id) {
			t.Errorf("the warning must list every danger so one can be demoted; missing %s", id)
		}
	}

	// Two is the working maximum, not an accident.
	if got := planOf(t, danger("b1"), danger("b2")).Lint(); len(got) != 0 {
		t.Fatalf("two dangers must pass, got %v", got)
	}
}

func TestLintFlagsAParagraphWithTooManySentences(t *testing.T) {
	dense, _ := json.Marshal(map[string]string{
		"text": strings.Repeat("Una frase corta. ", MaxParagraphSentences+1),
	})
	got := planOf(t, Block{ID: "b1", Type: BlockNote, Payload: dense}).Lint()
	if len(got) != 1 || got[0].Rule != "dense_paragraph" {
		t.Fatalf("expected dense_paragraph, got %v", got)
	}

	ok, _ := json.Marshal(map[string]string{
		"text": strings.Repeat("Una frase corta. ", MaxParagraphSentences),
	})
	if got := planOf(t, Block{ID: "b1", Type: BlockNote, Payload: ok}).Lint(); len(got) != 0 {
		t.Fatalf("a paragraph at the limit must pass, got %v", got)
	}
}

// A bullet is one thing. Two sentences in one means the second belongs to its own item, or to a
// note beside the list — which is also what keeps a comment anchored to what it answers.
func TestLintFlagsAListItemCarryingTwoSentences(t *testing.T) {
	two, _ := json.Marshal(map[string]string{"text": "Sube el timeout a 30s. El proveedor tarda 12s."})
	got := planOf(t, Block{ID: "b1", Type: BlockListItem, Payload: two}).Lint()
	if len(got) != 1 || got[0].Rule != "compound_item" {
		t.Fatalf("expected compound_item, got %v", got)
	}

	one, _ := json.Marshal(map[string]string{"text": "Sube el timeout a 30s porque el proveedor tarda 12s."})
	if got := planOf(t, Block{ID: "b1", Type: BlockListItem, Payload: one}).Lint(); len(got) != 0 {
		t.Fatalf("one sentence must pass, got %v", got)
	}
}

// Same argument as danger_inflation one level down: emphasis in every block emphasises nothing.
func TestLintFlagsEmphasisInEveryBlock(t *testing.T) {
	bold := func(id string) Block {
		return blockOf(t, id, BlockNote, `{"text":"El saldo **no cambia** al congelar."}`)
	}
	plain := func(id string) Block {
		return blockOf(t, id, BlockNote, `{"text":"El saldo no cambia al congelar."}`)
	}

	got := planOf(t, bold("b1"), bold("b2"), bold("b3"), plain("b4")).Lint()
	if !contains(rules(got), "emphasis_inflation") {
		t.Fatalf("expected emphasis_inflation, got %v", got)
	}

	half := planOf(t, bold("b1"), bold("b2"), plain("b3"), plain("b4"))
	if contains(rules(half.Lint()), "emphasis_inflation") {
		t.Fatalf("half the blocks bolded must pass, got %v", half.Lint())
	}

	// Too few blocks to have a habit yet; a two-block plan bolding both says nothing.
	if got := planOf(t, bold("b1"), bold("b2")).Lint(); contains(rules(got), "emphasis_inflation") {
		t.Fatalf("a plan below the sample must pass, got %v", got)
	}
}

func TestLintFlagsTwoEmphasisedRunsInOneBlock(t *testing.T) {
	twice, _ := json.Marshal(map[string]string{"text": "El saldo **no cambia** y la cuenta **sigue viva**."})
	got := planOf(t, Block{ID: "b1", Type: BlockNote, Payload: twice}).Lint()
	if len(got) != 1 || got[0].Rule != "emphasis_inflation" || got[0].BlockID != "b1" {
		t.Fatalf("expected emphasis_inflation naming b1, got %v", got)
	}
}

// Bold inside a fence is the author quoting code, not shouting.
func TestLintIgnoresAsterisksInsideInlineCode(t *testing.T) {
	code, _ := json.Marshal(map[string]string{"text": "Usa `a **b** c` y `d **e** f` sin enfasis."})
	if got := planOf(t, Block{ID: "b1", Type: BlockNote, Payload: code}).Lint(); len(got) != 0 {
		t.Fatalf("inline code must not count as emphasis, got %v", got)
	}
}

func TestLintFlagsAWallOfProseAndAStructuredBlockBreaksIt(t *testing.T) {
	note := func(id string) Block { return blockOf(t, id, BlockNote, `{"text":"Un parrafo."}`) }

	if got := planOf(t, note("b1"), note("b2"), note("b3"), note("b4")).Lint(); len(rules(got)) != 1 || got[0].Rule != "prose_run" {
		t.Fatalf("expected prose_run on the fourth, got %v", got)
	}

	broken := planOf(t,
		note("b1"), note("b2"), note("b3"),
		blockOf(t, "b4", BlockDiagram, `{"kind":"mermaid","source":"flowchart TD\n  A --> B"}`),
		note("b5"), note("b6"),
	)
	if got := broken.Lint(); len(got) != 0 {
		t.Fatalf("a structured block must reset the run, got %v", got)
	}
}
