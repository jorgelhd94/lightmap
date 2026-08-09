package app

import (
	"context"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/process"
)

// ProcessSummary is what the picker needs, without loading any state machine.
type ProcessSummary struct {
	ID         string
	ProjectID  string
	Name       string
	Entity     string
	StateCount int
	FlowCount  int
	UpdatedAt  time.Time
}

type ProcessRepository interface {
	Create(ctx context.Context, p *process.Process) error
	Get(ctx context.Context, id string) (*process.Process, error)
	List(ctx context.Context, projectID string) ([]ProcessSummary, error)
	Delete(ctx context.Context, id string) error
}

// ProcessService owns the lifecycles of a project. Like a flow it reports what the code does and
// proposes nothing, so there is no review here either.
type ProcessService struct {
	processes ProcessRepository
	projects  ProjectRepository
	clock     Clock
	ids       IDGenerator
	baseURL   string
}

func NewProcessService(processes ProcessRepository, projects ProjectRepository, clock Clock, ids IDGenerator, baseURL string) *ProcessService {
	return &ProcessService{processes: processes, projects: projects, clock: clock, ids: ids, baseURL: baseURL}
}

func (s *ProcessService) CreateProcess(ctx context.Context, d process.Draft) (*process.Process, error) {
	if _, err := s.projects.Get(ctx, d.ProjectID); err != nil {
		return nil, err
	}
	p, err := process.New(d, s.ids.NewID(), s.ids.NewID, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.processes.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ProcessService) GetProcess(ctx context.Context, id string) (*process.Process, error) {
	return s.processes.Get(ctx, id)
}

func (s *ProcessService) ListProcesses(ctx context.Context, projectID string) ([]ProcessSummary, error) {
	return s.processes.List(ctx, projectID)
}

func (s *ProcessService) DeleteProcess(ctx context.Context, id string) error {
	return s.processes.Delete(ctx, id)
}

func (s *ProcessService) ProcessURL(id string) string {
	if s.baseURL == "" {
		return "/processes/" + id
	}
	return s.baseURL + "/processes/" + id
}
