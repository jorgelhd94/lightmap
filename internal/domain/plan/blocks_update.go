package plan

import (
	"encoding/json"
	"fmt"
	"time"
)

// BlockEdit replaces the payload of one block, keeping its id and its place.
type BlockEdit struct {
	BlockID string
	Payload json.RawMessage
}

// BlockPatch revises a plan's blocks surgically, where a document write replaces all of them.
type BlockPatch struct {
	Edit   []BlockEdit
	Add    []BlockDraft
	Remove []string
}

func (p BlockPatch) isEmpty() bool {
	return len(p.Edit) == 0 && len(p.Add) == 0 && len(p.Remove) == 0
}

// UpdateBlocks revises the plan's blocks. An edit keeps the block's id so the change list can
// tell it apart from a removal, and additions land at the end of the document.
func (p *Plan) UpdateBlocks(patch BlockPatch, mintBlockID IDMinter, now time.Time) error {
	if err := p.assertLive(); err != nil {
		return err
	}
	if !p.Status.AllowsEditing() {
		return fmt.Errorf("%w: %s", ErrNotEditable, p.Status)
	}
	if patch.isEmpty() {
		return newFieldError("patch", "must edit, add or remove at least one block", nil)
	}

	edits := make(map[string]json.RawMessage, len(patch.Edit))
	for _, edit := range patch.Edit {
		if _, ok := p.Block(edit.BlockID); !ok {
			return fmt.Errorf("%w: block %q", ErrNotFound, edit.BlockID)
		}
		edits[edit.BlockID] = edit.Payload
	}
	removed := make(map[string]bool, len(patch.Remove))
	for _, id := range patch.Remove {
		if _, ok := p.Block(id); !ok {
			return fmt.Errorf("%w: block %q", ErrNotFound, id)
		}
		removed[id] = true
	}

	kept := make([]BlockDraft, 0, len(p.Blocks))
	for _, block := range p.Blocks {
		if removed[block.ID] {
			continue
		}
		payload := block.Payload
		if replacement, ok := edits[block.ID]; ok {
			payload = replacement
		}
		kept = append(kept, BlockDraft{Type: block.Type, Payload: payload, id: block.ID})
	}

	draft := p.toDraft()
	draft.Blocks = append(kept, patch.Add...)
	if err := draft.Validate(); err != nil {
		return err
	}

	blocks := make([]Block, len(draft.Blocks))
	for i, b := range draft.Blocks {
		id := b.id
		if id == "" {
			id = mintBlockID()
		}
		blocks[i] = Block{ID: id, Type: b.Type, Payload: b.Payload, Position: i}
	}
	p.Blocks = blocks
	p.UpdatedAt = now
	return nil
}
