package plan

import (
	"fmt"
	"strings"
	"time"
)

const MaxCommentLen = 8000

// Comment is anchored as tightly as the author managed: to a block, to a step,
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
	EditedAt   *time.Time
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

// CanEdit reports whether the thread is still open. A reply answers the exact
// words it was written against, so resolving freezes both.
func (c *Comment) CanEdit() bool { return !c.Resolved }

func (c *Comment) Edit(body string, now time.Time) error {
	if !c.CanEdit() {
		return ErrCommentResolved
	}
	body = strings.TrimSpace(body)
	switch {
	case body == "":
		return newFieldError("body", "must not be empty", nil)
	case len(body) > MaxCommentLen:
		return newFieldError("body", fmt.Sprintf("must be at most %d characters", MaxCommentLen), nil)
	case body == c.Body:
		return nil
	}
	c.Body = body
	editedAt := now
	c.EditedAt = &editedAt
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
