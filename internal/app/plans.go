package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/source"
)

type PlanService struct {
	plans    PlanRepository
	comments CommentRepository
	sources  SourceRepository
	changes  ChangeRepository
	clock    Clock
	ids      IDGenerator
	baseURL  string
}

func NewPlanService(
	plans PlanRepository,
	comments CommentRepository,
	sources SourceRepository,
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
	SourceID     string
	Title        string
	Summary      string
	Language     string
	Steps        []plan.StepDraft
	Blocks       []plan.BlockDraft
	CreatedBy    string
	AgentSession string
	Publish      bool
}

func (s *PlanService) CreatePlan(ctx context.Context, in CreatePlanInput) (*plan.Plan, error) {
	if _, err := s.resolveSource(ctx, in.SourceID); err != nil {
		return nil, err
	}

	draft := plan.Draft{
		SourceID: in.SourceID,
		Title:    in.Title,
		Summary:  in.Summary,
		Language: in.Language,
		Steps:    in.Steps,
		Blocks:   in.Blocks,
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

func (s *PlanService) ListPlans(ctx context.Context, f PlanFilter) ([]PlanSummary, error) {
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 50
	}
	return s.plans.List(ctx, f)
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

func (s *PlanService) UpdateStep(ctx context.Context, planID, stepID string, patch plan.StepPatch) (*plan.Plan, *plan.Step, error) {
	p, err := s.GetPlan(ctx, planID)
	if err != nil {
		return nil, nil, err
	}
	before := p.Clone()
	step, err := p.UpdateStep(stepID, patch, s.ids.NewID, s.clock.Now())
	if err != nil {
		return nil, nil, err
	}
	if err := s.saveWithChanges(ctx, before, p); err != nil {
		return nil, nil, err
	}
	return p, step, nil
}

func (s *PlanService) MovePlan(ctx context.Context, planID, sourceID string) (*plan.Plan, error) {
	if _, err := s.resolveSource(ctx, sourceID); err != nil {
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

func (s *PlanService) AnswerQuestion(ctx context.Context, planID, blockID, answer string) (*plan.Plan, *plan.Block, error) {
	p, err := s.GetPlan(ctx, planID)
	if err != nil {
		return nil, nil, err
	}
	block, err := p.AnswerQuestion(blockID, answer, s.clock.Now())
	if err != nil {
		return nil, nil, err
	}
	if err := s.plans.Save(ctx, p); err != nil {
		return nil, nil, err
	}
	return p, block, nil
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

// UpdateBlocks revises the blocks that hang off the plan rather than off a step.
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
	p.Revision++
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
	StepID   string
	BlockID  string
	AuthorID string
	Body     string
}

func (s *PlanService) AddComment(ctx context.Context, in AddCommentInput) (*plan.Comment, error) {
	p, err := s.GetPlan(ctx, in.PlanID)
	if err != nil {
		return nil, err
	}
	if err := assertAnchorExists(p, in.StepID, in.BlockID); err != nil {
		return nil, err
	}

	c, err := plan.NewComment(plan.NewCommentParams{
		ID:       s.ids.NewID(),
		PlanID:   in.PlanID,
		StepID:   in.StepID,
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

func (s *PlanService) resolveSource(ctx context.Context, id string) (*source.Source, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: source_id must not be empty", ErrValidation)
	}
	src, err := s.sources.Get(ctx, id)
	if err != nil {
		if errors.Is(err, source.ErrNotFound) {
			return nil, notFound("source", id)
		}
		return nil, err
	}
	return src, nil
}

func assertAnchorExists(p *plan.Plan, stepID, blockID string) error {
	if stepID != "" {
		if _, ok := p.Step(stepID); !ok {
			return notFound("step", stepID)
		}
	}
	if blockID == "" {
		return nil
	}
	for _, b := range p.Blocks {
		if b.ID == blockID {
			if stepID != "" && b.StepID != stepID {
				return fmt.Errorf("%w: block %q is not anchored to step %q", ErrValidation, blockID, stepID)
			}
			return nil
		}
	}
	return notFound("block", blockID)
}
