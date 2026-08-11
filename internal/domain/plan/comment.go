package plan

import (
	"fmt"
	"strings"
	"time"
)

const MaxCommentLen = 8000

// Comment is anchored as tightly as the author managed: to a block, or to the plan as a whole.
type Comment struct {
	ID         string
	PlanID     string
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
		BlockID:   strings.TrimSpace(p.BlockID),
		AuthorID:  p.AuthorID,
		Body:      body,
		CreatedAt: p.Now,
	}, nil
}

// Resolve closes the thread, with or without an answer. Owing one is the agent's contract — it is
// reporting what it changed — and the MCP tool holds it there; a reviewer withdrawing their own
// remark has nothing to report and should not have to invent it.
func (c *Comment) Resolve(reply string, now time.Time) error {
	if c.Resolved {
		return fmt.Errorf("comment %q is already resolved", c.ID)
	}
	reply = strings.TrimSpace(reply)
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

// Outdated reports that the block this comment points at has changed since it was written — the
// reviewer's *did the agent touch what I asked about?*. Derived from the change list on every read
// and never stored, so it cannot disagree with what actually happened. A reorder does not count:
// the words the remark was written against are still the same words.
func (c *Comment) Outdated(changes []Change) bool {
	if c.Resolved || c.BlockID == "" {
		return false
	}
	written := c.writtenAt()
	for _, change := range changes {
		if change.BlockID != c.BlockID || !change.CreatedAt.After(written) {
			continue
		}
		switch change.Kind {
		case ChangeBlockEdited, ChangeBlockRetyped, ChangeBlockRemoved:
			return true
		}
	}
	return false
}

// Rewording a remark re-anchors it: the reviewer wrote it against the text on screen at that moment.
func (c *Comment) writtenAt() time.Time {
	if c.EditedAt != nil && c.EditedAt.After(c.CreatedAt) {
		return *c.EditedAt
	}
	return c.CreatedAt
}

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
	default:
		return "plan"
	}
}
