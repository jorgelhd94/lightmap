package plan

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

// BlockEdit replaces the payload of one block, keeping its id and its place.
type BlockEdit struct {
	BlockID string
	Payload json.RawMessage
}

// BlockPatch revises the blocks that hang off the plan itself, not off a step.
type BlockPatch struct {
	Edit   []BlockEdit
	Add    []BlockDraft
	Remove []string
}

func (p BlockPatch) isEmpty() bool {
	return len(p.Edit) == 0 && len(p.Add) == 0 && len(p.Remove) == 0
}

// UpdateBlocks revises the plan-level blocks. An edit keeps the block's id so the change list
// can tell it apart from a removal, and additions land after the last plan-level block.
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
		if err := p.assertPlanLevel("edit", edit.BlockID); err != nil {
			return err
		}
		edits[edit.BlockID] = edit.Payload
	}
	removed := make(map[string]bool, len(patch.Remove))
	for _, id := range patch.Remove {
		if err := p.assertPlanLevel("remove", id); err != nil {
			return err
		}
		removed[id] = true
	}

	kept := make([]BlockDraft, 0, len(p.Blocks))
	insertAt := 0
	for _, block := range p.Blocks {
		if removed[block.ID] {
			continue
		}
		payload := block.Payload
		if replacement, ok := edits[block.ID]; ok {
			payload = replacement
		}
		kept = append(kept, BlockDraft{StepID: block.StepID, Type: block.Type, Payload: payload, id: block.ID})
		if block.StepID == "" {
			insertAt = len(kept)
		}
	}
	for i := range patch.Add {
		patch.Add[i].StepID = ""
	}

	draft := p.toDraft()
	draft.Blocks = slices.Insert(kept, insertAt, patch.Add...)
	if err := draft.Validate(); err != nil {
		return err
	}

	blocks := make([]Block, len(draft.Blocks))
	for i, b := range draft.Blocks {
		id := b.id
		if id == "" {
			id = mintBlockID()
		}
		blocks[i] = Block{ID: id, StepID: b.StepID, Type: b.Type, Payload: b.Payload, Position: i}
	}
	p.Blocks = blocks
	p.UpdatedAt = now
	return nil
}

func (p *Plan) assertPlanLevel(action, blockID string) error {
	for _, block := range p.Blocks {
		if block.ID != blockID {
			continue
		}
		if block.StepID != "" {
			return newFieldError(action, fmt.Sprintf(
				"block %q belongs to step %q; use update_plan_step to change it", blockID, block.StepID), nil)
		}
		return nil
	}
	return fmt.Errorf("%w: block %q", ErrNotFound, blockID)
}
