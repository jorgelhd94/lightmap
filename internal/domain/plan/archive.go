package plan

import (
	"fmt"
	"time"
)

func (p *Plan) IsArchived() bool { return p.ArchivedAt != nil }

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

func (p *Plan) CanDelete() bool { return p.IsArchived() }

func (p *Plan) assertLive() error {
	if p.IsArchived() {
		return fmt.Errorf("%w: unarchive it first", ErrArchived)
	}
	return nil
}
