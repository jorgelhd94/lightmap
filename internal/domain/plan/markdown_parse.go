package plan

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Document is a plan read back out of its markdown form.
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

		// A heading a reviewer typed has nowhere else to live, so it becomes a heading block
		// rather than the parse error it used to be.
		case strings.HasPrefix(trimmed, "## "), strings.HasPrefix(trimmed, "### "):
			p.at++
			p.looseHeading(trimmed)

		default:
			p.proseIsFor(p.readParagraph())
		}
	}
	return nil
}

func (p *markdownParser) readAnchored(anchor string) error {
	fields := anchorFields(anchor)
	p.at++

	if id, ok := fields["block"]; ok {
		return p.readBlock(id, BlockType(fields["type"]))
	}
	return nil
}

func (p *markdownParser) readBlock(id string, kind BlockType) error {
	body := p.readUntilNextAnchorOrHeading()
	payload, err := parseBlockMarkdown(kind, body)
	if err != nil {
		return newFieldError("markdown", fmt.Sprintf("block %s (%s): %s", id, kind, fieldMessage(err)), nil)
	}
	p.doc.Add(BlockDraft{Type: kind, Payload: payload, id: id})
	// Prose after a block is a new note, never more rationale.
	p.proseIsFor = p.looseNote
	return nil
}

func (p *markdownParser) looseHeading(line string) {
	payload, err := parseBlockMarkdown(BlockHeading, line)
	if err != nil {
		return
	}
	p.doc.Add(BlockDraft{Type: BlockHeading, Payload: payload})
	p.proseIsFor = p.looseNote
}

func (p *markdownParser) looseNote(text string) {
	payload, err := json.Marshal(notePayload{Text: text})
	if err != nil {
		return
	}
	p.doc.Add(BlockDraft{Type: BlockNote, Payload: payload})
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
			// An anchored heading block's whole body is a heading line, so the first line of a
			// body is never a boundary — only the ones after it are.
			if len(out) > 0 && isBoundary(trimmed) {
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

func joinProse(existing, addition string) string {
	if existing == "" {
		return addition
	}
	return existing + "\n\n" + addition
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
