package plan

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	MaxBlocks   = 500
	MaxTitleLen = 200

	// Budgets, not safety limits: a plan is skimmed in the time it takes to decide whether to
	// trust it, and prose is the first thing a reviewer skips.
	MaxSummaryLn  = 500
	MaxHeadingLen = 80
)

type Draft struct {
	ProjectID string
	Title     string
	Summary   string
	// BCP 47 tag for the prose. Empty means DefaultLanguage.
	Language string
	Blocks   []BlockDraft
}

type BlockDraft struct {
	Type    BlockType
	Payload json.RawMessage

	id string
}

// WithID pins an existing block's id, which a whole-document write carries and a fresh draft
// never does — an agent proposing a plan must not get to choose the ids it will be diffed by.
func (b BlockDraft) WithID(id string) BlockDraft {
	b.id = id
	return b
}

// ID reports the block this draft stands in for, empty when it is new.
func (b BlockDraft) ID() string { return b.id }

func (d *Draft) Validate() error {
	var c validationCollector

	d.ProjectID = strings.TrimSpace(d.ProjectID)
	if d.ProjectID == "" {
		c.add("project_id", "must not be empty")
	}

	d.Title = strings.TrimSpace(d.Title)
	if d.Title == "" {
		c.add("title", "must not be empty")
	} else if utf8.RuneCountInString(d.Title) > MaxTitleLen {
		c.add("title", fmt.Sprintf("must be at most %d characters", MaxTitleLen))
	}

	d.Summary = strings.TrimSpace(d.Summary)
	if n := utf8.RuneCountInString(d.Summary); n > MaxSummaryLn {
		c.add("summary", fmt.Sprintf("must be at most %d characters and this is %d; state the problem and the outcome, the blocks carry the rest", MaxSummaryLn, n))
	}

	if language, err := NormalizeLanguage(d.Language); err != nil {
		c.add("language", fieldMessage(err))
	} else {
		d.Language = language
	}

	switch {
	case len(d.Blocks) == 0:
		c.add("blocks", "a plan needs at least one block")
	case len(d.Blocks) > MaxBlocks:
		c.add("blocks", fmt.Sprintf("must be at most %d blocks", MaxBlocks))
	}

	// The differ matches blocks by id and has no positional fallback, so a repeated id would
	// silently corrupt the change list — the one thing it must never do.
	seen := make(map[string]bool, len(d.Blocks))
	for i := range d.Blocks {
		d.validateBlock(&c, i, seen)
	}

	return c.result()
}

func (d *Draft) validateBlock(c *validationCollector, i int, seen map[string]bool) {
	b := &d.Blocks[i]
	field := fmt.Sprintf("blocks[%d]", i)

	if b.id != "" {
		if seen[b.id] {
			c.add(field+".id", fmt.Sprintf("duplicate block id %q", b.id))
		}
		seen[b.id] = true
	}

	normalized, err := ValidateBlockPayload(b.Type, b.Payload)
	if err != nil {
		c.add(field, err.Error())
		return
	}
	b.Payload = normalized
}
