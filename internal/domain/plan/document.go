package plan

import (
	"fmt"
	"time"
)

// Document is a whole plan as one ordered list of nodes, which is the shape both the editor and
// the Markdown projection speak. Ownership is position: a block belongs to the step above it.
type Document struct {
	PlanID   string
	Title    string
	Summary  string
	Language string
	Nodes    []DocumentNode
}

// DocumentNode carries exactly one of Step or Block.
type DocumentNode struct {
	Step  *StepDraft
	Block *BlockDraft
}

func StepNode(s StepDraft) DocumentNode  { return DocumentNode{Step: &s} }
func BlockNode(b BlockDraft) DocumentNode { return DocumentNode{Block: &b} }

func (d *Document) Add(nodes ...DocumentNode) { d.Nodes = append(d.Nodes, nodes...) }

// Flatten walks the document once and derives what the storage model needs: which step owns each
// block, and the order of both. A client never states ownership, so the two cannot disagree.
func (d *Document) Flatten() ([]StepDraft, []BlockDraft, error) {
	var (
		steps   []StepDraft
		blocks  []BlockDraft
		stepID  string
		seenIDs = map[string]bool{}
	)

	for i, node := range d.Nodes {
		switch {
		case node.Step != nil && node.Block != nil:
			return nil, nil, newFieldError(fmt.Sprintf("nodes[%d]", i), "must be a step or a block, not both", nil)

		case node.Step != nil:
			step := *node.Step
			if seenIDs[step.ID] {
				return nil, nil, newFieldError(fmt.Sprintf("nodes[%d].id", i), fmt.Sprintf("duplicate step id %q", step.ID), nil)
			}
			seenIDs[step.ID] = true
			stepID = step.ID
			steps = append(steps, step)

		case node.Block != nil:
			block := *node.Block
			block.StepID = stepID
			blocks = append(blocks, block)

		default:
			return nil, nil, newFieldError(fmt.Sprintf("nodes[%d]", i), "must carry a step or a block", nil)
		}
	}

	return steps, blocks, nil
}

// ApplyDocument replaces the whole plan with what the document says. It is the single
// whole-document write in the domain; the JSON and Markdown adapters both land here.
func (p *Plan) ApplyDocument(doc *Document, mintID IDMinter, now time.Time) error {
	if err := p.assertLive(); err != nil {
		return err
	}
	if !p.Status.AllowsEditing() {
		return fmt.Errorf("%w: %s", ErrNotEditable, p.Status)
	}

	steps, blocks, err := doc.Flatten()
	if err != nil {
		return err
	}

	draft := Draft{
		SourceID: p.SourceID,
		Title:    doc.Title,
		Summary:  doc.Summary,
		Language: doc.Language,
		Steps:    steps,
		Blocks:   blocks,
	}
	if err := draft.Validate(); err != nil {
		return err
	}

	applied := make([]Step, len(draft.Steps))
	for i, s := range draft.Steps {
		applied[i] = Step{
			ID: s.ID, ParentIDs: s.ParentIDs, Title: s.Title, Rationale: s.Rationale,
			Risk: s.Risk, Refs: s.Refs, Position: i,
		}
	}

	appliedBlocks := make([]Block, len(draft.Blocks))
	for i, b := range draft.Blocks {
		id := b.id
		if id == "" {
			id = mintID()
		}
		appliedBlocks[i] = Block{ID: id, StepID: b.StepID, Type: b.Type, Payload: b.Payload, Position: i}
	}

	p.Title = draft.Title
	p.Summary = draft.Summary
	p.Language = draft.Language
	p.Steps = applied
	p.Blocks = appliedBlocks
	p.UpdatedAt = now
	return nil
}
