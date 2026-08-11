package app

import (
	"context"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/flow"
	"github.com/jorgelhd94/lightmap/internal/domain/trace"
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
	Replace(ctx context.Context, f *flow.Flow, changes []trace.Change) error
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

// UpdateFlow re-records a flow in place and reports what moved. Keeping the id is the point: a
// lifecycle transition names this flow, the sidebar links to it, and someone has the URL open.
func (s *FlowService) UpdateFlow(ctx context.Context, id string, d flow.Draft) (*flow.Flow, []trace.Change, error) {
	before, err := s.flows.Get(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	// A re-trace speaks for the flow it replaces, so what it does not restate is inherited rather
	// than lost — an agent correcting one segment should not have to resend the project.
	if d.ProjectID == "" {
		d.ProjectID = before.ProjectID
	}
	if d.ProcessID == "" {
		d.ProcessID = before.ProcessID
	}
	if d.Key == "" {
		d.Key = before.Key
	}

	now := s.clock.Now()
	after, err := flow.New(d, id, s.ids.NewID, now)
	if err != nil {
		return nil, nil, err
	}
	after.CreatedAt = before.CreatedAt

	changes := flow.Diff(before, after, now, s.ids.NewID)
	if err := s.flows.Replace(ctx, after, changes); err != nil {
		return nil, nil, err
	}
	return after, changes, nil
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

// TraceChangeRepository is the record of what each re-recording moved, for both subjects.
type TraceChangeRepository interface {
	Latest(ctx context.Context, subject trace.Subject, subjectID string, at time.Time) ([]trace.Change, error)
}
