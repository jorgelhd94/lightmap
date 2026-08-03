package plan

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Document is a plan read back out of its markdown form.
type Document struct {
	PlanID   string
	Title    string
	Summary  string
	Language string
	Steps    []StepDraft
	Blocks   []BlockDraft
}

const anchorPrefix = "<!-- lightmap "

// ParseMarkdown reads the document Markdown produced. Blocks that still carry their anchor keep
// their id, so an edit reads as an edit; prose that was typed loose becomes one note per
// paragraph, which is why the editor never has to reject what a reviewer wrote.
func ParseMarkdown(text string) (*Document, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")

	doc := &Document{}
	rest, err := readFrontmatter(doc, lines)
	if err != nil {
		return nil, err
	}

	p := &markdownParser{doc: doc, lines: rest}
	if err := p.run(); err != nil {
		return nil, err
	}
	if doc.Title == "" {
		return nil, newFieldError("markdown", "needs a title as the first heading, like \"# My plan\"", nil)
	}
	return doc, nil
}

func readFrontmatter(doc *Document, lines []string) ([]string, error) {
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return nil, newFieldError("markdown", "must start with the --- frontmatter block the export writes", nil)
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			if doc.PlanID == "" {
				return nil, newFieldError("markdown", "frontmatter must keep the id: line, which says which plan this is", nil)
			}
			return lines[i+1:], nil
		}
		key, value, ok := strings.Cut(lines[i], ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "id":
			doc.PlanID = strings.TrimSpace(value)
		case "language":
			doc.Language = strings.TrimSpace(value)
		}
	}
	return nil, newFieldError("markdown", "the frontmatter block is never closed by a second ---", nil)
}

type markdownParser struct {
	doc   *Document
	lines []string
	at    int

	stepID     string
	stepSeen   bool
	proseIsFor func(string)
}

func (p *markdownParser) run() error {
	p.proseIsFor = func(text string) { p.doc.Summary = joinProse(p.doc.Summary, text) }

	for p.at < len(p.lines) {
		line := p.lines[p.at]
		trimmed := strings.TrimSpace(line)

		switch {
		case trimmed == "":
			p.at++

		case strings.HasPrefix(trimmed, anchorPrefix):
			if err := p.readAnchored(trimmed); err != nil {
				return err
			}

		case strings.HasPrefix(trimmed, "# "):
			p.doc.Title = strings.TrimSpace(strings.TrimPrefix(trimmed, "# "))
			p.at++

		case strings.HasPrefix(trimmed, "## "):
			// Section headings are derived from block types, so they carry nothing to keep.
			p.at++
			p.proseIsFor = p.looseNote

		case strings.HasPrefix(trimmed, "### "):
			return newFieldError("markdown", fmt.Sprintf(
				"the step heading %q lost its <!-- lightmap step=... --> line; keep it so the step is not recreated", trimmed), nil)

		default:
			p.proseIsFor(p.readParagraph())
		}
	}
	return nil
}

func (p *markdownParser) readAnchored(anchor string) error {
	fields := anchorFields(anchor)
	p.at++

	if id, ok := fields["step"]; ok {
		return p.readStep(id, fields["after"])
	}
	if id, ok := fields["block"]; ok {
		return p.readBlock(id, BlockType(fields["type"]))
	}
	return nil
}

func (p *markdownParser) readStep(id, after string) error {
	heading := ""
	for p.at < len(p.lines) {
		trimmed := strings.TrimSpace(p.lines[p.at])
		p.at++
		if trimmed == "" {
			continue
		}
		if !strings.HasPrefix(trimmed, "### ") {
			return newFieldError("markdown", fmt.Sprintf(
				"expected a step heading after the anchor for %q, found %q", id, trimmed), nil)
		}
		heading = strings.TrimSpace(strings.TrimPrefix(trimmed, "### "))
		break
	}

	step := StepDraft{ID: id, Title: stripOrdinal(heading), Risk: RiskLow}
	if after != "" {
		step.ParentIDs = splitList(after)
	}
	p.doc.Steps = append(p.doc.Steps, step)
	p.stepID, p.stepSeen = id, true

	current := &p.doc.Steps[len(p.doc.Steps)-1]
	p.proseIsFor = func(text string) {
		if risk, refs, ok := parseStepMeta(text); ok {
			current.Risk, current.Refs = risk, refs
			return
		}
		current.Rationale = joinProse(current.Rationale, text)
	}
	return nil
}

func (p *markdownParser) readBlock(id string, kind BlockType) error {
	body := p.readUntilNextAnchorOrHeading()
	payload, err := parseBlockMarkdown(kind, body)
	if err != nil {
		return newFieldError("markdown", fmt.Sprintf("block %s (%s): %s", id, kind, fieldMessage(err)), nil)
	}
	p.doc.Blocks = append(p.doc.Blocks, BlockDraft{StepID: p.stepID, Type: kind, Payload: payload, id: id})
	// Prose after a block is a new note, never more rationale.
	p.proseIsFor = p.looseNote
	return nil
}

func (p *markdownParser) looseNote(text string) {
	payload, err := json.Marshal(notePayload{Text: text})
	if err != nil {
		return
	}
	p.doc.Blocks = append(p.doc.Blocks, BlockDraft{StepID: p.stepID, Type: BlockNote, Payload: payload})
}

// readParagraph takes lines up to the next blank line, anchor or heading.
func (p *markdownParser) readParagraph() string {
	var out []string
	for p.at < len(p.lines) {
		trimmed := strings.TrimSpace(p.lines[p.at])
		if trimmed == "" || isBoundary(trimmed) {
			break
		}
		out = append(out, p.lines[p.at])
		p.at++
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// readUntilNextAnchorOrHeading takes a block's body, stepping over fenced content so a heading
// or an anchor written inside a code sample does not end it early.
func (p *markdownParser) readUntilNextAnchorOrHeading() string {
	var out []string
	fence := ""

	for p.at < len(p.lines) {
		line := p.lines[p.at]
		trimmed := strings.TrimSpace(line)

		if fence == "" {
			if isBoundary(trimmed) {
				break
			}
			if ticks := leadingTicks(trimmed); ticks != "" {
				fence = ticks
			}
		} else if trimmed == fence || (strings.HasPrefix(trimmed, fence) && strings.TrimLeft(trimmed, "`") == "") {
			fence = ""
		}

		out = append(out, line)
		p.at++
	}
	return strings.TrimRight(strings.Join(out, "\n"), "\n \t")
}

func isBoundary(trimmed string) bool {
	return strings.HasPrefix(trimmed, anchorPrefix) ||
		strings.HasPrefix(trimmed, "# ") ||
		strings.HasPrefix(trimmed, "## ") ||
		strings.HasPrefix(trimmed, "### ")
}

func anchorFields(anchor string) map[string]string {
	inner := strings.TrimSuffix(strings.TrimPrefix(anchor, anchorPrefix), "-->")
	out := map[string]string{}
	for _, pair := range strings.Fields(inner) {
		if key, value, ok := strings.Cut(pair, "="); ok {
			out[key] = value
		}
	}
	return out
}

// stripOrdinal drops the "3. " the serializer writes so a reordered plan does not keep stale numbers.
func stripOrdinal(heading string) string {
	number, rest, ok := strings.Cut(heading, ". ")
	if !ok {
		return heading
	}
	for _, r := range number {
		if r < '0' || r > '9' {
			return heading
		}
	}
	return strings.TrimSpace(rest)
}

// parseStepMeta reads the `risk: high` · after step 2 · touches `a.go` line back.
func parseStepMeta(text string) (Risk, []string, bool) {
	if !strings.HasPrefix(text, "`risk: ") {
		return "", nil, false
	}
	var (
		risk Risk
		refs []string
	)
	for _, part := range strings.Split(text, " · ") {
		part = strings.TrimSpace(part)
		switch {
		case strings.HasPrefix(part, "`risk: "):
			risk = Risk(strings.Trim(strings.TrimPrefix(part, "`risk: "), "`"))
		case strings.HasPrefix(part, "touches "):
			for _, ref := range strings.Split(strings.TrimPrefix(part, "touches "), ", ") {
				if trimmed := strings.Trim(strings.TrimSpace(ref), "`"); trimmed != "" {
					refs = append(refs, trimmed)
				}
			}
		}
	}
	if risk.Validate() != nil {
		return "", nil, false
	}
	return risk, refs, true
}

func joinProse(existing, addition string) string {
	if existing == "" {
		return addition
	}
	return existing + "\n\n" + addition
}

func splitList(value string) []string {
	var out []string
	for _, part := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func leadingTicks(line string) string {
	ticks := 0
	for ticks < len(line) && line[ticks] == '`' {
		ticks++
	}
	if ticks < 3 {
		return ""
	}
	return line[:ticks]
}

// ApplyDocument replaces the plan's content with what the reviewer wrote, keeping the id of
// every block whose anchor survived so the change list reads as edits rather than churn.
func (p *Plan) ApplyDocument(doc *Document, mintID IDMinter, now time.Time) error {
	if err := p.assertLive(); err != nil {
		return err
	}
	if !p.Status.AllowsEditing() {
		return fmt.Errorf("%w: %s", ErrNotEditable, p.Status)
	}

	draft := Draft{
		SourceID: p.SourceID,
		Title:    doc.Title,
		Summary:  doc.Summary,
		Language: doc.Language,
		Steps:    doc.Steps,
		Blocks:   doc.Blocks,
	}
	if err := draft.Validate(); err != nil {
		return err
	}
	order, err := draft.TopologicalOrder()
	if err != nil {
		return err
	}
	position := make(map[string]int, len(order))
	for i, id := range order {
		position[id] = i
	}

	steps := make([]Step, len(draft.Steps))
	for i, s := range draft.Steps {
		steps[i] = Step{
			ID: s.ID, ParentIDs: s.ParentIDs, Title: s.Title, Rationale: s.Rationale,
			Risk: s.Risk, Refs: s.Refs, Position: position[s.ID],
		}
	}
	sortStepsByPosition(steps)

	blocks := make([]Block, len(draft.Blocks))
	for i, b := range draft.Blocks {
		id := b.id
		if id == "" {
			id = mintID()
		}
		blocks[i] = Block{ID: id, StepID: b.StepID, Type: b.Type, Payload: b.Payload, Position: i}
	}

	p.Title = draft.Title
	p.Summary = draft.Summary
	p.Language = draft.Language
	p.Steps = steps
	p.Blocks = blocks
	p.UpdatedAt = now
	return nil
}
