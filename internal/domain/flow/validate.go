package flow

import (
	"fmt"
	"strings"
)

// FieldError names the field that was refused, so a caller fixes that one rather than resending.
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

// Validate refuses a trace that cannot be checked. The citation rule is enforced here rather than
// asked for in a prompt: a node nobody can jump to is the failure this whole thing exists to
// avoid, and a model follows an instruction about it unreliably.
func (d *Draft) Validate() error {
	var c collector

	if strings.TrimSpace(d.ProjectID) == "" {
		c.add("project_id", "must not be empty")
	}

	d.Name = strings.TrimSpace(d.Name)
	switch {
	case d.Name == "":
		c.add("name", "must not be empty; name it the way a person says it, not by its route")
	case runes(d.Name) > MaxNameLen:
		c.add("name", fmt.Sprintf("must be at most %d characters", MaxNameLen))
	}

	if strings.TrimSpace(d.Entry) == "" {
		c.add("entry", "must not be empty; a flow starts somewhere nameable")
	}

	// A trace claiming no gaps is claiming to have read every branch of every function it passed.
	if strings.TrimSpace(d.Gaps) == "" {
		c.add("gaps", "must not be empty; say what you did not follow, even if it is one line")
	} else if runes(d.Gaps) > MaxGapsLen {
		c.add("gaps", fmt.Sprintf("must be at most %d characters", MaxGapsLen))
	}

	switch {
	case len(d.Nodes) == 0:
		c.add("nodes", "a flow needs at least one node")
	case len(d.Nodes) > MaxNodes:
		c.add("nodes", fmt.Sprintf("must be at most %d; past that it is two flows and should be two", MaxNodes))
	}

	keys := make(map[string]bool, len(d.Nodes))
	for i := range d.Nodes {
		d.validateNode(&c, i, keys)
	}
	d.validateEdges(&c, keys)

	return c.result()
}

func (d *Draft) validateNode(c *collector, i int, keys map[string]bool) {
	n := &d.Nodes[i]
	at := fmt.Sprintf("nodes[%d]", i)

	n.Key = strings.TrimSpace(n.Key)
	switch {
	case n.Key == "":
		c.add(at+".key", "must not be empty; edges are written against it")
	case keys[n.Key]:
		c.add(at+".key", fmt.Sprintf("%q is used twice", n.Key))
	}
	keys[n.Key] = true

	if !kinds[n.Kind] {
		c.add(at+".kind", fmt.Sprintf("must be one of %s", kindList()))
	}

	n.Label = strings.TrimSpace(n.Label)
	switch {
	case n.Label == "":
		c.add(at+".label", "must not be empty")
	case runes(n.Label) > MaxLabelLen:
		c.add(at+".label", fmt.Sprintf("must be at most %d characters; it is a label on a box, not a sentence", MaxLabelLen))
	}

	n.Detail = strings.TrimSpace(n.Detail)
	if runes(n.Detail) > MaxDetailLen {
		c.add(at+".detail", fmt.Sprintf("must be at most %d characters", MaxDetailLen))
	}

	// The rule the whole model rests on.
	n.File = strings.TrimSpace(n.File)
	n.Symbol = strings.TrimSpace(n.Symbol)
	if n.File == "" {
		c.add(at+".file", "must not be empty; a node you cannot cite is a node you are guessing at")
	}
	if n.Line <= 0 {
		c.add(at+".line", "must be the line the node is at; without it the citation cannot be opened")
	}
}

func (d *Draft) validateEdges(c *collector, keys map[string]bool) {
	for i := range d.Edges {
		e := &d.Edges[i]
		at := fmt.Sprintf("edges[%d]", i)

		e.From, e.To = strings.TrimSpace(e.From), strings.TrimSpace(e.To)
		if !keys[e.From] {
			c.add(at+".from", fmt.Sprintf("no node has key %q", e.From))
		}
		if !keys[e.To] {
			c.add(at+".to", fmt.Sprintf("no node has key %q", e.To))
		}
		if e.From == e.To && e.From != "" {
			c.add(at, "an edge from a node to itself draws nothing")
		}

		if e.Kind == "" {
			e.Kind = EdgeCall
		}
		if e.Kind != EdgeCall && e.Kind != EdgeQueue {
			c.add(at+".kind", "must be call or queue")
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
