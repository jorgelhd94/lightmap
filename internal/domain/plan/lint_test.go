package plan

import (
	"encoding/json"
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
