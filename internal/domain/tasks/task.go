// Package tasks models the work a codebase hands to a queue. Between the code that enqueues and
// the code that runs there is no call, only a string both sides agree on, which is why a call
// graph stops at that line and this does not.
package tasks

import (
	"fmt"
	"sort"
)

// Site is one place in the source, named by the function it sits in so a reader knows what was
// happening when the task was created.
type Site struct {
	Func string
	File string
	Line int
}

func (s Site) String() string { return fmt.Sprintf("%s:%d", s.File, s.Line) }

// Task is one type of queued work: what it is called, who runs it, and everywhere it is created.
type Task struct {
	// The constant as the source writes it, which is what joins the two halves.
	Type string
	// Its literal value when the constant was declared in the scanned source.
	Value string
	// Empty when nothing registers a handler for it.
	Handler   string
	HandlerAt Site
	Producers []Site
	// The type was built from something the scan could not read — a variable, a parameter it
	// could not follow. Saying so is the only honest answer; guessing would make the two lists
	// below into fiction.
	Unresolved bool
}

// Handled reports whether anything picks this work up.
func (t Task) Handled() bool { return t.Handler != "" }

// Produced reports whether anything ever creates it.
func (t Task) Produced() bool { return len(t.Producers) > 0 }

// Name is what a reader recognises: the value the queue actually carries, or the constant.
func (t Task) Name() string {
	if t.Value != "" {
		return t.Value
	}
	return t.Type
}

// Registry is every task type a codebase knows about, from both sides of the queue.
type Registry struct {
	Tasks []Task
}

// Dropped lists work that is created and never run. Nothing fails, nothing logs, and the request
// that queued it returns successfully — which is what makes it worth listing first.
func (r Registry) Dropped() []Task {
	return r.filter(func(t Task) bool { return !t.Unresolved && t.Produced() && !t.Handled() })
}

// Unreachable lists handlers nothing enqueues. Either the producer is gone or it is somewhere this
// scan could not see, and both are worth knowing before trusting the list.
func (r Registry) Unreachable() []Task {
	return r.filter(func(t Task) bool { return !t.Unresolved && t.Handled() && !t.Produced() })
}

func (r Registry) filter(keep func(Task) bool) []Task {
	var out []Task
	for _, t := range r.Tasks {
		if keep(t) {
			out = append(out, t)
		}
	}
	return out
}

type Counts struct {
	Total       int
	Handled     int
	Dropped     int
	Unreachable int
	Producers   int
	Unresolved  int
}

func (r Registry) Counts() Counts {
	c := Counts{Total: len(r.Tasks)}
	for _, t := range r.Tasks {
		if t.Unresolved {
			c.Unresolved++
			continue
		}
		if t.Handled() {
			c.Handled++
		}
		if t.Produced() && !t.Handled() {
			c.Dropped++
		}
		if t.Handled() && !t.Produced() {
			c.Unreachable++
		}
		c.Producers += len(t.Producers)
	}
	return c
}

// Sort orders by name so two scans of the same tree read the same way, which is what lets one be
// diffed against the other.
func (r *Registry) Sort() {
	for i := range r.Tasks {
		sort.SliceStable(r.Tasks[i].Producers, func(a, b int) bool {
			p := r.Tasks[i].Producers
			if p[a].File != p[b].File {
				return p[a].File < p[b].File
			}
			return p[a].Line < p[b].Line
		})
	}
	sort.SliceStable(r.Tasks, func(a, b int) bool { return r.Tasks[a].Name() < r.Tasks[b].Name() })
}
