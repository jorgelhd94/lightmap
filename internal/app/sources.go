package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/jorgelhd94/lightmap/internal/domain/source"
)

type SourceService struct {
	sources SourceRepository
	clock   Clock
	ids     IDGenerator
}

func NewSourceService(sources SourceRepository, clock Clock, ids IDGenerator) *SourceService {
	return &SourceService{sources: sources, clock: clock, ids: ids}
}

func (s *SourceService) List(ctx context.Context) ([]source.Source, error) {
	return s.sources.List(ctx)
}

func (s *SourceService) Get(ctx context.Context, id string) (*source.Source, error) {
	return s.sources.Get(ctx, id)
}

type EnsureSourceInput struct {
	Name     string
	Location string
	Kind     source.Kind
}

// Ensure resolves the source for a repository the agent describes, creating it the first time.
func (s *SourceService) Ensure(ctx context.Context, in EnsureSourceInput) (*source.Source, bool, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, false, fmt.Errorf("%w: name: must not be empty", ErrValidation)
	}

	existing, err := s.sources.List(ctx)
	if err != nil {
		return nil, false, err
	}
	if match := findSource(existing, name, in.Location); match != nil {
		return match, false, nil
	}

	kind := in.Kind
	if kind == "" {
		kind = source.KindPlaceholder
	}
	created, err := source.New(source.NewParams{
		ID:       s.ids.NewID(),
		Kind:     kind,
		Name:     name,
		Location: in.Location,
		Now:      s.clock.Now(),
	})
	if err != nil {
		return nil, false, fmt.Errorf("%w: %w", ErrValidation, err)
	}
	if err := s.sources.Create(ctx, created); err != nil {
		return nil, false, err
	}
	return created, true, nil
}

// The clone URL identifies a repository; the name is only a fallback for a checkout without one.
func findSource(existing []source.Source, name, location string) *source.Source {
	for i, candidate := range existing {
		if source.SameRepository(candidate.Location, location) {
			return &existing[i]
		}
	}
	for i, candidate := range existing {
		if strings.EqualFold(strings.TrimSpace(candidate.Name), name) {
			return &existing[i]
		}
	}
	return nil
}
