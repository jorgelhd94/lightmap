package plan

import (
	"bytes"
	"strings"
	"time"
)

type ChangeKind string

const (
	ChangePlanEdited     ChangeKind = "plan_edited"
	ChangeStepAdded      ChangeKind = "step_added"
	ChangeStepEdited     ChangeKind = "step_edited"
	ChangeStepRemoved    ChangeKind = "step_removed"
	ChangeStepReordered  ChangeKind = "step_reordered"
	ChangeBlockAdded     ChangeKind = "block_added"
	ChangeBlockEdited    ChangeKind = "block_edited"
	ChangeBlockRemoved   ChangeKind = "block_removed"
	ChangeBlockMoved     ChangeKind = "block_moved"
	ChangeBlockReordered ChangeKind = "block_reordered"
	ChangeBlockRetyped   ChangeKind = "block_retyped"
)

// planBody is what a block that belongs to no step is called in a change row.
const planBody = "the plan body"

// Change is one edit an agent made to a plan its reviewer had already read.
type Change struct {
	ID        string
	PlanID    string
	Kind      ChangeKind
	StepID    string
	StepTitle string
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

	d.field(ChangePlanEdited, "", "", "title", before.Title, after.Title)
	d.field(ChangePlanEdited, "", "", "summary", before.Summary, after.Summary)
	d.steps(before, after)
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

func (d *differ) field(kind ChangeKind, stepID, stepTitle, field, before, after string) {
	if before == after {
		return
	}
	d.push(Change{Kind: kind, StepID: stepID, StepTitle: stepTitle, Field: field, Before: before, After: after})
}

func (d *differ) steps(before, after *Plan) {
	old := make(map[string]Step, len(before.Steps))
	for _, step := range before.Steps {
		old[step.ID] = step
	}

	for _, step := range after.Steps {
		was, existed := old[step.ID]
		if !existed {
			d.push(Change{Kind: ChangeStepAdded, StepID: step.ID, StepTitle: step.Title, After: step.Title})
			continue
		}
		d.field(ChangeStepEdited, step.ID, step.Title, "title", was.Title, step.Title)
		d.field(ChangeStepEdited, step.ID, step.Title, "rationale", was.Rationale, step.Rationale)
		d.field(ChangeStepEdited, step.ID, step.Title, "risk", string(was.Risk), string(step.Risk))
		d.field(ChangeStepEdited, step.ID, step.Title, "refs", strings.Join(was.Refs, ", "), strings.Join(step.Refs, ", "))
		d.field(ChangeStepEdited, step.ID, step.Title, "parents", strings.Join(was.ParentIDs, ", "), strings.Join(step.ParentIDs, ", "))
	}

	live := make(map[string]bool, len(after.Steps))
	for _, step := range after.Steps {
		live[step.ID] = true
	}
	for _, step := range before.Steps {
		if !live[step.ID] {
			d.push(Change{Kind: ChangeStepRemoved, StepID: step.ID, StepTitle: step.Title, Before: step.Title})
		}
	}

	titles := make(map[string]string, len(after.Steps))
	for _, step := range after.Steps {
		titles[step.ID] = step.Title
	}
	for _, id := range movedIDs(stepIDs(before.Steps), stepIDs(after.Steps)) {
		d.push(Change{Kind: ChangeStepReordered, StepID: id, StepTitle: titles[id]})
	}
}

// Identity is the block id, everywhere. Matching by position is what turned one removal into a
// cascade of phantom edits, so there is no positional fallback left to fall into.
func (d *differ) blocks(before, after *Plan) {
	old := make(map[string]Block, len(before.Blocks))
	for _, block := range before.Blocks {
		old[block.ID] = block
	}
	owner := ownerNames(before, after)

	for _, block := range after.Blocks {
		was, existed := old[block.ID]
		if !existed {
			d.push(d.blockChange(ChangeBlockAdded, after, block))
			continue
		}
		switch {
		case was.Type != block.Type:
			change := d.blockChange(ChangeBlockRetyped, after, block)
			change.Before, change.After = string(was.Type), string(block.Type)
			d.push(change)
		case !bytes.Equal(was.Payload, block.Payload):
			d.push(d.blockChange(ChangeBlockEdited, after, block))
		}
		if was.StepID != block.StepID {
			change := d.blockChange(ChangeBlockMoved, after, block)
			change.Before, change.After = owner[was.StepID], owner[block.StepID]
			d.push(change)
		}
	}

	live := make(map[string]bool, len(after.Blocks))
	for _, block := range after.Blocks {
		live[block.ID] = true
	}
	for _, block := range before.Blocks {
		if !live[block.ID] {
			d.push(d.blockChange(ChangeBlockRemoved, before, block))
		}
	}

	d.reorders(before, after)
}

// A reorder is only meaningful inside one owner: a block that changed step already reads as moved.
func (d *differ) reorders(before, after *Plan) {
	was := blocksByOwner(before)
	for _, owner := range ownersInOrder(after) {
		kept := map[string]bool{}
		for _, block := range after.Blocks {
			if block.StepID == owner {
				kept[block.ID] = true
			}
		}

		var previous []string
		for _, block := range was[owner] {
			if kept[block.ID] {
				previous = append(previous, block.ID)
			}
		}

		var current []string
		for _, block := range after.Blocks {
			if block.StepID == owner {
				current = append(current, block.ID)
			}
		}

		for _, id := range movedIDs(previous, current) {
			for _, block := range after.Blocks {
				if block.ID == id {
					d.push(d.blockChange(ChangeBlockReordered, after, block))
					break
				}
			}
		}
	}
}

func (d *differ) blockChange(kind ChangeKind, p *Plan, block Block) Change {
	change := Change{Kind: kind, StepID: block.StepID, BlockID: block.ID, BlockType: block.Type}
	if step, ok := p.Step(block.StepID); ok {
		change.StepTitle = step.Title
	}
	return change
}

func ownerNames(before, after *Plan) map[string]string {
	names := map[string]string{"": planBody}
	for _, step := range before.Steps {
		names[step.ID] = step.Title
	}
	for _, step := range after.Steps {
		names[step.ID] = step.Title
	}
	return names
}

func ownersInOrder(p *Plan) []string {
	seen := map[string]bool{}
	owners := []string{""}
	for _, block := range p.Blocks {
		if block.StepID != "" && !seen[block.StepID] {
			seen[block.StepID] = true
			owners = append(owners, block.StepID)
		}
	}
	return owners
}

func stepIDs(steps []Step) []string {
	ids := make([]string, len(steps))
	for i, step := range steps {
		ids[i] = step.ID
	}
	return ids
}

func blocksByOwner(p *Plan) map[string][]Block {
	byOwner := map[string][]Block{}
	for _, block := range p.Blocks {
		byOwner[block.StepID] = append(byOwner[block.StepID], block)
	}
	return byOwner
}

// Clone is what lets a use case diff a plan against the state it was loaded in.
func (p *Plan) Clone() *Plan {
	clone := *p
	clone.Steps = make([]Step, len(p.Steps))
	for i, step := range p.Steps {
		step.ParentIDs = append([]string(nil), step.ParentIDs...)
		step.Refs = append([]string(nil), step.Refs...)
		clone.Steps[i] = step
	}
	clone.Blocks = make([]Block, len(p.Blocks))
	for i, block := range p.Blocks {
		block.Payload = append([]byte(nil), block.Payload...)
		clone.Blocks[i] = block
	}
	return &clone
}
