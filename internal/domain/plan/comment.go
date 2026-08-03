package plan

import (
	"fmt"
	"strings"
	"time"
)

const MaxCommentLen = 8000

// Comment is anchored as tightly as the author managed: to a block, to a step,
// or to the plan as a whole. The anchor is what lets the agent fix the right
// thing instead of re-reading the whole plan.
type Comment struct {
	ID         string
	PlanID     string
	StepID     string
	BlockID    string
	AuthorID   string
	Body       string
	Reply      string
	Resolved   bool
	CreatedAt  time.Time
	ResolvedAt *time.Time
}

type NewCommentParams struct {
	ID       string
	PlanID   string
	StepID   string
	BlockID  string
	AuthorID string
	Body     string
	Now      time.Time
}

func NewComment(p NewCommentParams) (*Comment, error) {
	var c validationCollector

	body := strings.TrimSpace(p.Body)
	switch {
	case body == "":
		c.add("body", "must not be empty")
	case len(body) > MaxCommentLen:
		c.add("body", fmt.Sprintf("must be at most %d characters", MaxCommentLen))
	}
	if strings.TrimSpace(p.PlanID) == "" {
		c.add("plan_id", "must not be empty")
	}
	if strings.TrimSpace(p.AuthorID) == "" {
		c.add("author_id", "must not be empty")
	}
	if err := c.result(); err != nil {
		return nil, err
	}

	return &Comment{
		ID:        p.ID,
		PlanID:    p.PlanID,
		StepID:    strings.TrimSpace(p.StepID),
		BlockID:   strings.TrimSpace(p.BlockID),
		AuthorID:  p.AuthorID,
		Body:      body,
		CreatedAt: p.Now,
	}, nil
}

func (c *Comment) Resolve(reply string, now time.Time) error {
	if c.Resolved {
		return fmt.Errorf("comment %q is already resolved", c.ID)
	}
	reply = strings.TrimSpace(reply)
	if reply == "" {
		return newFieldError("reply", "must not be empty: resolving without an answer hides the feedback", nil)
	}
	if len(reply) > MaxCommentLen {
		return newFieldError("reply", fmt.Sprintf("must be at most %d characters", MaxCommentLen), nil)
	}
	c.Reply = reply
	c.Resolved = true
	c.ResolvedAt = &now
	return nil
}

func (c *Comment) Anchor() string {
	switch {
	case c.BlockID != "":
		return "block:" + c.BlockID
	case c.StepID != "":
		return "step:" + c.StepID
	default:
		return "plan"
	}
}
