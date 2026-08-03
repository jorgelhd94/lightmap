package plan

import (
	"encoding/json"
	"fmt"
	"strings"
)

const (
	MaxSteps    = 200
	MaxBlocks   = 500
	MaxRefs     = 50
	MaxTitleLen = 200

	// Budgets, not safety limits: a plan is skimmed in the time it takes to decide whether to
	// trust it, and prose is the first thing a reviewer skips.
	MaxSummaryLn    = 500
	MaxStepTitleLen = 80
	MaxRationaleLen = 280
)

type Draft struct {
	SourceID string
	Title    string
	Summary  string
	// BCP 47 tag for the prose. Empty means DefaultLanguage.
	Language string
	Steps    []StepDraft
	Blocks   []BlockDraft
}

type StepDraft struct {
	ID        string
	ParentIDs []string
	Title     string
	Rationale string
	Risk      Risk
	Refs      []string
}

type BlockDraft struct {
	StepID  string
	Type    BlockType
	Payload json.RawMessage

	id string
}

func (d *Draft) Validate() error {
	var c validationCollector

	d.SourceID = strings.TrimSpace(d.SourceID)
	if d.SourceID == "" {
		c.add("source_id", "must not be empty")
	}

	d.Title = strings.TrimSpace(d.Title)
	if d.Title == "" {
		c.add("title", "must not be empty")
	} else if len(d.Title) > MaxTitleLen {
		c.add("title", fmt.Sprintf("must be at most %d characters", MaxTitleLen))
	}

	d.Summary = strings.TrimSpace(d.Summary)
	if len(d.Summary) > MaxSummaryLn {
		c.add("summary", fmt.Sprintf("must be at most %d characters and this is %d; state the problem and the outcome, the steps carry the rest", MaxSummaryLn, len(d.Summary)))
	}

	if language, err := NormalizeLanguage(d.Language); err != nil {
		c.add("language", fieldMessage(err))
	} else {
		d.Language = language
	}

	switch {
	case len(d.Steps) == 0:
		c.add("steps", "a plan needs at least one step")
	case len(d.Steps) > MaxSteps:
		c.add("steps", fmt.Sprintf("must be at most %d steps", MaxSteps))
	}

	known := make(map[string]bool, len(d.Steps))
	for i := range d.Steps {
		d.validateStep(&c, i, known)
	}
	for i := range d.Steps {
		field := fmt.Sprintf("steps[%d].parents", i)
		for _, parent := range d.Steps[i].ParentIDs {
			if !known[parent] {
				c.add(field, fmt.Sprintf("unknown step %q", parent))
			}
		}
	}

	if len(c.errs) == 0 {
		if _, err := d.TopologicalOrder(); err != nil {
			c.addCause("steps", "form a cycle", ErrCycle)
		}
	}

	if len(d.Blocks) > MaxBlocks {
		c.add("blocks", fmt.Sprintf("must be at most %d blocks", MaxBlocks))
	}
	for i := range d.Blocks {
		d.validateBlock(&c, i, known)
	}

	return c.result()
}

func (d *Draft) validateStep(c *validationCollector, i int, known map[string]bool) {
	s := &d.Steps[i]
	field := fmt.Sprintf("steps[%d]", i)

	s.ID = strings.TrimSpace(s.ID)
	switch {
	case s.ID == "":
		c.add(field+".id", "must not be empty")
	case known[s.ID]:
		c.add(field+".id", fmt.Sprintf("duplicate step id %q", s.ID))
	default:
		known[s.ID] = true
	}

	s.Title = strings.TrimSpace(s.Title)
	if s.Title == "" {
		c.add(field+".title", "must not be empty")
	} else if len(s.Title) > MaxStepTitleLen {
		c.add(field+".title", fmt.Sprintf("must be at most %d characters and this is %d; a step title is a label, not a sentence", MaxStepTitleLen, len(s.Title)))
	}

	s.Rationale = strings.TrimSpace(s.Rationale)
	if len(s.Rationale) > MaxRationaleLen {
		c.add(field+".rationale", fmt.Sprintf("must be at most %d characters and this is %d; the rationale says why the step exists, and what it does belongs in a block", MaxRationaleLen, len(s.Rationale)))
	}

	if s.Risk == "" {
		s.Risk = RiskLow
	}
	if err := s.Risk.Validate(); err != nil {
		c.add(field+".risk", err.Error())
	}

	s.Refs = trimList(s.Refs)
	if len(s.Refs) > MaxRefs {
		c.add(field+".refs", fmt.Sprintf("must be at most %d references", MaxRefs))
	}

	s.ParentIDs = dedupe(trimList(s.ParentIDs))
	for _, parent := range s.ParentIDs {
		if parent == s.ID {
			c.add(field+".parents", "a step cannot be its own parent")
		}
	}
}

func (d *Draft) validateBlock(c *validationCollector, i int, known map[string]bool) {
	b := &d.Blocks[i]
	field := fmt.Sprintf("blocks[%d]", i)

	b.StepID = strings.TrimSpace(b.StepID)
	if b.StepID != "" && !known[b.StepID] {
		c.add(field+".step", fmt.Sprintf("unknown step %q", b.StepID))
	}

	normalized, err := ValidateBlockPayload(b.Type, b.Payload)
	if err != nil {
		c.add(field, err.Error())
		return
	}
	b.Payload = normalized
}

func (d *Draft) TopologicalOrder() ([]string, error) {
	indegree := make(map[string]int, len(d.Steps))
	children := make(map[string][]string, len(d.Steps))
	order := make([]string, 0, len(d.Steps))

	for _, s := range d.Steps {
		indegree[s.ID] = len(s.ParentIDs)
	}
	for _, s := range d.Steps {
		for _, parent := range s.ParentIDs {
			children[parent] = append(children[parent], s.ID)
		}
	}

	queue := make([]string, 0, len(d.Steps))
	for _, s := range d.Steps {
		if indegree[s.ID] == 0 {
			queue = append(queue, s.ID)
		}
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		order = append(order, current)
		for _, child := range children[current] {
			indegree[child]--
			if indegree[child] == 0 {
				queue = append(queue, child)
			}
		}
	}

	if len(order) != len(d.Steps) {
		return nil, ErrCycle
	}
	return order, nil
}

func dedupe(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
