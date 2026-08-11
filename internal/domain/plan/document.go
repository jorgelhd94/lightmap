package plan

import (
	"fmt"
	"time"
)

// Document is a whole plan as one ordered list of blocks, which is the shape both the editor and
// the Markdown projection speak. There is no other structure: headings organise the rest.
type Document struct {
	PlanID   string
	Title    string
	Summary  string
	Language string
	Blocks   []BlockDraft
}

func (d *Document) Add(blocks ...BlockDraft) { d.Blocks = append(d.Blocks, blocks...) }

// ApplyDocument replaces the whole plan with what the document says. It is the single
// whole-document write in the domain; the JSON and Markdown adapters both land here.
func (p *Plan) ApplyDocument(doc *Document, mintID IDMinter, now time.Time) error {
	if err := p.assertLive(); err != nil {
		return err
	}
	if !p.Status.AllowsEditing() {
		return fmt.Errorf("%w: %s", ErrNotEditable, p.Status)
	}

	draft := Draft{
		ProjectID: p.ProjectID,
		Title:     doc.Title,
		Summary:   doc.Summary,
		Language:  doc.Language,
		Blocks:    doc.Blocks,
	}
	if err := draft.Validate(); err != nil {
		return err
	}

	blocks := make([]Block, len(draft.Blocks))
	for i, b := range draft.Blocks {
		id := b.id
		if id == "" {
			id = mintID()
		}
		blocks[i] = Block{ID: id, Type: b.Type, Payload: b.Payload, Position: i}
	}

	p.Title = draft.Title
	p.Summary = draft.Summary
	p.Language = draft.Language
	p.Blocks = blocks
	p.touched(now)
	return nil
}
