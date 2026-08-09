// Package process models what a flow cannot: the life of one thing across every trigger that
// touches it. A flowchart is sequential, and a payout that is created by a request, validated by
// a queue, sent by another and settled by a provider's webhook is not one path — it is a state
// machine whose transitions are driven by separate flows.
package process

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxNameLen    = 80
	MaxStateLen   = 40
	MaxTriggerLen = 80
	MaxDetailLen  = 280
	MaxSummaryLen = 500
	MaxStates     = 24
)

// StateKind is what a reader needs from a state before reading its name: whether the thing is
// still moving, waiting on somebody else, or finished.
type StateKind string

const (
	KindInitial StateKind = "initial" // where it starts
	KindActive  StateKind = "active"  // this system is working on it
	KindWaiting StateKind = "waiting" // somebody else is, and nothing moves until they answer
	KindSuccess StateKind = "success" // finished, and the outcome was the intended one
	KindFailure StateKind = "failure" // finished, and it was not
)

var kinds = map[StateKind]bool{
	KindInitial: true, KindActive: true, KindWaiting: true, KindSuccess: true, KindFailure: true,
}

func AllKinds() []StateKind {
	return []StateKind{KindInitial, KindActive, KindWaiting, KindSuccess, KindFailure}
}

// Terminal reports that nothing moves out of a state of this kind.
func (k StateKind) Terminal() bool { return k == KindSuccess || k == KindFailure }

// State is one condition the thing can be in, cited like everything else here.
type State struct {
	ID     string
	Key    string
	Name   string
	Kind   StateKind
	Detail string
	File   string
	Symbol string
	Line   int
}

// Transition is one move between states and what causes it. Flow names the traced path that does
// the work, which is the join between the two layers: the lifecycle says *when*, the flow says
// *what*.
type Transition struct {
	From string
	To   string
	// What sets it off, as the system names it — a task type, a route, a scheduled tick.
	Trigger string
	Detail  string
	// Key of the flow that carries it out, empty when none is traced yet.
	Flow   string
	File   string
	Symbol string
	Line   int
	// Nothing in the scanned source emits the trigger, so this move cannot happen. Stated by the
	// author from what `lightmap tasks` reported, because a lifecycle that quietly draws an
	// impossible transition is worse than one that says so.
	Unwired bool
}

// Process is a named thing with a life: the payout, the payin, the KYC session.
type Process struct {
	ID        string
	ProjectID string
	Name      string
	// What the states belong to, as the code names it: AccountOrderState, kyc_sessions.status.
	Entity      string
	Summary     string
	Commit      string
	States      []State
	Transitions []Transition
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Draft struct {
	ProjectID   string
	Name        string
	Entity      string
	Summary     string
	Commit      string
	States      []State
	Transitions []Transition
}

func New(d Draft, id string, mint func() string, now time.Time) (*Process, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}

	p := &Process{
		ID:        id,
		ProjectID: strings.TrimSpace(d.ProjectID),
		Name:      strings.TrimSpace(d.Name),
		Entity:    strings.TrimSpace(d.Entity),
		Summary:   strings.TrimSpace(d.Summary),
		Commit:    strings.TrimSpace(d.Commit),
		CreatedAt: now,
		UpdatedAt: now,
	}
	for _, s := range d.States {
		s.ID = mint()
		p.States = append(p.States, s)
	}
	p.Transitions = append(p.Transitions, d.Transitions...)
	return p, nil
}

// State finds one by the key its transitions reference.
func (p *Process) State(key string) (State, bool) {
	for _, s := range p.States {
		if s.Key == key {
			return s, true
		}
	}
	return State{}, false
}

// Initial is where the thing starts.
func (p *Process) Initial() (State, bool) {
	for _, s := range p.States {
		if s.Kind == KindInitial {
			return s, true
		}
	}
	return State{}, false
}

// Stuck lists the states nothing can leave that are not endings. A payout sitting in one of these
// is an order nobody will ever hear about again, which is the question a lifecycle exists to
// answer and no chain of flows can.
func (p *Process) Stuck() []State {
	leaves := map[string]bool{}
	for _, t := range p.Transitions {
		if !t.Unwired {
			leaves[t.From] = true
		}
	}

	var out []State
	for _, s := range p.States {
		if !s.Kind.Terminal() && !leaves[s.Key] {
			out = append(out, s)
		}
	}
	return out
}

// Unwired lists the moves whose trigger nothing emits. They are drawn, because a reader has to see
// that the code intends the move; they are marked, because it cannot happen.
func (p *Process) Unwired() []Transition {
	var out []Transition
	for _, t := range p.Transitions {
		if t.Unwired {
			out = append(out, t)
		}
	}
	return out
}

// Flows lists the traced paths this lifecycle refers to, each once.
func (p *Process) Flows() []string {
	var out []string
	seen := map[string]bool{}
	for _, t := range p.Transitions {
		if t.Flow == "" || seen[t.Flow] {
			continue
		}
		seen[t.Flow] = true
		out = append(out, t.Flow)
	}
	return out
}

func (p *Process) String() string {
	return fmt.Sprintf("%s (%d states, %d transitions)", p.Name, len(p.States), len(p.Transitions))
}

func runes(s string) int { return utf8.RuneCountInString(s) }
