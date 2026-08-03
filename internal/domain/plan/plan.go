package plan

import (
	"encoding/json"
	"fmt"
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

// IDMinter keeps identifier generation out of the domain while letting the
// domain decide when a new identity is needed.
type IDMinter func() string

type Plan struct {
	ID       string
	SourceID string
	Title    string
	Summary  string
	// Language the prose is written in, as a BCP 47 tag. The code, the tool
	// surface and the UI chrome stay English; this is the reviewer's language.
	Language     string
	Status       Status
	CreatedBy    string
	AgentSession string
	DecidedBy    string
	DecidedAt    *time.Time
	// Set when the plan is put away. Orthogonal to Status: an archived plan
	// keeps the decision it records, it just stops being live.
	ArchivedAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Steps      []Step
	Blocks     []Block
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
	order, err := d.TopologicalOrder()
	if err != nil {
		return nil, err
	}

	position := make(map[string]int, len(order))
	for i, id := range order {
		position[id] = i
	}

	steps := make([]Step, len(d.Steps))
	for i, s := range d.Steps {
		steps[i] = Step{
			ID:        s.ID,
			ParentIDs: s.ParentIDs,
			Title:     s.Title,
			Rationale: s.Rationale,
			Risk:      s.Risk,
			Position:  position[s.ID],
			Refs:      s.Refs,
		}
	}
	sortStepsByPosition(steps)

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

// UpdateStep rewrites one step and, when the patch carries them, the blocks
// anchored to it. The whole plan is re-validated afterwards because a parent
// change can turn a valid DAG into a cycle.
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
		draft.Blocks = draft.Blocks[:0]
		for _, b := range p.Blocks {
			if b.StepID != stepID {
				draft.Blocks = append(draft.Blocks, BlockDraft{StepID: b.StepID, Type: b.Type, Payload: b.Payload, id: b.ID})
			}
		}
		draft.Blocks = append(draft.Blocks, *patch.Blocks...)
	}
	if err := draft.Validate(); err != nil {
		return nil, err
	}
	order, err := draft.TopologicalOrder()
	if err != nil {
		return nil, err
	}

	position := make(map[string]int, len(order))
	for i, id := range order {
		position[id] = i
	}
	for i, s := range draft.Steps {
		p.Steps[i].ID = s.ID
		p.Steps[i].ParentIDs = s.ParentIDs
		p.Steps[i].Title = s.Title
		p.Steps[i].Rationale = s.Rationale
		p.Steps[i].Risk = s.Risk
		p.Steps[i].Refs = s.Refs
		p.Steps[i].Position = position[s.ID]
	}
	sortStepsByPosition(p.Steps)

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

// AnswerQuestion records the reviewer's decision on the block itself, so the
// answer travels with the question instead of living in a separate thread.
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

// ReplaceBlockPayload lets a reviewer correct a block in place. The payload goes
// through the same validation the agent's does, so the UI cannot smuggle in a
// shape the renderers do not understand.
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

func sortStepsByPosition(steps []Step) {
	for i := 1; i < len(steps); i++ {
		for j := i; j > 0 && steps[j].Position < steps[j-1].Position; j-- {
			steps[j], steps[j-1] = steps[j-1], steps[j]
		}
	}
}
