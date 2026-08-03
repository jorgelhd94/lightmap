package app

import (
	"context"
	"time"

	"github.com/jorgelhd94/lighten/internal/domain/plan"
	"github.com/jorgelhd94/lighten/internal/domain/source"
	"github.com/jorgelhd94/lighten/internal/domain/user"
)

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() string
}

type PlanFilter struct {
	SourceID string
	Statuses []plan.Status
	Query    string
	// Archived plans are out of the way by default; asking for them is a
	// deliberate act, both in the UI and over MCP.
	Archived bool
	Limit    int
	Offset   int
}

// PlanSummary is what the list view needs; loading whole plans to render a list
// is the kind of waste this project exists to avoid.
type PlanSummary struct {
	ID                 string
	SourceID           string
	SourceName         string
	Title              string
	Status             plan.Status
	CreatedBy          string
	CreatedByName      string
	StepCount          int
	OpenQuestions      int
	UnresolvedComments int
	HighestRisk        plan.Risk
	CreatedAt          time.Time
	UpdatedAt          time.Time
	ArchivedAt         *time.Time
}

type CommentFilter struct {
	PlanID         string
	OnlyUnresolved bool
	Since          *time.Time
	Limit          int
}

type PlanRepository interface {
	Create(ctx context.Context, p *plan.Plan) error
	Get(ctx context.Context, id string) (*plan.Plan, error)
	Save(ctx context.Context, p *plan.Plan) error
	List(ctx context.Context, f PlanFilter) ([]PlanSummary, error)
	// Delete removes the plan and everything anchored to it. The use case, not
	// the repository, is what enforces that it was archived first.
	Delete(ctx context.Context, id string) error
}

type CommentRepository interface {
	Add(ctx context.Context, c *plan.Comment) error
	Get(ctx context.Context, id string) (*plan.Comment, error)
	Save(ctx context.Context, c *plan.Comment) error
	List(ctx context.Context, f CommentFilter) ([]plan.Comment, error)
}

type SourceRepository interface {
	Create(ctx context.Context, s *source.Source) error
	Get(ctx context.Context, id string) (*source.Source, error)
	List(ctx context.Context) ([]source.Source, error)
}

type UserRepository interface {
	Create(ctx context.Context, u *user.User) error
	Get(ctx context.Context, id string) (*user.User, error)
	GetByLogin(ctx context.Context, login string) (*user.User, error)
	List(ctx context.Context) ([]user.User, error)
}
