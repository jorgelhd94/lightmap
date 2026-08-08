package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/project"
)

type PlanService struct {
	plans    PlanRepository
	comments CommentRepository
	sources  ProjectRepository
	changes  ChangeRepository
	clock    Clock
	ids      IDGenerator
	baseURL  string
}

func NewPlanService(
	plans PlanRepository,
	comments CommentRepository,
	sources ProjectRepository,
	changes ChangeRepository,
	clock Clock,
	ids IDGenerator,
	baseURL string,
) *PlanService {
	return &PlanService{
		plans:    plans,
		comments: comments,
		sources:  sources,
		changes:  changes,
		clock:    clock,
		ids:      ids,
		baseURL:  strings.TrimRight(baseURL, "/"),
	}
}

type CreatePlanInput struct {
	ProjectID    string
	Title        string
	Summary      string
	Language     string
	Blocks       []plan.BlockDraft
	CreatedBy    string
	AgentSession string
	Publish      bool
}

func (s *PlanService) CreatePlan(ctx context.Context, in CreatePlanInput) (*plan.Plan, error) {
	if _, err := s.resolveProject(ctx, in.ProjectID); err != nil {
		return nil, err
	}

	draft := plan.Draft{
		ProjectID: in.ProjectID,
		Title:     in.Title,
		Summary:   in.Summary,
		Language:  in.Language,
		Blocks:    in.Blocks,
	}
	now := s.clock.Now()
	p, err := plan.NewPlan(draft, plan.NewPlanParams{
		ID:           s.ids.NewID(),
		CreatedBy:    in.CreatedBy,
		AgentSession: in.AgentSession,
		Now:          now,
		MintBlockID:  s.ids.NewID,
	})
	if err != nil {
		return nil, err
	}
	if in.Publish {
		if err := p.Publish(now); err != nil {
			return nil, err
		}
	}
	if err := s.plans.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *PlanService) GetPlan(ctx context.Context, id string) (*plan.Plan, error) {
	p, err := s.plans.Get(ctx, id)
	if err != nil {
		if errors.Is(err, plan.ErrNotFound) {
			return nil, notFound("plan", id)
		}
		return nil, err
	}
	return p, nil
}

// ListPlans answers with a page and how many plans it was cut from, so the caller can say so
// rather than stopping at fifty and looking complete.
func (s *PlanService) ListPlans(ctx context.Context, f PlanFilter) (PlanPage, error) {
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 50
	}
	items, err := s.plans.List(ctx, f)
	if err != nil {
		return PlanPage{}, err
	}
	total, err := s.plans.Count(ctx, f)
	if err != nil {
		return PlanPage{}, err
	}
	return PlanPage{Items: items, Total: total}, nil
}

// PlanCounts is what the navigation reads instead of counting a list it also had to download.
func (s *PlanService) PlanCounts(ctx context.Context, projectID string) (PlanCounts, error) {
	return s.plans.Counts(ctx, projectID)
}

func (s *PlanService) PublishPlan(ctx context.Context, id string) (*plan.Plan, error) {
	p, err := s.GetPlan(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := p.Publish(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.plans.Save(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

type Decision string

const (
	DecisionApprove        Decision = "approve"
	DecisionRequestChanges Decision = "request_changes"
	DecisionReject         Decision = "reject"
	DecisionDone           Decision = "done"
)

func (s *PlanService) Decide(ctx context.Context, planID string, decision Decision, actorID string) (*plan.Plan, error) {
	p, err := s.GetPlan(ctx, planID)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()

	switch decision {
	case DecisionApprove:
		err = p.Approve(actorID, now)
	case DecisionRequestChanges:
		err = p.RequestChanges(actorID, now)
	case DecisionReject:
		err = p.Reject(actorID, now)
	case DecisionDone:
		err = p.MarkDone(actorID, now)
	default:
		return nil, fmt.Errorf("%w: unknown decision %q", ErrValidation, string(decision))
	}
	if err != nil {
		return nil, err
	}

	if err := s.plans.Save(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *PlanService) ArchivePlan(ctx context.Context, id string) (*plan.Plan, error) {
	p, err := s.GetPlan(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := p.Archive(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.plans.Save(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *PlanService) UnarchivePlan(ctx context.Context, id string) (*plan.Plan, error) {
	p, err := s.GetPlan(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := p.Unarchive(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.plans.Save(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *PlanService) DeletePlan(ctx context.Context, id string) error {
	p, err := s.GetPlan(ctx, id)
	if err != nil {
		return err
	}
	if !p.CanDelete() {
		return fmt.Errorf("%w: %w", ErrValidation, plan.ErrNotArchived)
	}
	return s.plans.Delete(ctx, id)
}

func (s *PlanService) MovePlan(ctx context.Context, planID, sourceID string) (*plan.Plan, error) {
	if _, err := s.resolveProject(ctx, sourceID); err != nil {
		return nil, err
	}
	p, err := s.GetPlan(ctx, planID)
	if err != nil {
		return nil, err
	}
	if err := p.MoveTo(sourceID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.plans.Save(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// ChangesSinceReview reports what the agent did after the reviewer last decided on the plan.
func (s *PlanService) ChangesSinceReview(ctx context.Context, p *plan.Plan) ([]plan.Change, error) {
	return s.changes.Since(ctx, p.ID, p.DecidedAt)
}

func (s *PlanService) UpdateBlockPayload(ctx context.Context, planID, blockID string, payload json.RawMessage) (*plan.Plan, *plan.Block, error) {
	p, err := s.GetPlan(ctx, planID)
	if err != nil {
		return nil, nil, err
	}
	before := p.Clone()
	block, err := p.ReplaceBlockPayload(blockID, payload, s.clock.Now())
	if err != nil {
		return nil, nil, err
	}
	if err := s.saveWithChanges(ctx, before, p); err != nil {
		return nil, nil, err
	}
	return p, block, nil
}

// UpdateBlocks revises a plan's blocks surgically, where a document write replaces all of them.
func (s *PlanService) UpdateBlocks(ctx context.Context, planID string, patch plan.BlockPatch) (*plan.Plan, error) {
	p, err := s.GetPlan(ctx, planID)
	if err != nil {
		return nil, err
	}
	before := p.Clone()
	if err := p.UpdateBlocks(patch, s.ids.NewID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.saveWithChanges(ctx, before, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *PlanService) UpdateDetails(ctx context.Context, planID string, patch plan.PlanPatch) (*plan.Plan, error) {
	p, err := s.GetPlan(ctx, planID)
	if err != nil {
		return nil, err
	}
	before := p.Clone()
	if err := p.UpdateDetails(patch, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.saveWithChanges(ctx, before, p); err != nil {
		return nil, err
	}
	return p, nil
}

// UpdatePlanFromMarkdown applies the document a reviewer edited by hand.
func (s *PlanService) UpdatePlanFromMarkdown(ctx context.Context, planID, markdown string) (*plan.Plan, error) {
	doc, err := plan.ParseMarkdown(markdown)
	if err != nil {
		return nil, err
	}
	p, err := s.GetPlan(ctx, planID)
	if err != nil {
		return nil, err
	}
	// The frontmatter id is what stops one plan's document from overwriting another.
	if doc.PlanID != p.ID {
		return nil, fmt.Errorf("%w: this document belongs to plan %s", ErrValidation, doc.PlanID)
	}

	return s.applyDocument(ctx, p, doc)
}

// UpdateDocument is the whole-document write the editor uses. A revision the caller did not load
// means someone else saved in between, and overwriting it silently is the one thing a review
// tool must not do.
func (s *PlanService) UpdateDocument(ctx context.Context, planID string, doc *plan.Document, revision int) (*plan.Plan, error) {
	p, err := s.GetPlan(ctx, planID)
	if err != nil {
		return nil, err
	}
	if revision != p.Revision {
		return nil, fmt.Errorf("%w: the plan moved to revision %d while you were editing", plan.ErrStaleRevision, p.Revision)
	}
	return s.applyDocument(ctx, p, doc)
}

func (s *PlanService) applyDocument(ctx context.Context, p *plan.Plan, doc *plan.Document) (*plan.Plan, error) {
	before := p.Clone()
	if err := p.ApplyDocument(doc, s.ids.NewID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.saveWithChanges(ctx, before, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *PlanService) saveWithChanges(ctx context.Context, before, after *plan.Plan) error {
	if err := s.plans.Save(ctx, after); err != nil {
		return err
	}
	return s.changes.Append(ctx, after.DecidedAt, plan.Diff(before, after, s.clock.Now(), s.ids.NewID))
}

type AddCommentInput struct {
	PlanID   string
	BlockID  string
	AuthorID string
	Body     string
}

func (s *PlanService) AddComment(ctx context.Context, in AddCommentInput) (*plan.Comment, error) {
	p, err := s.GetPlan(ctx, in.PlanID)
	if err != nil {
		return nil, err
	}
	if err := assertBlockExists(p, in.BlockID); err != nil {
		return nil, err
	}

	c, err := plan.NewComment(plan.NewCommentParams{
		ID:       s.ids.NewID(),
		PlanID:   in.PlanID,
		BlockID:  in.BlockID,
		AuthorID: in.AuthorID,
		Body:     in.Body,
		Now:      s.clock.Now(),
	})
	if err != nil {
		return nil, err
	}
	if err := s.comments.Add(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *PlanService) ResolveComment(ctx context.Context, commentID, reply string) (*plan.Comment, error) {
	c, err := s.getComment(ctx, commentID)
	if err != nil {
		return nil, err
	}
	if err := c.Resolve(reply, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.comments.Save(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *PlanService) EditComment(ctx context.Context, commentID, body string) (*plan.Comment, error) {
	c, err := s.getComment(ctx, commentID)
	if err != nil {
		return nil, err
	}
	if err := c.Edit(body, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.comments.Save(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *PlanService) DeleteComment(ctx context.Context, commentID string) error {
	c, err := s.getComment(ctx, commentID)
	if err != nil {
		return err
	}
	if !c.CanEdit() {
		return plan.ErrCommentResolved
	}
	return s.comments.Delete(ctx, commentID)
}

func (s *PlanService) getComment(ctx context.Context, commentID string) (*plan.Comment, error) {
	c, err := s.comments.Get(ctx, commentID)
	if err != nil {
		if errors.Is(err, plan.ErrNotFound) {
			return nil, notFound("comment", commentID)
		}
		return nil, err
	}
	return c, nil
}

func (s *PlanService) ListComments(ctx context.Context, planID string) ([]plan.Comment, error) {
	if _, err := s.GetPlan(ctx, planID); err != nil {
		return nil, err
	}
	return s.comments.List(ctx, CommentFilter{PlanID: planID})
}

// OutdatedComments names the open threads whose block has changed since they were written. It
// reads the plan's whole history, not the changes since the last decision: a comment can outlive
// the decision that was taken while it was open.
func (s *PlanService) OutdatedComments(ctx context.Context, planID string, comments []plan.Comment) (map[string]bool, error) {
	changes, err := s.changes.Since(ctx, planID, nil)
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(comments))
	for _, c := range comments {
		if c.Outdated(changes) {
			out[c.ID] = true
		}
	}
	return out, nil
}

// Feedback is the agent-facing read: only what still needs acting on.
func (s *PlanService) Feedback(ctx context.Context, planID string, since *time.Time) ([]plan.Comment, error) {
	if _, err := s.GetPlan(ctx, planID); err != nil {
		return nil, err
	}
	return s.comments.List(ctx, CommentFilter{PlanID: planID, OnlyUnresolved: true, Since: since})
}

func (s *PlanService) PlanURL(planID string) string {
	if s.baseURL == "" {
		return "/plans/" + planID
	}
	return s.baseURL + "/plans/" + planID
}

func (s *PlanService) resolveProject(ctx context.Context, id string) (*project.Project, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: project_id must not be empty", ErrValidation)
	}
	src, err := s.sources.Get(ctx, id)
	if err != nil {
		if errors.Is(err, project.ErrNotFound) {
			return nil, notFound("project", id)
		}
		return nil, err
	}
	return src, nil
}

func assertBlockExists(p *plan.Plan, blockID string) error {
	if blockID == "" {
		return nil
	}
	if _, ok := p.Block(blockID); !ok {
		return notFound("block", blockID)
	}
	return nil
}
