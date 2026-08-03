package plan

import (
	"fmt"
	"slices"
)

type Status string

const (
	StatusDraft            Status = "draft"
	StatusInReview         Status = "in_review"
	StatusChangesRequested Status = "changes_requested"
	StatusApproved         Status = "approved"
	StatusDone             Status = "done"
	StatusRejected         Status = "rejected"
)

func AllStatuses() []Status {
	return []Status{StatusDraft, StatusInReview, StatusChangesRequested, StatusApproved, StatusDone, StatusRejected}
}

var allowedTransitions = map[Status][]Status{
	StatusDraft:            {StatusInReview, StatusRejected},
	StatusInReview:         {StatusApproved, StatusChangesRequested, StatusRejected},
	StatusChangesRequested: {StatusInReview, StatusRejected},
	StatusApproved:         {StatusDone, StatusChangesRequested},
	StatusDone:             {},
	StatusRejected:         {},
}

func ParseStatus(raw string) (Status, error) {
	s := Status(raw)
	if err := s.Validate(); err != nil {
		return "", err
	}
	return s, nil
}

func (s Status) Validate() error {
	if _, ok := allowedTransitions[s]; !ok {
		return fmt.Errorf("%w: %q", ErrInvalidStatus, string(s))
	}
	return nil
}

func (s Status) CanTransitionTo(to Status) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if err := to.Validate(); err != nil {
		return err
	}
	if slices.Contains(allowedTransitions[s], to) {
		return nil
	}
	return fmt.Errorf("%w: %s -> %s", ErrTransitionDenied, s, to)
}

// AllowsEditing reports whether the agent may still rewrite the plan. Editing an
// approved plan would make the approval meaningless, so it is refused.
func (s Status) AllowsEditing() bool {
	return s == StatusDraft || s == StatusInReview || s == StatusChangesRequested
}

func (s Status) UnlocksImplementation() bool { return s == StatusApproved }

func (s Status) IsTerminal() bool { return s == StatusDone || s == StatusRejected }
