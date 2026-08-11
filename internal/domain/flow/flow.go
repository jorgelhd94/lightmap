// Package flow models one process as a human follows it: the boundaries it crosses, in order,
// each one pointing at the code that put it there. It is not a plan — nothing here proposes a
// change — and it is not a map of the codebase, which is the thing nobody reads twice.
package flow

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxNameLen   = 80
	MaxLabelLen  = 60
	MaxDetailLen = 280
	MaxGapsLen   = 900
	MaxNodes     = 40
)

// Kind is what a node crosses. A node is a boundary a reader cares about, never a function: that
// is what turns two hundred functions into a dozen boxes.
type Kind string

const (
	KindEntry    Kind = "entry"    // an HTTP route, a scheduled tick, a consumed message
	KindGuard    Kind = "guard"    // middleware that can refuse the request
	KindStep     Kind = "step"     // a handler or service method worth naming
	KindDecision Kind = "decision" // a branch whose sides end somewhere different
	KindWrite    Kind = "write"    // state changes, carrying the table
	KindEnqueue  Kind = "enqueue"  // work handed to a queue
	KindExternal Kind = "external" // a request leaving the system
	KindCallback Kind = "callback" // the provider coming back
	KindExit     Kind = "exit"     // what the caller receives
)

var kinds = map[Kind]bool{
	KindEntry: true, KindGuard: true, KindStep: true, KindDecision: true, KindWrite: true,
	KindEnqueue: true, KindExternal: true, KindCallback: true, KindExit: true,
}

func AllKinds() []Kind {
	return []Kind{KindEntry, KindGuard, KindStep, KindDecision, KindWrite,
		KindEnqueue, KindExternal, KindCallback, KindExit}
}

// Node is one crossing. Every one of them carries where it happens, and the domain refuses one
// that does not: a box a reader cannot jump to is a box that may have been invented.
type Node struct {
	ID    string
	Key   string
	Kind  Kind
	Label string
	// One line of what happens here, shown under the label.
	Detail string
	// Where it happens. File and Line are what a reader clicks; Symbol is what survives an edit
	// above it, and is the anchor a refresh will compare against.
	File   string
	Symbol string
	Line   int
	// Which service the file belongs to, when a flow crosses more than one.
	Service string
}

// EdgeKind separates what the code does from what the queue does. Nothing calls across a queue,
// so the two cannot be drawn the same way without lying about the mechanism.
type EdgeKind string

const (
	EdgeCall  EdgeKind = "call"
	EdgeQueue EdgeKind = "queue"
)

// Edge joins two nodes. Label is what the branch was, when the source was a decision.
type Edge struct {
	From  string
	To    string
	Label string
	Kind  EdgeKind
}

// Flow is one traced process, belonging to a project.
type Flow struct {
	ID        string
	ProjectID string
	// The lifecycle this path belongs to, empty when it stands alone.
	ProcessID string
	// How that lifecycle's transitions refer to it.
	Key  string
	Name string
	// What the flow starts from, as a person would say it: "POST /account/.../bank-payouts".
	Entry string
	// One paragraph of what it does and when it runs.
	Summary string
	// What the trace did not follow. Never empty by accident — a trace that claims no gaps is
	// claiming to have read every branch.
	Gaps string
	// The commit the trace was taken at, which is what a refresh diffs against.
	Commit    string
	Nodes     []Node
	Edges     []Edge
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Draft struct {
	ProjectID string
	ProcessID string
	Key       string
	Name      string
	Entry     string
	Summary   string
	Gaps      string
	Commit    string
	Nodes     []Node
	Edges     []Edge
}

func New(d Draft, id string, mint func() string, now time.Time) (*Flow, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}

	f := &Flow{
		ID:        id,
		ProjectID: strings.TrimSpace(d.ProjectID),
		ProcessID: strings.TrimSpace(d.ProcessID),
		Key:       strings.TrimSpace(d.Key),
		Name:      strings.TrimSpace(d.Name),
		Entry:     strings.TrimSpace(d.Entry),
		Summary:   strings.TrimSpace(d.Summary),
		Gaps:      strings.TrimSpace(d.Gaps),
		Commit:    strings.TrimSpace(d.Commit),
		CreatedAt: now,
		UpdatedAt: now,
	}

	// The key is the author's handle for a node and the ids are ours, so edges are written
	// against names a person chose and stored against something that cannot collide.
	byKey := make(map[string]string, len(d.Nodes))
	for _, n := range d.Nodes {
		n.ID = mint()
		n.Key = strings.TrimSpace(n.Key)
		byKey[n.Key] = n.ID
		f.Nodes = append(f.Nodes, n)
	}
	for _, e := range d.Edges {
		f.Edges = append(f.Edges, Edge{
			From:  byKey[strings.TrimSpace(e.From)],
			To:    byKey[strings.TrimSpace(e.To)],
			Label: strings.TrimSpace(e.Label),
			Kind:  e.Kind,
		})
	}
	return f, nil
}

// Crosses reports the services a flow passes through, in the order it meets them. A flow that
// crosses two is the common case once a queue is involved.
func (f *Flow) Crosses() []string {
	var out []string
	seen := map[string]bool{}
	for _, n := range f.Nodes {
		if n.Service == "" || seen[n.Service] {
			continue
		}
		seen[n.Service] = true
		out = append(out, n.Service)
	}
	return out
}

// Node finds one by id.
func (f *Flow) Node(id string) (Node, bool) {
	for _, n := range f.Nodes {
		if n.ID == id {
			return n, true
		}
	}
	return Node{}, false
}

// Files lists every file the trace cites, which is what a refresh checks against a git diff.
func (f *Flow) Files() []string {
	var out []string
	seen := map[string]bool{}
	for _, n := range f.Nodes {
		if n.File == "" || seen[n.File] {
			continue
		}
		seen[n.File] = true
		out = append(out, n.File)
	}
	return out
}

func (f *Flow) String() string {
	return fmt.Sprintf("%s (%d nodes)", f.Name, len(f.Nodes))
}

func runes(s string) int { return utf8.RuneCountInString(s) }
