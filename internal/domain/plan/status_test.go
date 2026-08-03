package plan

import "testing"

func TestStatusTransitions(t *testing.T) {
	cases := []struct {
		from    Status
		to      Status
		allowed bool
	}{
		{StatusDraft, StatusInReview, true},
		{StatusDraft, StatusRejected, true},
		{StatusDraft, StatusApproved, false},
		{StatusDraft, StatusDone, false},

		{StatusInReview, StatusApproved, true},
		{StatusInReview, StatusChangesRequested, true},
		{StatusInReview, StatusRejected, true},
		{StatusInReview, StatusDraft, false},
		{StatusInReview, StatusDone, false},

		{StatusChangesRequested, StatusInReview, true},
		{StatusChangesRequested, StatusRejected, true},
		{StatusChangesRequested, StatusApproved, false},

		{StatusApproved, StatusDone, true},
		{StatusApproved, StatusChangesRequested, true},
		{StatusApproved, StatusInReview, false},

		{StatusDone, StatusInReview, false},
		{StatusDone, StatusChangesRequested, false},
		{StatusRejected, StatusInReview, false},
		{StatusRejected, StatusDraft, false},
	}

	for _, c := range cases {
		err := c.from.CanTransitionTo(c.to)
		if c.allowed && err != nil {
			t.Errorf("%s -> %s: expected allowed, got %v", c.from, c.to, err)
		}
		if !c.allowed && err == nil {
			t.Errorf("%s -> %s: expected rejected, got nil", c.from, c.to)
		}
	}
}

func TestStatusTransitionToItselfIsRejected(t *testing.T) {
	for _, s := range AllStatuses() {
		if err := s.CanTransitionTo(s); err == nil {
			t.Errorf("%s -> %s: expected rejected", s, s)
		}
	}
}

func TestUnknownStatusIsInvalid(t *testing.T) {
	if err := Status("shipped").Validate(); err == nil {
		t.Fatal("expected unknown status to be invalid")
	}
	if err := StatusInReview.Validate(); err != nil {
		t.Fatalf("expected in_review to be valid, got %v", err)
	}
}

func TestAgentMayOnlyEditPlanBeforeApproval(t *testing.T) {
	editable := map[Status]bool{
		StatusDraft:            true,
		StatusChangesRequested: true,
		StatusInReview:         true,
		StatusApproved:         false,
		StatusDone:             false,
		StatusRejected:         false,
	}
	for status, want := range editable {
		if got := status.AllowsEditing(); got != want {
			t.Errorf("%s: AllowsEditing() = %v, want %v", status, got, want)
		}
	}
}

func TestOnlyApprovedStatusUnlocksImplementation(t *testing.T) {
	for _, s := range AllStatuses() {
		want := s == StatusApproved
		if got := s.UnlocksImplementation(); got != want {
			t.Errorf("%s: UnlocksImplementation() = %v, want %v", s, got, want)
		}
	}
}
