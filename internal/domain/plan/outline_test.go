package plan

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func documented(blocks ...Block) *Plan {
	p := samplePlan()
	p.Blocks = blocks
	return p
}

func heading(id string, level int, text string) Block {
	return Block{
		ID:      id,
		Type:    BlockHeading,
		Payload: json.RawMessage(fmt.Sprintf(`{"level":%d,"text":%q}`, level, text)),
	}
}

func noteBlock(id, text string) Block {
	return Block{ID: id, Type: BlockNote, Payload: json.RawMessage(fmt.Sprintf(`{"text":%q}`, text))}
}

// One line per section, indented by depth — the shape a reviewer would see as an outline.
func render(sections []Section, depth int) []string {
	var out []string
	for _, s := range sections {
		title := s.Title()
		if s.Heading == nil {
			title = "(preamble)"
		}
		ids := make([]string, 0, len(s.Blocks))
		for _, b := range s.Blocks {
			ids = append(ids, b.ID)
		}
		out = append(out, fmt.Sprintf("%s%s[%s]", strings.Repeat("  ", depth), title, strings.Join(ids, " ")))
		out = append(out, render(s.Subsections, depth+1)...)
	}
	return out
}

func TestASubsectionDoesNotEndItsParent(t *testing.T) {
	p := documented(
		heading("h1", 2, "Context"),
		noteBlock("n1", "why"),
		heading("h2", 2, "The change"),
		noteBlock("n2", "shared"),
		heading("h3", 3, "The limiter"),
		noteBlock("n3", "detail"),
		heading("h4", 3, "Where it mounts"),
		noteBlock("n4", "more detail"),
		heading("h5", 2, "Open questions"),
		noteBlock("n5", "one"),
	)

	got := strings.Join(render(p.Outline(), 0), "\n")
	want := strings.Join([]string{
		"Context[n1]",
		"The change[n2]",
		"  The limiter[n3]",
		"  Where it mounts[n4]",
		"Open questions[n5]",
	}, "\n")
	if got != want {
		t.Errorf("outline =\n%s\nwant\n%s", got, want)
	}
}

// A plan that names nothing is still a document, and a preamble is not a section with no title.
func TestBlocksBeforeTheFirstHeadingAreThePreamble(t *testing.T) {
	p := documented(
		noteBlock("n1", "straight to the point"),
		heading("h1", 2, "Detail"),
		noteBlock("n2", "under it"),
	)

	sections := p.Outline()
	if len(sections) != 2 {
		t.Fatalf("sections = %d, want a preamble and one heading", len(sections))
	}
	if sections[0].Heading != nil || sections[0].Title() != "" {
		t.Errorf("the preamble must have no heading, got %+v", sections[0])
	}
	if len(sections[0].Blocks) != 1 || sections[0].Blocks[0].ID != "n1" {
		t.Errorf("preamble blocks = %+v, want n1", sections[0].Blocks)
	}
}

func TestAPlanWithNoHeadingsIsOneUnnamedSection(t *testing.T) {
	p := documented(noteBlock("n1", "one"), noteBlock("n2", "two"))

	sections := p.Outline()
	if len(sections) != 1 || sections[0].Heading != nil || len(sections[0].Blocks) != 2 {
		t.Fatalf("outline = %+v, want a single preamble holding both blocks", sections)
	}
}

// A heading that opens with a deeper level than its neighbours must not swallow what follows it.
func TestASubsectionEndsAtTheNextSectionOfEitherLevel(t *testing.T) {
	p := documented(
		heading("h1", 3, "Deep first"),
		noteBlock("n1", "under the deep one"),
		heading("h2", 2, "Shallower after it"),
		noteBlock("n2", "under the shallow one"),
	)

	got := strings.Join(render(p.Outline(), 0), "\n")
	want := "Deep first[n1]\nShallower after it[n2]"
	if got != want {
		t.Errorf("outline =\n%s\nwant\n%s", got, want)
	}
}

func TestSectionOfLocatesABlockAndTheHeadingThatNamesIt(t *testing.T) {
	p := documented(
		heading("h1", 2, "The change"),
		noteBlock("n1", "shared"),
		heading("h2", 3, "The limiter"),
		noteBlock("n2", "detail"),
	)

	cases := map[string]string{
		"n1": "The change",
		"n2": "The limiter",
		// A comment on a heading is about the section it opens, not the one above it.
		"h2": "The limiter",
	}
	for id, want := range cases {
		section, ok := p.SectionOf(id)
		if !ok {
			t.Errorf("%s: not found in any section", id)
			continue
		}
		if section.Title() != want {
			t.Errorf("%s is under %q, want %q", id, section.Title(), want)
		}
	}

	if _, ok := p.SectionOf("nope"); ok {
		t.Error("a block the plan does not have must not resolve to a section")
	}
}
