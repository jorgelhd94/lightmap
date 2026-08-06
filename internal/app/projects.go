package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/jorgelhd94/lightmap/internal/domain/project"
)

type ProjectService struct {
	projects ProjectRepository
	plans    PlanRepository
	clock    Clock
	ids      IDGenerator
}

func NewProjectService(projects ProjectRepository, plans PlanRepository, clock Clock, ids IDGenerator) *ProjectService {
	return &ProjectService{projects: projects, plans: plans, clock: clock, ids: ids}
}

func (s *ProjectService) List(ctx context.Context) ([]project.Project, error) {
	return s.projects.List(ctx)
}

func (s *ProjectService) Get(ctx context.Context, id string) (*project.Project, error) {
	return s.projects.Get(ctx, id)
}

type SaveProjectInput struct {
	Name        string
	Description string
	Repo        string
}

func (s *ProjectService) Create(ctx context.Context, in SaveProjectInput) (*project.Project, error) {
	created, err := project.New(project.NewParams{
		ID:          s.ids.NewID(),
		Name:        in.Name,
		Description: in.Description,
		Repo:        in.Repo,
		Now:         s.clock.Now(),
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrValidation, err)
	}
	if err := s.projects.Create(ctx, created); err != nil {
		return nil, err
	}
	return created, nil
}

func (s *ProjectService) Update(ctx context.Context, id string, in SaveProjectInput) (*project.Project, error) {
	existing, err := s.projects.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := existing.Update(in.Name, in.Description, in.Repo, s.clock.Now()); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrValidation, err)
	}
	if err := s.projects.Save(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// Delete refuses a project that still holds plans. Cascading would take the review record with it,
// and a project is cheap to keep — the two-step is the same shape as archiving a plan before it dies.
func (s *ProjectService) Delete(ctx context.Context, id string) error {
	if _, err := s.projects.Get(ctx, id); err != nil {
		return err
	}
	plans, err := s.plans.List(ctx, PlanFilter{ProjectID: id, Limit: 1})
	if err != nil {
		return err
	}
	if len(plans) > 0 {
		return fmt.Errorf("%w: the project still has plans; move or delete them first", ErrValidation)
	}
	return s.projects.Delete(ctx, id)
}

// Match is what an agent gets back when it asks which project it is standing in.
type Match struct {
	Project *project.Project
	// Confident is true only when the repository itself matched. A name that merely looks alike is
	// not enough to file a plan under: two checkouts can share a folder name.
	Confident bool
	// Candidates is everything that exists, for the agent to put in front of the human when it
	// cannot tell on its own.
	Candidates []project.Project
}

// Resolve identifies the project for a repository without ever creating one. Creating is a separate,
// deliberate call, because a plan filed under a project nobody meant to make is worse than a question.
func (s *ProjectService) Resolve(ctx context.Context, repo, name string) (Match, error) {
	existing, err := s.projects.List(ctx)
	if err != nil {
		return Match{}, err
	}
	match := Match{Candidates: existing}

	for i, candidate := range existing {
		if project.SameRepository(candidate.Repo, repo) {
			match.Project, match.Confident = &existing[i], true
			return match, nil
		}
	}
	// A name match is a suggestion, not an answer: it comes back unconfident so the agent asks.
	for i, candidate := range existing {
		if strings.EqualFold(strings.TrimSpace(candidate.Name), strings.TrimSpace(name)) && name != "" {
			match.Project = &existing[i]
			return match, nil
		}
	}
	return match, nil
}
