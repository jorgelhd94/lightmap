// Package trace holds what a flow and a lifecycle have in common: they are re-recorded rather
// than edited, and the difference between the old recording and the new one is the thing worth
// reading. A trace nobody diffs is documentation; a trace that reports what moved is a report.
package trace

import (
	"fmt"
	"time"
)

type Kind string

const (
	// The shape of the thing changed.
	Added   Kind = "added"
	Removed Kind = "removed"
	Retyped Kind = "retyped"

	// It is still there and says something else.
	Relabelled Kind = "relabelled"
	// Its citation moved, which on its own is the least interesting row in the list.
	Moved Kind = "moved"

	// The graph around it changed.
	Linked   Kind = "linked"
	Unlinked Kind = "unlinked"

	// A lifecycle transition lost or gained its producer. The most valuable row here: a move that
	// used to happen and now cannot is an incident that no test will fail on.
	Unwired Kind = "unwired"
	Wired   Kind = "wired"
)

// Subject separates the two things a change can be about, because they are read on different pages.
type Subject string

const (
	SubjectFlow    Subject = "flow"
	SubjectProcess Subject = "process"
)

// Change is one difference between two recordings of the same thing.
type Change struct {
	ID      string
	Subject Subject
	// The flow or the process this belongs to.
	SubjectID string
	Kind      Kind
	// The author's key for the node, state or transition it is about.
	Ref string
	// What a reader recognises it by, so a removal still reads as something.
	Label     string
	Before    string
	After     string
	CreatedAt time.Time
}

// Structural reports whether the change is about the shape of the thing rather than its wording.
// A citation that moved is noise next to a step that disappeared.
func (c Change) Structural() bool {
	switch c.Kind {
	case Added, Removed, Retyped, Linked, Unlinked, Unwired, Wired:
		return true
	}
	return false
}

func (c Change) String() string {
	if c.Before != "" || c.After != "" {
		return fmt.Sprintf("%s %s: %s → %s", c.Kind, c.Label, c.Before, c.After)
	}
	return fmt.Sprintf("%s %s", c.Kind, c.Label)
}

// Notable keeps the rows worth putting in front of someone. A re-trace of a busy file moves every
// citation in it, and a list where that outnumbers the real changes is one nobody finishes.
func Notable(changes []Change) []Change {
	var out []Change
	for _, c := range changes {
		if c.Structural() {
			out = append(out, c)
		}
	}
	return out
}
