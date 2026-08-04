package plan

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

type Risk string

const (
	RiskLow    Risk = "low"
	RiskMedium Risk = "med"
	RiskHigh   Risk = "high"
)

func AllRisks() []Risk { return []Risk{RiskLow, RiskMedium, RiskHigh} }

func (r Risk) Validate() error {
	switch r {
	case RiskLow, RiskMedium, RiskHigh:
		return nil
	default:
		return fmt.Errorf("unknown risk %q, expected one of low, med, high", string(r))
	}
}

// IDMinter keeps identifier generation out of the domain while letting it mint block ids.
type IDMinter func() string

type Plan struct {
	ID           string
	SourceID     string
	Title        string
	Summary      string
	Language     string
	Status       Status
	CreatedBy    string
	AgentSession string
	DecidedBy    string
	DecidedAt    *time.Time
	ArchivedAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	// Revision counts whole-document writes, so an editor that loaded stale content is refused.
	Revision int
	Steps    []Step
	Blocks   []Block
}

type Step struct {
	ID        string
	ParentIDs []string
	Title     string
	Rationale string
	Risk      Risk
	Position  int
	Refs      []string
}

type Block struct {
	ID       string
	StepID   string
	Type     BlockType
	Payload  json.RawMessage
	Position int
}

type NewPlanParams struct {
	ID           string
	CreatedBy    string
	AgentSession string
	Now          time.Time
	MintBlockID  IDMinter
}

func NewPlan(d Draft, p NewPlanParams) (*Plan, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}

	steps := make([]Step, len(d.Steps))
	for i, s := range d.Steps {
		steps[i] = Step{
			ID:        s.ID,
			ParentIDs: s.ParentIDs,
			Title:     s.Title,
			Rationale: s.Rationale,
			Risk:      s.Risk,
			Position:  i,
			Refs:      s.Refs,
		}
	}

	blocks := make([]Block, len(d.Blocks))
	for i, b := range d.Blocks {
		blocks[i] = Block{
			ID:       p.MintBlockID(),
			StepID:   b.StepID,
			Type:     b.Type,
			Payload:  b.Payload,
			Position: i,
		}
	}

	return &Plan{
		ID:           p.ID,
		SourceID:     d.SourceID,
		Title:        d.Title,
		Summary:      d.Summary,
		Language:     d.Language,
		Status:       StatusDraft,
		CreatedBy:    p.CreatedBy,
		AgentSession: p.AgentSession,
		CreatedAt:    p.Now,
		UpdatedAt:    p.Now,
		Steps:        steps,
		Blocks:       blocks,
	}, nil
}

func (p *Plan) Step(id string) (*Step, bool) {
	for i := range p.Steps {
		if p.Steps[i].ID == id {
			return &p.Steps[i], true
		}
	}
	return nil, false
}

func (p *Plan) BlocksForStep(stepID string) []Block {
	var out []Block
	for _, b := range p.Blocks {
		if b.StepID == stepID {
			out = append(out, b)
		}
	}
	return out
}

func (p *Plan) Publish(now time.Time) error {
	return p.transition(StatusInReview, "", now)
}

func (p *Plan) Approve(actor string, now time.Time) error {
	return p.transition(StatusApproved, actor, now)
}

func (p *Plan) RequestChanges(actor string, now time.Time) error {
	return p.transition(StatusChangesRequested, actor, now)
}

func (p *Plan) Reject(actor string, now time.Time) error {
	return p.transition(StatusRejected, actor, now)
}

func (p *Plan) MarkDone(actor string, now time.Time) error {
	return p.transition(StatusDone, actor, now)
}

func (p *Plan) transition(to Status, actor string, now time.Time) error {
	if err := p.assertLive(); err != nil {
		return err
	}
	if err := p.Status.CanTransitionTo(to); err != nil {
		return err
	}
	p.Status = to
	p.UpdatedAt = now
	if actor != "" {
		p.DecidedBy = actor
		decidedAt := now
		p.DecidedAt = &decidedAt
	}
	return nil
}

type StepPatch struct {
	Title     *string
	Rationale *string
	Risk      *Risk
	Refs      *[]string
	ParentIDs *[]string
	Blocks    *[]BlockDraft
}

func (p StepPatch) isEmpty() bool {
	return p.Title == nil && p.Rationale == nil && p.Risk == nil &&
		p.Refs == nil && p.ParentIDs == nil && p.Blocks == nil
}

func (p *Plan) UpdateStep(stepID string, patch StepPatch, mintBlockID IDMinter, now time.Time) (*Step, error) {
	if err := p.assertLive(); err != nil {
		return nil, err
	}
	if !p.Status.AllowsEditing() {
		return nil, fmt.Errorf("%w: %s", ErrNotEditable, p.Status)
	}
	if patch.isEmpty() {
		return nil, newFieldError("patch", "must change at least one field", nil)
	}
	step, ok := p.Step(stepID)
	if !ok {
		return nil, fmt.Errorf("%w: step %q", ErrNotFound, stepID)
	}

	if patch.Title != nil {
		step.Title = *patch.Title
	}
	if patch.Rationale != nil {
		step.Rationale = *patch.Rationale
	}
	if patch.Risk != nil {
		step.Risk = *patch.Risk
	}
	if patch.Refs != nil {
		step.Refs = *patch.Refs
	}
	if patch.ParentIDs != nil {
		step.ParentIDs = *patch.ParentIDs
	}

	draft := p.toDraft()
	if patch.Blocks != nil {
		draft.Blocks = p.spliceStepBlocks(stepID, *patch.Blocks)
	}
	if err := draft.Validate(); err != nil {
		return nil, err
	}

	for i, s := range draft.Steps {
		p.Steps[i].ID = s.ID
		p.Steps[i].ParentIDs = s.ParentIDs
		p.Steps[i].Title = s.Title
		p.Steps[i].Rationale = s.Rationale
		p.Steps[i].Risk = s.Risk
		p.Steps[i].Refs = s.Refs
		p.Steps[i].Position = i
	}

	if patch.Blocks != nil {
		blocks := make([]Block, len(draft.Blocks))
		for i, b := range draft.Blocks {
			id := b.id
			if id == "" {
				id = mintBlockID()
			}
			blocks[i] = Block{ID: id, StepID: b.StepID, Type: b.Type, Payload: b.Payload, Position: i}
		}
		p.Blocks = blocks
	}

	p.UpdatedAt = now
	updated, _ := p.Step(stepID)
	return updated, nil
}

func (p *Plan) AnswerQuestion(blockID, answer string, now time.Time) (*Block, error) {
	if err := p.assertLive(); err != nil {
		return nil, err
	}
	if !p.Status.AllowsEditing() {
		return nil, fmt.Errorf("%w: %s", ErrNotEditable, p.Status)
	}

	for i := range p.Blocks {
		if p.Blocks[i].ID != blockID {
			continue
		}
		if p.Blocks[i].Type != BlockOpenQuestion {
			return nil, newFieldError("block", "only an open_question can be answered", nil)
		}

		var payload map[string]any
		if err := json.Unmarshal(p.Blocks[i].Payload, &payload); err != nil {
			return nil, err
		}
		payload["answer"] = answer

		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		normalized, err := ValidateBlockPayload(BlockOpenQuestion, encoded)
		if err != nil {
			return nil, err
		}

		p.Blocks[i].Payload = normalized
		p.UpdatedAt = now
		return &p.Blocks[i], nil
	}
	return nil, fmt.Errorf("%w: block %q", ErrNotFound, blockID)
}

func (p *Plan) ReplaceBlockPayload(blockID string, payload json.RawMessage, now time.Time) (*Block, error) {
	if err := p.assertLive(); err != nil {
		return nil, err
	}
	if !p.Status.AllowsEditing() {
		return nil, fmt.Errorf("%w: %s", ErrNotEditable, p.Status)
	}

	for i := range p.Blocks {
		if p.Blocks[i].ID != blockID {
			continue
		}
		normalized, err := ValidateBlockPayload(p.Blocks[i].Type, payload)
		if err != nil {
			return nil, err
		}
		p.Blocks[i].Payload = normalized
		p.UpdatedAt = now
		return &p.Blocks[i], nil
	}
	return nil, fmt.Errorf("%w: block %q", ErrNotFound, blockID)
}

// spliceStepBlocks replaces one step's blocks in place. An incoming block inherits the id of the
// one it stands in for when the type still matches: minting fresh ids is what made a single
// insertion read as every later block being removed and re-added.
func (p *Plan) spliceStepBlocks(stepID string, incoming []BlockDraft) []BlockDraft {
	existing := p.BlocksForStep(stepID)
	replacement := make([]BlockDraft, len(incoming))
	for i, b := range incoming {
		b.StepID = stepID
		if i < len(existing) && existing[i].Type == b.Type {
			b.id = existing[i].ID
		}
		replacement[i] = b
	}

	kept := make([]BlockDraft, 0, len(p.Blocks))
	insertAt := -1
	for _, b := range p.Blocks {
		if b.StepID == stepID {
			if insertAt < 0 {
				insertAt = len(kept)
			}
			continue
		}
		if insertAt < 0 && p.stepFollows(b.StepID, stepID) {
			insertAt = len(kept)
		}
		kept = append(kept, BlockDraft{StepID: b.StepID, Type: b.Type, Payload: b.Payload, id: b.ID})
	}
	if insertAt < 0 {
		insertAt = len(kept)
	}
	return slices.Insert(kept, insertAt, replacement...)
}

func (p *Plan) stepFollows(owner, stepID string) bool {
	if owner == "" {
		return false
	}
	return p.stepIndex(owner) > p.stepIndex(stepID)
}

func (p *Plan) stepIndex(id string) int {
	for i := range p.Steps {
		if p.Steps[i].ID == id {
			return i
		}
	}
	return -1
}

func (p *Plan) toDraft() Draft {
	d := Draft{SourceID: p.SourceID, Title: p.Title, Summary: p.Summary}
	for _, s := range p.Steps {
		d.Steps = append(d.Steps, StepDraft{
			ID:        s.ID,
			ParentIDs: s.ParentIDs,
			Title:     s.Title,
			Rationale: s.Rationale,
			Risk:      s.Risk,
			Refs:      s.Refs,
		})
	}
	for _, b := range p.Blocks {
		d.Blocks = append(d.Blocks, BlockDraft{StepID: b.StepID, Type: b.Type, Payload: b.Payload, id: b.ID})
	}
	return d
}

// MoveTo refiles a plan under another source. Filing is not content, so a decided or
// archived plan still moves — a plan under the wrong project is exactly what needs fixing.
func (p *Plan) MoveTo(sourceID string, now time.Time) error {
	id := strings.TrimSpace(sourceID)
	if id == "" {
		return newFieldError("source_id", "must not be empty", nil)
	}
	if id == p.SourceID {
		return nil
	}
	p.SourceID = id
	p.UpdatedAt = now
	return nil
}
