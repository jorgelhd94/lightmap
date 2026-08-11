package process

import (
	"fmt"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/trace"
)

// Diff reports what a re-recording changed. The row worth the whole exercise is a transition that
// gained or lost its producer: a move that used to happen and now cannot is an incident nothing
// else reports, because no test fails when an event simply stops being published.
func Diff(before, after *Process, now time.Time, mint func() string) []trace.Change {
	var out []trace.Change
	push := func(kind trace.Kind, ref, label, was, is string) {
		out = append(out, trace.Change{
			ID: mint(), Subject: trace.SubjectProcess, SubjectID: after.ID,
			Kind: kind, Ref: ref, Label: label, Before: was, After: is, CreatedAt: now,
		})
	}

	old := map[string]State{}
	for _, s := range before.States {
		old[s.Key] = s
	}

	live := map[string]bool{}
	for _, s := range after.States {
		live[s.Key] = true
		was, existed := old[s.Key]
		if !existed {
			push(trace.Added, s.Key, s.Name, "", string(s.Kind))
			continue
		}
		if was.Kind != s.Kind {
			push(trace.Retyped, s.Key, s.Name, string(was.Kind), string(s.Kind))
		}
		if was.Name != s.Name {
			push(trace.Relabelled, s.Key, s.Name, was.Name, s.Name)
		}
		if was.File != s.File || was.Line != s.Line {
			push(trace.Moved, s.Key, s.Name, cite(was.File, was.Line), cite(s.File, s.Line))
		}
	}
	for _, s := range before.States {
		if !live[s.Key] {
			push(trace.Removed, s.Key, s.Name, string(s.Kind), "")
		}
	}

	diffTransitions(before, after, push)
	return out
}

func diffTransitions(before, after *Process, push func(trace.Kind, string, string, string, string)) {
	was := map[string]Transition{}
	for _, t := range before.Transitions {
		was[moveKey(t)] = t
	}

	live := map[string]bool{}
	for _, t := range after.Transitions {
		key := moveKey(t)
		live[key] = true
		old, existed := was[key]
		if !existed {
			push(trace.Linked, key, key, "", t.Trigger)
			continue
		}
		switch {
		case !old.Unwired && t.Unwired:
			push(trace.Unwired, key, key, "", t.Trigger)
		case old.Unwired && !t.Unwired:
			push(trace.Wired, key, key, "", t.Trigger)
		}
	}
	for key, t := range was {
		if !live[key] {
			push(trace.Unlinked, key, key, t.Trigger, "")
		}
	}
}

// A move is the same move when it joins the same two states on the same trigger; changing any of
// the three makes it a different one, which is what a reader would say too.
func moveKey(t Transition) string {
	return fmt.Sprintf("%s → %s on %s", t.From, t.To, t.Trigger)
}

func cite(file string, line int) string { return fmt.Sprintf("%s:%d", file, line) }
