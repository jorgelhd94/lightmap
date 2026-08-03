package plan

import (
	"bytes"
	"strings"
	"time"
)

type ChangeKind string

const (
	ChangePlanEdited   ChangeKind = "plan_edited"
	ChangeStepAdded    ChangeKind = "step_added"
	ChangeStepEdited   ChangeKind = "step_edited"
	ChangeStepRemoved  ChangeKind = "step_removed"
	ChangeBlockAdded   ChangeKind = "block_added"
	ChangeBlockEdited  ChangeKind = "block_edited"
	ChangeBlockRemoved ChangeKind = "block_removed"
)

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
}

func (d *differ) blocks(before, after *Plan) {
	owners := map[string]bool{}
	old, current := blocksByOwner(before), blocksByOwner(after)
	for owner := range old {
		owners[owner] = true
	}
	for owner := range current {
		owners[owner] = true
	}

	for _, step := range after.Steps {
		d.blocksOf(step.ID, step.Title, old[step.ID], current[step.ID])
		delete(owners, step.ID)
	}
	for owner := range owners {
		d.blocksOf(owner, "", old[owner], current[owner])
	}
}

// Rewriting a step mints fresh block ids, so an owner with none in common is matched by
// position; anything that kept its ids is matched by id, or one removal reads as a cascade.
func (d *differ) blocksOf(stepID, stepTitle string, before, after []Block) {
	if sharesBlockIDs(before, after) {
		d.blocksByID(stepID, stepTitle, before, after)
		return
	}
	d.blocksByPosition(stepID, stepTitle, before, after)
}

func (d *differ) blocksByID(stepID, stepTitle string, before, after []Block) {
	old := make(map[string]Block, len(before))
	for _, block := range before {
		old[block.ID] = block
	}

	for _, block := range after {
		was, existed := old[block.ID]
		switch {
		case !existed:
			d.push(Change{Kind: ChangeBlockAdded, StepID: stepID, StepTitle: stepTitle, BlockID: block.ID, BlockType: block.Type})
		case was.Type != block.Type:
			d.push(Change{Kind: ChangeBlockRemoved, StepID: stepID, StepTitle: stepTitle, BlockID: was.ID, BlockType: was.Type})
			d.push(Change{Kind: ChangeBlockAdded, StepID: stepID, StepTitle: stepTitle, BlockID: block.ID, BlockType: block.Type})
		case !bytes.Equal(was.Payload, block.Payload):
			d.push(Change{Kind: ChangeBlockEdited, StepID: stepID, StepTitle: stepTitle, BlockID: block.ID, BlockType: block.Type})
		}
	}

	live := make(map[string]bool, len(after))
	for _, block := range after {
		live[block.ID] = true
	}
	for _, block := range before {
		if !live[block.ID] {
			d.push(Change{Kind: ChangeBlockRemoved, StepID: stepID, StepTitle: stepTitle, BlockID: block.ID, BlockType: block.Type})
		}
	}
}

func (d *differ) blocksByPosition(stepID, stepTitle string, before, after []Block) {
	for i := 0; i < len(before) || i < len(after); i++ {
		switch {
		case i >= len(before):
			block := after[i]
			d.push(Change{Kind: ChangeBlockAdded, StepID: stepID, StepTitle: stepTitle, BlockID: block.ID, BlockType: block.Type})
		case i >= len(after):
			block := before[i]
			d.push(Change{Kind: ChangeBlockRemoved, StepID: stepID, StepTitle: stepTitle, BlockID: block.ID, BlockType: block.Type})
		case before[i].Type != after[i].Type:
			d.push(Change{Kind: ChangeBlockRemoved, StepID: stepID, StepTitle: stepTitle, BlockID: before[i].ID, BlockType: before[i].Type})
			d.push(Change{Kind: ChangeBlockAdded, StepID: stepID, StepTitle: stepTitle, BlockID: after[i].ID, BlockType: after[i].Type})
		case !bytes.Equal(before[i].Payload, after[i].Payload):
			d.push(Change{Kind: ChangeBlockEdited, StepID: stepID, StepTitle: stepTitle, BlockID: after[i].ID, BlockType: after[i].Type})
		}
	}
}

func sharesBlockIDs(before, after []Block) bool {
	seen := make(map[string]bool, len(before))
	for _, block := range before {
		seen[block.ID] = true
	}
	for _, block := range after {
		if seen[block.ID] {
			return true
		}
	}
	return false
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
