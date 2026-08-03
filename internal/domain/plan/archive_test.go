package plan

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func archivablePlan(t *testing.T) *Plan {
	t.Helper()
	draft := Draft{
		SourceID: "src-1",
		Title:    "Add idempotency",
		Steps:    []StepDraft{{ID: "s1", Title: "Key table", Risk: RiskLow}},
		Blocks: []BlockDraft{
			{StepID: "s1", Type: BlockNote, Payload: json.RawMessage(`{"text":"behind a flag"}`)},
		},
	}
	p, err := NewPlan(draft, NewPlanParams{
		ID: "p-1", CreatedBy: "u-1", Now: baseTime, MintBlockID: func() string { return "b-1" },
	})
	if err != nil {
		t.Fatalf("building plan: %v", err)
	}
	return p
}

var baseTime = time.Date(2026, 8, 2, 12, 0, 0, 0, time.UTC)

func TestArchiveMarksThePlanAndIsIdempotent(t *testing.T) {
	p := archivablePlan(t)
	if p.IsArchived() {
		t.Fatal("a new plan is archived")
	}

	if err := p.Archive(baseTime); err != nil {
		t.Fatalf("archiving: %v", err)
	}
	if !p.IsArchived() {
		t.Fatal("plan is not archived after Archive")
	}
	first := *p.ArchivedAt

	later := baseTime.Add(time.Hour)
	if err := p.Archive(later); err != nil {
		t.Fatalf("archiving twice: %v", err)
	}
	if !p.ArchivedAt.Equal(first) {
		t.Errorf("ArchivedAt moved to %v on a second archive, want it to stay at %v", *p.ArchivedAt, first)
	}
}

// Archiving is orthogonal to the review lifecycle: it must not rewrite the status.
// status, or an approved plan would silently lose the approval it records.
func TestArchiveKeepsTheStatus(t *testing.T) {
	p := archivablePlan(t)
	if err := p.Publish(baseTime); err != nil {
		t.Fatalf("publishing: %v", err)
	}
	if err := p.Approve("u-2", baseTime); err != nil {
		t.Fatalf("approving: %v", err)
	}

	if err := p.Archive(baseTime); err != nil {
		t.Fatalf("archiving: %v", err)
	}
	if p.Status != StatusApproved {
		t.Errorf("status = %q after archiving, want %q", p.Status, StatusApproved)
	}

	if err := p.Unarchive(baseTime); err != nil {
		t.Fatalf("unarchiving: %v", err)
	}
	if p.IsArchived() {
		t.Error("plan is still archived after Unarchive")
	}
	if p.Status != StatusApproved {
		t.Errorf("status = %q after unarchiving, want %q", p.Status, StatusApproved)
	}
}

func TestArchivedPlanRefusesEdits(t *testing.T) {
	p := archivablePlan(t)
	if err := p.Archive(baseTime); err != nil {
		t.Fatalf("archiving: %v", err)
	}

	title := "Renamed"
	if _, err := p.UpdateStep("s1", StepPatch{Title: &title}, func() string { return "b-2" }, baseTime); !errors.Is(err, ErrArchived) {
		t.Errorf("UpdateStep on an archived plan = %v, want ErrArchived", err)
	}
	if _, err := p.ReplaceBlockPayload("b-1", json.RawMessage(`{"text":"changed"}`), baseTime); !errors.Is(err, ErrArchived) {
		t.Errorf("ReplaceBlockPayload on an archived plan = %v, want ErrArchived", err)
	}
	if _, err := p.AnswerQuestion("b-1", "yes", baseTime); !errors.Is(err, ErrArchived) {
		t.Errorf("AnswerQuestion on an archived plan = %v, want ErrArchived", err)
	}
}

func TestArchivedPlanRefusesDecisions(t *testing.T) {
	p := archivablePlan(t)
	if err := p.Archive(baseTime); err != nil {
		t.Fatalf("archiving: %v", err)
	}

	if err := p.Publish(baseTime); !errors.Is(err, ErrArchived) {
		t.Errorf("Publish on an archived plan = %v, want ErrArchived", err)
	}
	if err := p.Approve("u-2", baseTime); !errors.Is(err, ErrArchived) {
		t.Errorf("Approve on an archived plan = %v, want ErrArchived", err)
	}
}

// Deleting is destructive, so it is gated on archiving first: two deliberate
// steps rather than one click that takes a plan out of the record.
func TestDeletableOnlyWhenArchived(t *testing.T) {
	p := archivablePlan(t)
	if p.CanDelete() {
		t.Error("an unarchived plan reports itself deletable")
	}
	if err := p.Archive(baseTime); err != nil {
		t.Fatalf("archiving: %v", err)
	}
	if !p.CanDelete() {
		t.Error("an archived plan does not report itself deletable")
	}
}

func TestUnarchiveRejectsAPlanThatIsNotArchived(t *testing.T) {
	p := archivablePlan(t)
	if err := p.Unarchive(baseTime); err == nil {
		t.Error("Unarchive on a live plan returned no error")
	}
}
