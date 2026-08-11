package process

import (
	"fmt"
	"strings"
)

type FieldError struct {
	Field   string
	Message string
}

func (e FieldError) Error() string { return e.Field + ": " + e.Message }

type ValidationError struct{ Fields []FieldError }

func (e *ValidationError) Error() string {
	parts := make([]string, 0, len(e.Fields))
	for _, f := range e.Fields {
		parts = append(parts, f.Error())
	}
	return strings.Join(parts, "; ")
}

type collector struct{ fields []FieldError }

func (c *collector) add(field, message string) {
	c.fields = append(c.fields, FieldError{Field: field, Message: message})
}

func (c *collector) result() error {
	if len(c.fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: c.fields}
}

// Validate refuses a lifecycle that cannot be checked or cannot be read. The citation rule is the
// same one flows carry, for the same reason: a state nobody can jump to may have been invented.
func (d *Draft) Validate() error {
	var c collector

	if strings.TrimSpace(d.ProjectID) == "" {
		c.add("project_id", "must not be empty")
	}

	d.Name = strings.TrimSpace(d.Name)
	switch {
	case d.Name == "":
		c.add("name", "must not be empty")
	case runes(d.Name) > MaxNameLen:
		c.add("name", fmt.Sprintf("must be at most %d characters", MaxNameLen))
	}

	if strings.TrimSpace(d.Entity) == "" {
		c.add("entity", "must not be empty; name what these states belong to, as the code names it")
	}
	if runes(strings.TrimSpace(d.Summary)) > MaxSummaryLen {
		c.add("summary", fmt.Sprintf("must be at most %d characters", MaxSummaryLen))
	}

	switch {
	case len(d.States) == 0:
		c.add("states", "a lifecycle needs at least one state")
	case len(d.States) > MaxStates:
		c.add("states", fmt.Sprintf("must be at most %d states", MaxStates))
	}

	keys := d.validateStates(&c)
	d.validateShape(&c)
	d.validateTransitions(&c, keys)

	return c.result()
}

func (d *Draft) validateStates(c *collector) map[string]bool {
	keys := make(map[string]bool, len(d.States))

	for i := range d.States {
		s := &d.States[i]
		at := fmt.Sprintf("states[%d]", i)

		s.Key = strings.TrimSpace(s.Key)
		switch {
		case s.Key == "":
			c.add(at+".key", "must not be empty; transitions are written against it")
		case keys[s.Key]:
			c.add(at+".key", fmt.Sprintf("%q is used twice", s.Key))
		}
		keys[s.Key] = true

		if !kinds[s.Kind] {
			c.add(at+".kind", fmt.Sprintf("must be one of %s", kindList()))
		}

		s.Name = strings.TrimSpace(s.Name)
		switch {
		case s.Name == "":
			c.add(at+".name", "must not be empty")
		case runes(s.Name) > MaxStateLen:
			c.add(at+".name", fmt.Sprintf("must be at most %d characters", MaxStateLen))
		}

		s.Detail = strings.TrimSpace(s.Detail)
		if runes(s.Detail) > MaxDetailLen {
			c.add(at+".detail", fmt.Sprintf("must be at most %d characters", MaxDetailLen))
		}

		s.File, s.Symbol = strings.TrimSpace(s.File), strings.TrimSpace(s.Symbol)
		if s.File == "" {
			c.add(at+".file", "must not be empty; a state you cannot cite is one you are guessing at")
		}
		if s.Line <= 0 {
			c.add(at+".line", "must be the line the state is declared at")
		}
	}
	return keys
}

// A lifecycle with no start cannot be read from anywhere, and one with no ending is a claim that
// the thing never finishes — both are the author having stopped halfway.
func (d *Draft) validateShape(c *collector) {
	initial, terminal := 0, 0
	for _, s := range d.States {
		switch {
		case s.Kind == KindInitial:
			initial++
		case s.Kind.Terminal():
			terminal++
		}
	}

	if len(d.States) == 0 {
		return
	}
	switch {
	case initial == 0:
		c.add("states", "exactly one state must be the initial one; without it there is nowhere to start reading")
	case initial > 1:
		c.add("states", fmt.Sprintf("%d states claim to be initial; a thing starts in one place", initial))
	}
	if terminal == 0 {
		c.add("states", "at least one state must be an ending, success or failure")
	}
}

func (d *Draft) validateTransitions(c *collector, keys map[string]bool) {
	for i := range d.Transitions {
		t := &d.Transitions[i]
		at := fmt.Sprintf("transitions[%d]", i)

		t.From, t.To = strings.TrimSpace(t.From), strings.TrimSpace(t.To)
		if !keys[t.From] {
			c.add(at+".from", fmt.Sprintf("no state has key %q", t.From))
		}
		if !keys[t.To] {
			c.add(at+".to", fmt.Sprintf("no state has key %q", t.To))
		}

		t.Trigger = strings.TrimSpace(t.Trigger)
		switch {
		case t.Trigger == "":
			c.add(at+".trigger", "must say what causes the move; a transition with no cause is a wish")
		case runes(t.Trigger) > MaxTriggerLen:
			c.add(at+".trigger", fmt.Sprintf("must be at most %d characters", MaxTriggerLen))
		}

		t.Detail = strings.TrimSpace(t.Detail)
		if runes(t.Detail) > MaxDetailLen {
			c.add(at+".detail", fmt.Sprintf("must be at most %d characters", MaxDetailLen))
		}

		t.File, t.Symbol, t.Flow = strings.TrimSpace(t.File), strings.TrimSpace(t.Symbol), strings.TrimSpace(t.Flow)
		if t.File == "" {
			c.add(at+".file", "must not be empty")
		}
		if t.Line <= 0 {
			c.add(at+".line", "must be the line the move happens at")
		}
	}
}

func kindList() string {
	names := make([]string, 0, len(AllKinds()))
	for _, k := range AllKinds() {
		names = append(names, string(k))
	}
	return strings.Join(names, ", ")
}
