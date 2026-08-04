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

// Anchor is a position in the document: right behind AfterID, or the front when it is empty.
type Anchor struct {
	AfterID string
}

// After places a block behind the one with this id.
func After(blockID string) *Anchor { return &Anchor{AfterID: blockID} }

// Top places a block at the front of the document.
func Top() *Anchor { return &Anchor{} }

// BlockInsert adds a block at a position. A nil At appends it.
type BlockInsert struct {
	Draft BlockDraft
	At    *Anchor
}

// BlockMove takes a block the plan already has and puts it somewhere else.
type BlockMove struct {
	BlockID string
	At      *Anchor
}

// BlockPatch revises a plan's blocks surgically, where a document write replaces all of them.
type BlockPatch struct {
	Edit   []BlockEdit
	Add    []BlockInsert
	Move   []BlockMove
	Remove []string
}

func (p BlockPatch) isEmpty() bool {
	return len(p.Edit) == 0 && len(p.Add) == 0 && len(p.Move) == 0 && len(p.Remove) == 0
}

// UpdateBlocks revises the plan's blocks. An edit keeps the block's id so the change list can
// tell it apart from a removal, and an addition or a move lands where its anchor says.
func (p *Plan) UpdateBlocks(patch BlockPatch, mintBlockID IDMinter, now time.Time) error {
	if err := p.assertLive(); err != nil {
		return err
	}
	if !p.Status.AllowsEditing() {
		return fmt.Errorf("%w: %s", ErrNotEditable, p.Status)
	}
	if patch.isEmpty() {
		return newFieldError("patch", "must edit, add, move or remove at least one block", nil)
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

	var err error
	if kept, err = applyMoves(kept, patch.Move); err != nil {
		return err
	}
	if kept, err = applyAdds(kept, patch.Add); err != nil {
		return err
	}

	draft := p.toDraft()
	draft.Blocks = kept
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

func applyMoves(blocks []BlockDraft, moves []BlockMove) ([]BlockDraft, error) {
	for i := 0; i < len(moves); {
		j := runEnd(len(moves), i, func(k int) *Anchor { return moves[k].At })
		run := make([]BlockDraft, 0, j-i)
		for _, move := range moves[i:j] {
			at := indexOfDraft(blocks, move.BlockID)
			if at < 0 {
				return nil, fmt.Errorf("%w: block %q", ErrNotFound, move.BlockID)
			}
			run = append(run, blocks[at])
			blocks = slices.Delete(blocks, at, at+1)
		}
		moved, err := insertRun(blocks, run, moves[i].At)
		if err != nil {
			return nil, err
		}
		blocks = moved
		i = j
	}
	return blocks, nil
}

func applyAdds(blocks []BlockDraft, adds []BlockInsert) ([]BlockDraft, error) {
	for i := 0; i < len(adds); {
		j := runEnd(len(adds), i, func(k int) *Anchor { return adds[k].At })
		run := make([]BlockDraft, 0, j-i)
		for _, add := range adds[i:j] {
			run = append(run, add.Draft)
		}
		added, err := insertRun(blocks, run, adds[i].At)
		if err != nil {
			return nil, err
		}
		blocks = added
		i = j
	}
	return blocks, nil
}

// Blocks sharing an anchor go in as one run, so they land in the order they were written
// instead of each one stacking against the anchor and coming out reversed.
func runEnd(n, from int, anchorAt func(int) *Anchor) int {
	end := from
	for end < n && sameAnchor(anchorAt(end), anchorAt(from)) {
		end++
	}
	return end
}

func sameAnchor(a, b *Anchor) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.AfterID == b.AfterID
}

func insertRun(blocks, run []BlockDraft, at *Anchor) ([]BlockDraft, error) {
	switch {
	case at == nil:
		return append(blocks, run...), nil
	case at.AfterID == "":
		return append(slices.Clone(run), blocks...), nil
	}

	behind := indexOfDraft(blocks, at.AfterID)
	if behind < 0 {
		return nil, newFieldError("after", fmt.Sprintf(
			"block %q is not in the document, so nothing can be anchored to it; a block removed "+
				"or moved by this same patch cannot hold a position", at.AfterID), nil)
	}
	return slices.Insert(blocks, behind+1, run...), nil
}

func indexOfDraft(blocks []BlockDraft, id string) int {
	return slices.IndexFunc(blocks, func(b BlockDraft) bool { return b.id == id })
}
