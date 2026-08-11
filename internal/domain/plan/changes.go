package plan

import (
	"bytes"
	"time"
)

type ChangeKind string

const (
	ChangePlanEdited     ChangeKind = "plan_edited"
	ChangeBlockAdded     ChangeKind = "block_added"
	ChangeBlockEdited    ChangeKind = "block_edited"
	ChangeBlockRemoved   ChangeKind = "block_removed"
	ChangeBlockReordered ChangeKind = "block_reordered"
	ChangeBlockRetyped   ChangeKind = "block_retyped"
)

// Change is one edit an agent made to a plan its reviewer had already read.
type Change struct {
	ID        string
	PlanID    string
	Kind      ChangeKind
	BlockID   string
	BlockType BlockType
	Field     string
	Before    string
	After     string
	CreatedAt time.Time
}

// Diff reports what turned before into after, so a reviewer can read the revision instead of the plan.
func Diff(before, after *Plan, now time.Time, mint IDMinter) []Change {
	d := differ{now: now, mint: mint, planID: after.ID}

	d.field(ChangePlanEdited, "title", before.Title, after.Title)
	d.field(ChangePlanEdited, "summary", before.Summary, after.Summary)
	d.blocks(before, after)

	return d.changes
}

type differ struct {
	changes []Change
	now     time.Time
	mint    IDMinter
	planID  string
}

func (d *differ) push(c Change) {
	c.ID = d.mint()
	c.PlanID = d.planID
	c.CreatedAt = d.now
	d.changes = append(d.changes, c)
}

func (d *differ) field(kind ChangeKind, field, before, after string) {
	if before == after {
		return
	}
	d.push(Change{Kind: kind, Field: field, Before: before, After: after})
}

// Identity is the block id, everywhere. Matching by position is what turned one removal into a
// cascade of phantom edits, so there is no positional fallback left to fall into.
func (d *differ) blocks(before, after *Plan) {
	old := make(map[string]Block, len(before.Blocks))
	for _, block := range before.Blocks {
		old[block.ID] = block
	}

	for _, block := range after.Blocks {
		was, existed := old[block.ID]
		if !existed {
			d.push(blockChange(ChangeBlockAdded, block))
			continue
		}
		switch {
		case was.Type != block.Type:
			change := blockChange(ChangeBlockRetyped, block)
			change.Before, change.After = string(was.Type), string(block.Type)
			d.push(change)
		case !bytes.Equal(was.Payload, block.Payload):
			d.push(blockChange(ChangeBlockEdited, block))
		}
	}

	live := make(map[string]bool, len(after.Blocks))
	for _, block := range after.Blocks {
		live[block.ID] = true
	}
	for _, block := range before.Blocks {
		if !live[block.ID] {
			d.push(blockChange(ChangeBlockRemoved, block))
		}
	}

	d.reorders(before, after)
}

// The complement of the longest common subsequence is the smallest set that actually moved, so
// dragging one block in a long document reports one change rather than every block after it.
func (d *differ) reorders(before, after *Plan) {
	kept := make(map[string]bool, len(after.Blocks))
	for _, block := range after.Blocks {
		kept[block.ID] = true
	}

	var previous []string
	for _, block := range before.Blocks {
		if kept[block.ID] {
			previous = append(previous, block.ID)
		}
	}

	current := make([]string, len(after.Blocks))
	for i, block := range after.Blocks {
		current[i] = block.ID
	}

	moved := movedIDs(previous, current)
	for _, id := range moved {
		for _, block := range after.Blocks {
			if block.ID == id {
				d.push(blockChange(ChangeBlockReordered, block))
				break
			}
		}
	}
}

func blockChange(kind ChangeKind, block Block) Change {
	return Change{Kind: kind, BlockID: block.ID, BlockType: block.Type}
}

// Clone is what lets a use case diff a plan against the state it was loaded in.
func (p *Plan) Clone() *Plan {
	clone := *p
	clone.Blocks = make([]Block, len(p.Blocks))
	for i, block := range p.Blocks {
		block.Payload = append([]byte(nil), block.Payload...)
		clone.Blocks[i] = block
	}
	return &clone
}
