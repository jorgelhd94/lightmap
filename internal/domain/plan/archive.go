package plan

import (
	"fmt"
	"time"
)

// IsArchived reports whether the plan has been put away.
//
// Archiving is deliberately orthogonal to Status: a plan carries the decision
// that was made about it, so an approved plan that gets archived is still an
// approved plan. What archiving changes is visibility and mutability, never the
// review outcome.
func (p *Plan) IsArchived() bool { return p.ArchivedAt != nil }

// Archive is idempotent: archiving an archived plan keeps the original moment,
// which is what a reviewer reading "archived 3 weeks ago" expects.
func (p *Plan) Archive(now time.Time) error {
	if p.IsArchived() {
		return nil
	}
	archivedAt := now
	p.ArchivedAt = &archivedAt
	p.UpdatedAt = now
	return nil
}

func (p *Plan) Unarchive(now time.Time) error {
	if !p.IsArchived() {
		return fmt.Errorf("%w: plan is not archived", ErrValidation)
	}
	p.ArchivedAt = nil
	p.UpdatedAt = now
	return nil
}

// CanDelete gates the only destructive operation in the product on a prior,
// separate decision to archive.
func (p *Plan) CanDelete() bool { return p.IsArchived() }

// assertLive is the guard every mutation shares: an archived plan is frozen
// whatever its status says.
func (p *Plan) assertLive() error {
	if p.IsArchived() {
		return fmt.Errorf("%w: unarchive it first", ErrArchived)
	}
	return nil
}
