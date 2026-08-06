package app

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/project"
)

type fixedClock struct {
	mu  sync.Mutex
	now time.Time
}

func newClock() *fixedClock {
	return &fixedClock{now: time.Date(2026, 8, 2, 10, 0, 0, 0, time.UTC)}
}

func (c *fixedClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(time.Second)
	return c.now
}

type seqIDs struct {
	mu sync.Mutex
	n  int
}

func (g *seqIDs) NewID() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.n++
	return fmt.Sprintf("id-%03d", g.n)
}

type memPlans struct {
	items map[string]*plan.Plan
}

func newMemPlans() *memPlans { return &memPlans{items: map[string]*plan.Plan{}} }

func (r *memPlans) Create(_ context.Context, p *plan.Plan) error {
	if _, exists := r.items[p.ID]; exists {
		return fmt.Errorf("plan %q already exists", p.ID)
	}
	r.items[p.ID] = clonePlan(p)
	return nil
}

func (r *memPlans) Get(_ context.Context, id string) (*plan.Plan, error) {
	p, ok := r.items[id]
	if !ok {
		return nil, plan.ErrNotFound
	}
	return clonePlan(p), nil
}

func (r *memPlans) Save(_ context.Context, p *plan.Plan) error {
	if _, ok := r.items[p.ID]; !ok {
		return plan.ErrNotFound
	}
	r.items[p.ID] = clonePlan(p)
	return nil
}

func (r *memPlans) Delete(_ context.Context, id string) error {
	if _, ok := r.items[id]; !ok {
		return plan.ErrNotFound
	}
	delete(r.items, id)
	return nil
}

func (r *memPlans) List(_ context.Context, f PlanFilter) ([]PlanSummary, error) {
	var out []PlanSummary
	for _, p := range r.items {
		if f.ProjectID != "" && p.ProjectID != f.ProjectID {
			continue
		}
		if p.IsArchived() != f.Archived {
			continue
		}
		if len(f.Statuses) > 0 && !containsStatus(f.Statuses, p.Status) {
			continue
		}
		if f.Query != "" && !strings.Contains(strings.ToLower(p.Title), strings.ToLower(f.Query)) {
			continue
		}
		out = append(out, PlanSummary{
			ID:         p.ID,
			ProjectID:  p.ProjectID,
			Title:      p.Title,
			Status:     p.Status,
			CreatedBy:  p.CreatedBy,
			BlockCount: len(p.Blocks),
			CreatedAt:  p.CreatedAt,
			UpdatedAt:  p.UpdatedAt,
			ArchivedAt: p.ArchivedAt,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

func containsStatus(list []plan.Status, s plan.Status) bool {
	for _, candidate := range list {
		if candidate == s {
			return true
		}
	}
	return false
}

func clonePlan(p *plan.Plan) *plan.Plan {
	copied := *p
	copied.Blocks = append([]plan.Block(nil), p.Blocks...)
	return &copied
}

type memComments struct {
	items map[string]*plan.Comment
	order []string
}

func newMemComments() *memComments { return &memComments{items: map[string]*plan.Comment{}} }

func (r *memComments) Add(_ context.Context, c *plan.Comment) error {
	copied := *c
	r.items[c.ID] = &copied
	r.order = append(r.order, c.ID)
	return nil
}

func (r *memComments) Get(_ context.Context, id string) (*plan.Comment, error) {
	c, ok := r.items[id]
	if !ok {
		return nil, plan.ErrNotFound
	}
	copied := *c
	return &copied, nil
}

func (r *memComments) Save(_ context.Context, c *plan.Comment) error {
	if _, ok := r.items[c.ID]; !ok {
		return plan.ErrNotFound
	}
	copied := *c
	r.items[c.ID] = &copied
	return nil
}

func (r *memComments) Delete(_ context.Context, id string) error {
	if _, ok := r.items[id]; !ok {
		return plan.ErrNotFound
	}
	delete(r.items, id)
	r.order = slices.DeleteFunc(r.order, func(candidate string) bool { return candidate == id })
	return nil
}

func (r *memComments) List(_ context.Context, f CommentFilter) ([]plan.Comment, error) {
	var out []plan.Comment
	for _, id := range r.order {
		c := r.items[id]
		if f.PlanID != "" && c.PlanID != f.PlanID {
			continue
		}
		if f.OnlyUnresolved && c.Resolved {
			continue
		}
		if f.Since != nil && !c.CreatedAt.After(*f.Since) {
			continue
		}
		out = append(out, *c)
	}
	return out, nil
}

type memProjects struct {
	items map[string]*project.Project
}

func newMemProjects() *memProjects { return &memProjects{items: map[string]*project.Project{}} }

func (r *memProjects) Create(_ context.Context, s *project.Project) error {
	copied := *s
	r.items[s.ID] = &copied
	return nil
}

func (r *memProjects) Get(_ context.Context, id string) (*project.Project, error) {
	s, ok := r.items[id]
	if !ok {
		return nil, project.ErrNotFound
	}
	copied := *s
	return &copied, nil
}

func (r *memProjects) Save(_ context.Context, p *project.Project) error {
	if _, ok := r.items[p.ID]; !ok {
		return project.ErrNotFound
	}
	copied := *p
	r.items[p.ID] = &copied
	return nil
}

func (r *memProjects) Delete(_ context.Context, id string) error {
	if _, ok := r.items[id]; !ok {
		return project.ErrNotFound
	}
	delete(r.items, id)
	return nil
}

func (r *memProjects) List(_ context.Context) ([]project.Project, error) {
	out := make([]project.Project, 0, len(r.items))
	for _, s := range r.items {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

type memChanges struct {
	mu      sync.Mutex
	records []plan.Change
}

func newMemChanges() *memChanges { return &memChanges{} }

// Folds like the SQLite repository does, or a test would prove something the product does not do.
func (m *memChanges) Append(_ context.Context, since *time.Time, changes []plan.Change) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, c := range changes {
		folded := false
		for i := range m.records {
			r := &m.records[i]
			if r.PlanID != c.PlanID || r.Kind != c.Kind ||
				r.BlockID != c.BlockID || r.Field != c.Field {
				continue
			}
			if since != nil && !r.CreatedAt.After(*since) {
				continue
			}
			r.After, r.CreatedAt = c.After, c.CreatedAt
			folded = true
			break
		}
		if !folded {
			m.records = append(m.records, c)
		}
	}
	return nil
}

func (m *memChanges) Since(_ context.Context, planID string, since *time.Time) ([]plan.Change, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []plan.Change{}
	for _, c := range m.records {
		if c.PlanID != planID || (since != nil && !c.CreatedAt.After(*since)) {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}
