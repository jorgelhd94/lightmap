package app

import (
	"context"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/source"
	"github.com/jorgelhd94/lightmap/internal/domain/user"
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
	Archived bool
	Limit    int
	Offset   int
}

// PlanSummary is what the list view needs; loading whole plans to render a list is wasteful.
type PlanSummary struct {
	ID                 string
	SourceID           string
	SourceName         string
	Title              string
	Status             plan.Status
	CreatedBy          string
	CreatedByName      string
	BlockCount         int
	OpenQuestions      int
	UnresolvedComments int
	// nil when the plan states no risk at all: an absent assessment must not read as low.
	// The loudest warning or danger callout in the plan, if it has one.
	Alert *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ArchivedAt  *time.Time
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
	Delete(ctx context.Context, id string) error
}

type ChangeRepository interface {
	// since bounds the fold: only rows the reviewer has not seen yet may be collapsed into.
	Append(ctx context.Context, since *time.Time, changes []plan.Change) error
	Since(ctx context.Context, planID string, since *time.Time) ([]plan.Change, error)
}

type CommentRepository interface {
	Add(ctx context.Context, c *plan.Comment) error
	Get(ctx context.Context, id string) (*plan.Comment, error)
	Save(ctx context.Context, c *plan.Comment) error
	Delete(ctx context.Context, id string) error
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
