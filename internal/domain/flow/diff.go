package flow

import (
	"fmt"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/trace"
)

// Diff reports what a re-trace changed. Nodes are matched by the key their author chose, which is
// the whole reason a key exists: the ids are ours and are re-minted on every recording, so
// matching by them would report every node as removed and added again.
func Diff(before, after *Flow, now time.Time, mint func() string) []trace.Change {
	var out []trace.Change
	push := func(kind trace.Kind, ref, label, was, is string) {
		out = append(out, trace.Change{
			ID: mint(), Subject: trace.SubjectFlow, SubjectID: after.ID,
			Kind: kind, Ref: ref, Label: label, Before: was, After: is, CreatedAt: now,
		})
	}

	old := map[string]Node{}
	for _, n := range before.Nodes {
		old[n.Key] = n
	}

	live := map[string]bool{}
	for _, n := range after.Nodes {
		live[n.Key] = true
		was, existed := old[n.Key]
		if !existed {
			push(trace.Added, n.Key, n.Label, "", string(n.Kind))
			continue
		}
		if was.Kind != n.Kind {
			push(trace.Retyped, n.Key, n.Label, string(was.Kind), string(n.Kind))
		}
		if was.Label != n.Label {
			push(trace.Relabelled, n.Key, n.Label, was.Label, n.Label)
		}
		if was.File != n.File || was.Line != n.Line {
			push(trace.Moved, n.Key, n.Label, cite(was.File, was.Line), cite(n.File, n.Line))
		}
	}
	for _, n := range before.Nodes {
		if !live[n.Key] {
			push(trace.Removed, n.Key, n.Label, string(n.Kind), "")
		}
	}

	diffEdges(before, after, push)
	return out
}

// Edges are matched on the pair of keys they join, so an edge is the same edge however the nodes
// around it were re-minted.
func diffEdges(before, after *Flow, push func(trace.Kind, string, string, string, string)) {
	was := edgeKeys(before)
	is := edgeKeys(after)

	for key, label := range is {
		if _, existed := was[key]; !existed {
			push(trace.Linked, key, key, "", label)
		}
	}
	for key, label := range was {
		if _, alive := is[key]; !alive {
			push(trace.Unlinked, key, key, label, "")
		}
	}
}

// Keys, not ids: an edge stores node ids and those are re-minted on every recording.
func edgeKeys(f *Flow) map[string]string {
	byID := map[string]string{}
	for _, n := range f.Nodes {
		byID[n.ID] = n.Key
	}

	out := map[string]string{}
	for _, e := range f.Edges {
		from, to := byID[e.From], byID[e.To]
		if from == "" || to == "" {
			continue
		}
		out[from+" → "+to] = string(e.Kind)
	}
	return out
}

func cite(file string, line int) string { return fmt.Sprintf("%s:%d", file, line) }
