package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/jorgelhd94/lightmap/internal/domain/endpoints"
	"github.com/jorgelhd94/lightmap/internal/infra/chiscan"
)

// runRoutes reads a codebase's HTTP surface. It runs where the code is, which is the dev machine,
// and prints rather than uploading: the question it answers is one a person asks once and reads.
func runRoutes(args []string) error {
	fs := flag.NewFlagSet("routes", flag.ContinueOnError)
	format := fs.String("format", "table", "table, json or open")
	skip := fs.String("skip", "", "comma-separated directory names to leave out, e.g. tests,mocks")
	if err := fs.Parse(args); err != nil {
		return err
	}

	dir := "."
	if fs.NArg() > 0 {
		dir = fs.Arg(0)
	}

	inv, err := chiscan.Scan(dir, strings.Split(*skip, ",")...)
	if err != nil {
		return err
	}

	switch *format {
	case "json":
		return json.NewEncoder(os.Stdout).Encode(inv.Endpoints)
	case "open":
		return printTable(endpoints.Inventory{Endpoints: inv.Open()}, inv.Counts())
	default:
		return printTable(inv, inv.Counts())
	}
}

func printTable(inv endpoints.Inventory, counts endpoints.Counts) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "METHOD\tPATH\tAUTH\tGUARDS\tHANDLER")

	for _, e := range inv.Endpoints {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			e.Method, path(e), protection(e), guardList(e), handlerAt(e))
	}
	if err := w.Flush(); err != nil {
		return err
	}

	fmt.Printf("\n%d endpoints — %d protected, %d open", counts.Total, counts.Protected, counts.Open)
	if counts.Authorized > 0 {
		fmt.Printf(", %d with a permission check", counts.Authorized)
	}
	if counts.Conditional > 0 {
		fmt.Printf(", %d behind a condition", counts.Conditional)
	}
	fmt.Printf("\n%s\n", methodBreakdown(counts))
	// Where they live, because a mock server under tests/ is not the surface anyone calls.
	for _, row := range byDirectory(inv) {
		fmt.Printf("  %4d  %s\n", row.count, row.dir)
	}
	return nil
}

type dirCount struct {
	dir   string
	count int
}

func byDirectory(inv endpoints.Inventory) []dirCount {
	counts := map[string]int{}
	for _, e := range inv.Endpoints {
		parts := strings.Split(e.File, "/")
		if len(parts) > 2 {
			parts = parts[:2]
		}
		counts[strings.Join(parts, "/")]++
	}

	out := make([]dirCount, 0, len(counts))
	for dir, n := range counts {
		out = append(out, dirCount{dir, n})
	}
	sort.Slice(out, func(a, b int) bool { return out[a].count > out[b].count })
	return out
}

// Where the handler is written, which is where a reader is going next. The registration line is
// only the fallback: it says which handler, not what it does.
func handlerAt(e endpoints.Endpoint) string {
	if e.HandlerAt.File != "" {
		return fmt.Sprintf("%s:%d", e.HandlerAt.File, e.HandlerAt.Line)
	}
	return fmt.Sprintf("%s:%d (registration)", e.File, e.Line)
}

func path(e endpoints.Endpoint) string {
	if e.Conditional {
		return e.Path + " (conditional)"
	}
	return e.Path
}

// The column exists to be scanned down for the word that should not be there.
func protection(e endpoints.Endpoint) string {
	switch {
	case e.Protected() && e.Authorized():
		return "auth+perm"
	case e.Protected():
		return "auth"
	case e.Authorized():
		return "PERM ONLY"
	default:
		return "OPEN"
	}
}

func guardList(e endpoints.Endpoint) string {
	if len(e.Guards) == 0 {
		return "-"
	}
	names := make([]string, 0, len(e.Guards))
	for _, g := range e.Guards {
		names = append(names, shortName(g.Name))
	}
	return strings.Join(names, " ")
}

// deps.AuthorizerMdw.RequirePermission("x") reads as RequirePermission in a column.
func shortName(name string) string {
	if i := strings.IndexByte(name, '('); i >= 0 {
		name = name[:i]
	}
	if i := strings.LastIndex(name, "."); i >= 0 {
		name = name[i+1:]
	}
	return name
}

func methodBreakdown(c endpoints.Counts) string {
	methods := make([]string, 0, len(c.ByMethod))
	for method := range c.ByMethod {
		methods = append(methods, method)
	}
	sort.Strings(methods)

	parts := make([]string, 0, len(methods))
	for _, method := range methods {
		parts = append(parts, fmt.Sprintf("%s %d", method, c.ByMethod[method]))
	}
	return strings.Join(parts, "  ")
}
