package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/jorgelhd94/lightmap/internal/domain/tasks"
	"github.com/jorgelhd94/lightmap/internal/infra/asynqscan"
)

// runTasks reads both halves of the queue. The enqueue and the handler never call each other, so
// this is the one edge a call graph cannot follow and the one a flow has to cross.
func runTasks(args []string) error {
	fs := flag.NewFlagSet("tasks", flag.ContinueOnError)
	format := fs.String("format", "table", "table, json or problems")
	skip := fs.String("skip", "", "comma-separated directory names to leave out")
	if err := fs.Parse(args); err != nil {
		return err
	}

	dirs := fs.Args()
	if len(dirs) == 0 {
		dirs = []string{"."}
	}

	registry, err := asynqscan.Scan(dirs, strings.Split(*skip, ",")...)
	if err != nil {
		return err
	}

	switch *format {
	case "json":
		return json.NewEncoder(os.Stdout).Encode(registry.Tasks)
	case "problems":
		return printProblems(registry)
	default:
		return printTasks(registry)
	}
}

func printTasks(r tasks.Registry) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "TASK\tHANDLER\tENQUEUED FROM\tWHERE")

	for _, t := range r.Tasks {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", t.Name(), handlerOf(t), producersOf(t), where(t))
	}
	if err := w.Flush(); err != nil {
		return err
	}

	c := r.Counts()
	fmt.Printf("\n%d task types — %d handled, %d enqueued from %d places\n",
		c.Total, c.Handled, c.Total-c.Unreachable, c.Producers)
	if c.Dropped > 0 {
		fmt.Printf("%d created and never run\n", c.Dropped)
	}
	if c.Unreachable > 0 {
		fmt.Printf("%d handled and never created\n", c.Unreachable)
	}
	if c.Unresolved > 0 {
		fmt.Printf("%d built from a value this scan could not read, left out of both counts\n", c.Unresolved)
	}
	return nil
}

// The two lists worth reading on their own, because both are silent at runtime.
func printProblems(r tasks.Registry) error {
	dropped, unreachable := r.Dropped(), r.Unreachable()

	if len(dropped) > 0 {
		fmt.Println("Created and never run — the request that queued this returned successfully:")
		for _, t := range dropped {
			fmt.Printf("  %-45s %s\n", t.Name(), where(t))
		}
	}
	if len(unreachable) > 0 {
		if len(dropped) > 0 {
			fmt.Println()
		}
		fmt.Println("Handled and never created — the producer is gone, or out of this tree:")
		for _, t := range unreachable {
			fmt.Printf("  %-45s %s:%d\n", t.Name(), t.HandlerAt.File, t.HandlerAt.Line)
		}
	}
	if len(dropped) == 0 && len(unreachable) == 0 {
		fmt.Println("Every task type is both created and run.")
	}
	return nil
}

func handlerOf(t tasks.Task) string {
	if !t.Handled() {
		return "NOBODY"
	}
	return t.Handler
}

func producersOf(t tasks.Task) string {
	if !t.Produced() {
		return "-"
	}
	names := make([]string, 0, len(t.Producers))
	for _, p := range t.Producers {
		names = append(names, p.Func)
	}
	return strings.Join(names, " ")
}

func where(t tasks.Task) string {
	if t.Handled() {
		return fmt.Sprintf("%s:%d", t.HandlerAt.File, t.HandlerAt.Line)
	}
	if t.Produced() {
		return t.Producers[0].String()
	}
	return ""
}
