package plan

import (
	"fmt"
	"time"
)

// PlanPatch carries what a reviewer can change about the plan itself, in place.
type PlanPatch struct {
	Title   *string
	Summary *string
}

func (p PlanPatch) isEmpty() bool { return p.Title == nil && p.Summary == nil }

// UpdateDetails rewrites the plan's own prose. The budgets come from the same Draft validation
// create_plan runs, so a reviewer and an agent are held to the same limits.
func (p *Plan) UpdateDetails(patch PlanPatch, now time.Time) error {
	if err := p.assertLive(); err != nil {
		return err
	}
	if !p.Status.AllowsEditing() {
		return fmt.Errorf("%w: %s", ErrNotEditable, p.Status)
	}
	if patch.isEmpty() {
		return newFieldError("patch", "must change the title or the summary", nil)
	}

	draft := p.toDraft()
	if patch.Title != nil {
		draft.Title = *patch.Title
	}
	if patch.Summary != nil {
		draft.Summary = *patch.Summary
	}
	if err := draft.Validate(); err != nil {
		return err
	}

	p.Title = draft.Title
	p.Summary = draft.Summary
	p.UpdatedAt = now
	return nil
}
