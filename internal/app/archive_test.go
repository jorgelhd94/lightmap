package app

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
)

func TestDeleteRefusesAPlanThatIsNotArchived(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	p := h.createPublished(t)

	err := h.svc.DeletePlan(ctx, p.ID)
	if !errors.Is(err, plan.ErrNotArchived) {
		t.Fatalf("DeletePlan on a live plan = %v, want ErrNotArchived", err)
	}
	if _, err := h.svc.GetPlan(ctx, p.ID); err != nil {
		t.Errorf("plan disappeared despite the refusal: %v", err)
	}
}

func TestArchiveThenDelete(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	p := h.createPublished(t)

	archived, err := h.svc.ArchivePlan(ctx, p.ID)
	if err != nil {
		t.Fatalf("archiving: %v", err)
	}
	if !archived.IsArchived() {
		t.Fatal("plan is not archived after ArchivePlan")
	}

	if err := h.svc.DeletePlan(ctx, p.ID); err != nil {
		t.Fatalf("deleting an archived plan: %v", err)
	}
	if _, err := h.svc.GetPlan(ctx, p.ID); err == nil {
		t.Error("plan still readable after DeletePlan")
	}
}

// Archived plans leave the default list without being gone, which is the whole
// point of archiving rather than deleting.
func TestArchivedPlansLeaveTheDefaultList(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	p := h.createPublished(t)

	if _, err := h.svc.ArchivePlan(ctx, p.ID); err != nil {
		t.Fatalf("archiving: %v", err)
	}

	live, err := h.svc.ListPlans(ctx, PlanFilter{})
	if err != nil {
		t.Fatalf("listing: %v", err)
	}
	if len(live.Items) != 0 {
		t.Errorf("default list returned %d plans, want 0", len(live.Items))
	}

	putAway, err := h.svc.ListPlans(ctx, PlanFilter{Archived: true})
	if err != nil {
		t.Fatalf("listing archived: %v", err)
	}
	if len(putAway.Items) != 1 {
		t.Fatalf("archived list returned %d plans, want 1", len(putAway.Items))
	}
	if putAway.Items[0].ArchivedAt == nil {
		t.Error("archived summary carries no ArchivedAt")
	}
}

func TestUnarchiveBringsThePlanBack(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	p := h.createPublished(t)

	if _, err := h.svc.ArchivePlan(ctx, p.ID); err != nil {
		t.Fatalf("archiving: %v", err)
	}
	restored, err := h.svc.UnarchivePlan(ctx, p.ID)
	if err != nil {
		t.Fatalf("unarchiving: %v", err)
	}
	if restored.IsArchived() {
		t.Error("plan is still archived after UnarchivePlan")
	}
	if restored.Status != p.Status {
		t.Errorf("status = %q after the round trip, want %q", restored.Status, p.Status)
	}

	live, err := h.svc.ListPlans(ctx, PlanFilter{})
	if err != nil {
		t.Fatalf("listing: %v", err)
	}
	if len(live.Items) != 1 {
		t.Errorf("default list returned %d plans, want 1", len(live.Items))
	}
}
