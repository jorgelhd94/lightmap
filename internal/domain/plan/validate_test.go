package plan

import (
	"encoding/json"
	"testing"
)

func draftFromDoc() Draft {
	return Draft{
		ProjectID: "src-1",
		Title:     "Add idempotency to POST /payments",
		Blocks: []BlockDraft{
			{Type: BlockOpenQuestion, Payload: json.RawMessage(`{"questions":[{"q":"Key TTL: 24h or configurable per client?"}]}`)},
			{Type: BlockCallout, Payload: json.RawMessage(`{"text":"El reintento no debe cobrar dos veces."}`)},
		},
	}
}

func TestDraftFromDesignDocIsAccepted(t *testing.T) {
	d := draftFromDoc()
	if err := d.Validate(); err != nil {
		t.Fatalf("expected the design-doc example to validate, got %v", err)
	}
}

func TestDraftRequiresTitleAndSource(t *testing.T) {
	d := draftFromDoc()
	d.Title = "  "
	if err := d.Validate(); err == nil {
		t.Error("expected a blank title to be rejected")
	}

	d = draftFromDoc()
	d.ProjectID = ""
	if err := d.Validate(); err == nil {
		t.Error("expected a missing source to be rejected")
	}
}

// An empty document is not reviewable, which is what the old at-least-one-step rule protected.
func TestDraftRequiresAtLeastOneBlock(t *testing.T) {
	d := draftFromDoc()
	d.Blocks = nil
	if err := d.Validate(); err == nil {
		t.Fatal("expected a plan with no blocks to be rejected")
	}
}

func TestSingleBlockPlanIsAllowed(t *testing.T) {
	d := Draft{
		ProjectID: "src-1",
		Title:     "Bump the timeout",
		Blocks:    []BlockDraft{{Type: BlockNote, Payload: json.RawMessage(`{"text":"Raise ctx timeout to 30s"}`)}},
	}
	if err := d.Validate(); err != nil {
		t.Fatalf("single-block plans must be allowed, got %v", err)
	}
}

// The differ matches by id with no positional fallback, so a repeated id would corrupt the
// change list — the one thing it must never do.
func TestDuplicateBlockIDsAreRejectedInADraft(t *testing.T) {
	d := draftFromDoc()
	d.Blocks[0] = d.Blocks[0].WithID("b1")
	d.Blocks[1] = d.Blocks[1].WithID("b1")

	if err := d.Validate(); err == nil {
		t.Fatal("expected duplicate block ids to be rejected")
	}
}

// A draft an agent wrote carries no ids at all, and that must stay legal.
func TestBlocksWithoutIDsDoNotClash(t *testing.T) {
	d := draftFromDoc()
	if err := d.Validate(); err != nil {
		t.Fatalf("id-less blocks must validate, got %v", err)
	}
}

func TestInvalidBlockPayloadFailsTheWholeDraft(t *testing.T) {
	d := draftFromDoc()
	d.Blocks[0].Payload = json.RawMessage(`{}`)
	if err := d.Validate(); err == nil {
		t.Fatal("expected an invalid block payload to fail the draft")
	}
}

func TestValidateNormalizesInPlace(t *testing.T) {
	d := draftFromDoc()
	d.Title = "  Add idempotency  "
	d.Blocks[1].Payload = json.RawMessage(`{"text":"El reintento no debe cobrar dos veces."}`)

	if err := d.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.Title != "Add idempotency" {
		t.Errorf("title not trimmed: %q", d.Title)
	}

	var callout map[string]any
	if err := json.Unmarshal(d.Blocks[1].Payload, &callout); err != nil {
		t.Fatalf("payload not normalized: %v", err)
	}
	if callout["tone"] != "info" {
		t.Errorf("tone not defaulted: %#v", callout["tone"])
	}
}

func TestTooManyBlocksIsRejected(t *testing.T) {
	d := Draft{ProjectID: "src-1", Title: "Huge"}
	for i := 0; i <= MaxBlocks; i++ {
		d.Blocks = append(d.Blocks, BlockDraft{Type: BlockNote, Payload: json.RawMessage(`{"text":"x"}`)})
	}
	if err := d.Validate(); err == nil {
		t.Fatal("expected an oversized plan to be rejected")
	}
}
