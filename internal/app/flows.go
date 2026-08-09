package app

import (
	"context"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/flow"
)

// FlowSummary is what the picker needs: enough to choose a flow without loading its graph.
type FlowSummary struct {
	ID        string
	ProjectID string
	ProcessID string
	Key       string
	Name      string
	Entry     string
	NodeCount int
	UpdatedAt time.Time
}

type FlowRepository interface {
	Create(ctx context.Context, f *flow.Flow) error
	Get(ctx context.Context, id string) (*flow.Flow, error)
	List(ctx context.Context, projectID string) ([]FlowSummary, error)
	Delete(ctx context.Context, id string) error
}

// FlowService owns the traced processes of a project. A flow has no review lifecycle: it reports
// what the code does, and the only decision anyone makes about it is whether to re-trace it.
type FlowService struct {
	flows    FlowRepository
	projects ProjectRepository
	clock    Clock
	ids      IDGenerator
	baseURL  string
}

func NewFlowService(flows FlowRepository, projects ProjectRepository, clock Clock, ids IDGenerator, baseURL string) *FlowService {
	return &FlowService{flows: flows, projects: projects, clock: clock, ids: ids, baseURL: baseURL}
}

func (s *FlowService) CreateFlow(ctx context.Context, d flow.Draft) (*flow.Flow, error) {
	if _, err := s.projects.Get(ctx, d.ProjectID); err != nil {
		return nil, err
	}

	f, err := flow.New(d, s.ids.NewID(), s.ids.NewID, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.flows.Create(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *FlowService) GetFlow(ctx context.Context, id string) (*flow.Flow, error) {
	return s.flows.Get(ctx, id)
}

func (s *FlowService) ListFlows(ctx context.Context, projectID string) ([]FlowSummary, error) {
	return s.flows.List(ctx, projectID)
}

func (s *FlowService) DeleteFlow(ctx context.Context, id string) error {
	return s.flows.Delete(ctx, id)
}

func (s *FlowService) FlowURL(id string) string {
	if s.baseURL == "" {
		return "/flows/" + id
	}
	return s.baseURL + "/flows/" + id
}
