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
		{ID: "b1", Type: BlockNote, Payload: json.RawMessage(`{"text":"first of all"}`)},
		{ID: "b2", Type: BlockNote, Payload: json.RawMessage(`{"text":"first"}`)},
		{ID: "b3", Type: BlockCallout, Payload: json.RawMessage(`{"tone":"info","text":"second"}`)},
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
	ids := make([]string, len(p.Blocks))
	for i, b := range p.Blocks {
		ids[i] = b.ID
	}
	return ids
}

func TestUpdateBlocksEditsPayloadInPlace(t *testing.T) {
	p := editable()

	err := p.UpdateBlocks(BlockPatch{
		Edit: []BlockEdit{{BlockID: "b3", Payload: json.RawMessage(`{"tone":"danger","text":"rewritten"}`)}},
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
	if got := strings.Join(planBlockIDs(p), ","); got != "b1,b2,b3,b4" {
		t.Errorf("plan-level blocks = %s, want b1,b2,b3,b4 with the id kept", got)
	}
}

func note(text string) BlockDraft {
	return BlockDraft{Type: BlockNote, Payload: json.RawMessage(`{"text":"` + text + `"}`)}
}

func TestUpdateBlocksAppendsAndRemoves(t *testing.T) {
	p := editable()

	err := p.UpdateBlocks(BlockPatch{
		Remove: []string{"b3"},
		Add:    []BlockInsert{{Draft: note("added")}},
	}, mintedIDs(), time.Unix(10, 0))
	if err != nil {
		t.Fatalf("UpdateBlocks: %v", err)
	}

	if got := strings.Join(planBlockIDs(p), ","); got != "b1,b2,b4,new1" {
		t.Errorf("plan-level blocks = %s, want b1,b2,b4,new1", got)
	}
}

// Order is the plan's only structure, so a revision that cannot say where a block goes cannot
// answer "this belongs before the migration".
func TestAdditionsLandWhereTheirAnchorSays(t *testing.T) {
	cases := map[string]struct {
		at   *Anchor
		want string
	}{
		"after a block":  {After("b2"), "b1,b2,new1,b3,b4"},
		"at the top":     {Top(), "new1,b1,b2,b3,b4"},
		"no anchor ends": {nil, "b1,b2,b3,b4,new1"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			p := editable()
			err := p.UpdateBlocks(BlockPatch{
				Add: []BlockInsert{{Draft: note("added"), At: tc.at}},
			}, mintedIDs(), time.Unix(10, 0))
			if err != nil {
				t.Fatalf("UpdateBlocks: %v", err)
			}
			if got := strings.Join(planBlockIDs(p), ","); got != tc.want {
				t.Errorf("blocks = %s, want %s", got, tc.want)
			}
		})
	}
}

// Each one anchoring to the same block would come out backwards, which is the kind of thing an
// agent has no way to notice from the tool's answer.
func TestBlocksAddedAtOneAnchorKeepTheOrderTheyWereWrittenIn(t *testing.T) {
	p := editable()

	err := p.UpdateBlocks(BlockPatch{Add: []BlockInsert{
		{Draft: note("first"), At: After("b1")},
		{Draft: note("second"), At: After("b1")},
	}}, mintedIDs(), time.Unix(10, 0))
	if err != nil {
		t.Fatalf("UpdateBlocks: %v", err)
	}

	if got := strings.Join(planBlockIDs(p), ","); got != "b1,new1,new2,b2,b3,b4" {
		t.Errorf("blocks = %s, want new1 then new2 behind b1", got)
	}
}

func TestMovingABlockReadsAsOneReorder(t *testing.T) {
	before := editable()
	after := before.Clone()

	err := after.UpdateBlocks(BlockPatch{
		Move: []BlockMove{{BlockID: "b4", At: After("b1")}},
	}, mintedIDs(), time.Unix(10, 0))
	if err != nil {
		t.Fatalf("UpdateBlocks: %v", err)
	}
	if got := strings.Join(planBlockIDs(after), ","); got != "b1,b4,b2,b3" {
		t.Errorf("blocks = %s, want b1,b4,b2,b3", got)
	}

	change := onlyChange(t, Diff(before, after, time.Unix(0, 0), fixedIDs()))
	if change.Kind != ChangeBlockReordered || change.BlockID != "b4" {
		t.Errorf("change = %+v, want block_reordered on b4", change)
	}
}

// Anchoring to something the same patch takes away is an instruction with no meaning, and
// appending instead would silently put the block somewhere the agent did not ask for.
func TestAnchoringToABlockThisPatchRemovesIsRefused(t *testing.T) {
	p := editable()

	err := p.UpdateBlocks(BlockPatch{
		Remove: []string{"b3"},
		Add:    []BlockInsert{{Draft: note("added"), At: After("b3")}},
	}, mintedIDs(), time.Unix(10, 0))
	if err == nil {
		t.Fatal("expected the dangling anchor to be refused")
	}
	if got := strings.Join(planBlockIDs(p), ","); got != "b1,b2,b3,b4" {
		t.Errorf("blocks = %s, want the plan left untouched", got)
	}
}

func TestMovingABlockThePlanDoesNotHaveIsRefused(t *testing.T) {
	p := editable()

	err := p.UpdateBlocks(BlockPatch{
		Move: []BlockMove{{BlockID: "nope", At: Top()}},
	}, mintedIDs(), time.Unix(10, 0))
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
	if got := strings.Join(planBlockIDs(p), ","); got != "b1,b2,b3,b4" {
		t.Errorf("blocks = %s, want the plan left untouched", got)
	}
}

// A repeated id would make the differ report one block twice and corrupt the change list.
func TestDuplicateBlockIDsAreRejected(t *testing.T) {
	p := editable()
	p.Blocks = append(p.Blocks, Block{
		ID: "b2", Type: BlockNote, Payload: json.RawMessage(`{"text":"a clash"}`),
	})

	err := p.UpdateBlocks(BlockPatch{Remove: []string{"b4"}}, mintedIDs(), time.Unix(10, 0))
	if err == nil || !strings.Contains(err.Error(), "duplicate block id") {
		t.Fatalf("expected a duplicate id to be refused, got: %v", err)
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
			if got := strings.Join(planBlockIDs(p), ","); got != "b1,b2,b3,b4" {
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
