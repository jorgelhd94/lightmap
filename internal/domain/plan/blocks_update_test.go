package plan

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func editable() *Plan {
	p := samplePlan()
	p.Status = StatusInReview
	p.Blocks = []Block{
		{ID: "b1", StepID: "s1", Type: BlockNote, Payload: json.RawMessage(`{"text":"on the step"}`)},
		{ID: "b2", Type: BlockNote, Payload: json.RawMessage(`{"text":"first"}`)},
		{ID: "b3", Type: BlockRisk, Payload: json.RawMessage(`{"level":"low","text":"second"}`)},
		{ID: "b4", Type: BlockNote, Payload: json.RawMessage(`{"text":"third"}`)},
	}
	return p
}

func mintedIDs() IDMinter {
	n := 0
	return func() string {
		n++
		return "new" + string(rune('0'+n))
	}
}

func planBlockIDs(p *Plan) []string {
	var ids []string
	for _, b := range p.Blocks {
		if b.StepID == "" {
			ids = append(ids, b.ID)
		}
	}
	return ids
}

func TestUpdateBlocksEditsPayloadInPlace(t *testing.T) {
	p := editable()

	err := p.UpdateBlocks(BlockPatch{
		Edit: []BlockEdit{{BlockID: "b3", Payload: json.RawMessage(`{"level":"high","text":"rewritten"}`)}},
	}, mintedIDs(), time.Unix(10, 0))
	if err != nil {
		t.Fatalf("UpdateBlocks: %v", err)
	}

	block, ok := blockByID(p, "b3")
	if !ok {
		t.Fatal("b3 disappeared")
	}
	if !strings.Contains(string(block.Payload), "rewritten") {
		t.Errorf("payload = %s, want the replacement", block.Payload)
	}
	if got := strings.Join(planBlockIDs(p), ","); got != "b2,b3,b4" {
		t.Errorf("plan-level blocks = %s, want b2,b3,b4 with the id kept", got)
	}
}

func TestUpdateBlocksAppendsAndRemoves(t *testing.T) {
	p := editable()

	err := p.UpdateBlocks(BlockPatch{
		Remove: []string{"b3"},
		Add:    []BlockDraft{{Type: BlockNote, Payload: json.RawMessage(`{"text":"added"}`)}},
	}, mintedIDs(), time.Unix(10, 0))
	if err != nil {
		t.Fatalf("UpdateBlocks: %v", err)
	}

	if got := strings.Join(planBlockIDs(p), ","); got != "b2,b4,new1" {
		t.Errorf("plan-level blocks = %s, want b2,b4,new1", got)
	}
	if _, ok := blockByID(p, "b1"); !ok {
		t.Error("the step's own block was dropped")
	}
}

// update_plan_step owns a step's blocks; letting both paths write them invites silent clobbering.
func TestUpdateBlocksRefusesToTouchAStepBlock(t *testing.T) {
	for name, patch := range map[string]BlockPatch{
		"edit":   {Edit: []BlockEdit{{BlockID: "b1", Payload: json.RawMessage(`{"text":"x"}`)}}},
		"remove": {Remove: []string{"b1"}},
	} {
		t.Run(name, func(t *testing.T) {
			p := editable()
			err := p.UpdateBlocks(patch, mintedIDs(), time.Unix(10, 0))

			var fieldErr *FieldError
			if !errors.As(err, &fieldErr) {
				t.Fatalf("error = %v, want a field error", err)
			}
			if !strings.Contains(fieldErr.Message, "update_plan_step") {
				t.Errorf("message = %q, want it to name the tool that owns step blocks", fieldErr.Message)
			}
		})
	}
}

func TestUpdateBlocksRejectsUnknownIDsEmptyPatchesAndBadPayloads(t *testing.T) {
	cases := map[string]BlockPatch{
		"empty":       {},
		"unknown id":  {Remove: []string{"nope"}},
		"bad payload": {Edit: []BlockEdit{{BlockID: "b2", Payload: json.RawMessage(`{"text":""}`)}}},
	}
	for name, patch := range cases {
		t.Run(name, func(t *testing.T) {
			p := editable()
			if err := p.UpdateBlocks(patch, mintedIDs(), time.Unix(10, 0)); err == nil {
				t.Fatal("expected an error")
			}
			if got := strings.Join(planBlockIDs(p), ","); got != "b2,b3,b4" {
				t.Errorf("plan-level blocks = %s, want the plan left untouched", got)
			}
		})
	}
}

func TestUpdateBlocksIsRefusedOnADecidedPlan(t *testing.T) {
	p := editable()
	p.Status = StatusApproved

	err := p.UpdateBlocks(BlockPatch{Remove: []string{"b3"}}, mintedIDs(), time.Unix(10, 0))
	if !errors.Is(err, ErrNotEditable) {
		t.Errorf("error = %v, want ErrNotEditable", err)
	}
}

// Matching by position alone turns one removal into a cascade of phantom edits.
func TestDiffReportsASingleRemovalWhenABlockIsDroppedFromTheMiddle(t *testing.T) {
	before := editable()
	after := before.Clone()
	if err := after.UpdateBlocks(BlockPatch{Remove: []string{"b3"}}, mintedIDs(), time.Unix(10, 0)); err != nil {
		t.Fatalf("UpdateBlocks: %v", err)
	}

	changes := Diff(before, after, time.Unix(0, 0), fixedIDs())
	change := onlyChange(t, changes)
	if change.Kind != ChangeBlockRemoved || change.BlockID != "b3" {
		t.Errorf("change = %+v, want block_removed on b3", change)
	}
}

func blockByID(p *Plan, id string) (Block, bool) {
	for _, b := range p.Blocks {
		if b.ID == id {
			return b, true
		}
	}
	return Block{}, false
}
