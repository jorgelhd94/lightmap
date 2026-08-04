package plan

import (
	"encoding/json"
	"fmt"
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

// Plan is a title, a summary, and one ordered list of typed blocks. The agent organises that list
// itself with heading blocks; the server stores no other structure.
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
	// Revision counts every change to the document's content, so an editor holding a stale copy
	// is refused whoever moved it — the agent revising over MCP included.
	Revision int
	Blocks   []Block
}

type Block struct {
	ID       string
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

	blocks := make([]Block, len(d.Blocks))
	for i, b := range d.Blocks {
		blocks[i] = Block{
			ID:       p.MintBlockID(),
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
		Blocks:       blocks,
	}, nil
}

func (p *Plan) Block(id string) (*Block, bool) {
	for i := range p.Blocks {
		if p.Blocks[i].ID == id {
			return &p.Blocks[i], true
		}
	}
	return nil, false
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
		p.touched(now)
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
		p.touched(now)
		return &p.Blocks[i], nil
	}
	return nil, fmt.Errorf("%w: block %q", ErrNotFound, blockID)
}

// touched stamps a change to the document's content. Filing and status transitions do not call
// it: they leave every block where it was, so an editor holding the document is not stale.
func (p *Plan) touched(now time.Time) {
	p.Revision++
	p.UpdatedAt = now
}

func (p *Plan) toDraft() Draft {
	d := Draft{SourceID: p.SourceID, Title: p.Title, Summary: p.Summary, Language: p.Language}
	for _, b := range p.Blocks {
		d.Blocks = append(d.Blocks, BlockDraft{Type: b.Type, Payload: b.Payload, id: b.ID})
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
