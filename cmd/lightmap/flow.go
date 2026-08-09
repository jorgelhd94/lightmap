package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strings"
	"text/tabwriter"
)

type flowNode struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Label   string `json:"label"`
	File    string `json:"file"`
	Symbol  string `json:"symbol"`
	Line    int    `json:"line"`
	Service string `json:"service"`
}

type flowDocument struct {
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	Entry  string     `json:"entry"`
	Commit string     `json:"commit"`
	Nodes  []flowNode `json:"nodes"`
}

// runFlow checks a stored trace against the code as it stands now. It runs on the dev machine
// because that is where the repository is — the server has the flow and no code at all.
func runFlow(args []string) error {
	if len(args) == 0 || args[0] != "check" {
		return fmt.Errorf("usage: lightmap flow check <flow-id> [repo] [--server URL]")
	}

	fs := flag.NewFlagSet("flow check", flag.ContinueOnError)
	server := fs.String("server", envOr("LIGHTMAP_BASE_URL", "http://localhost:8080"), "where the flow is stored")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return fmt.Errorf("which flow? pass the id from its URL")
	}

	repo := "."
	if fs.NArg() > 1 {
		repo = fs.Arg(1)
	}

	doc, err := fetchFlow(*server, fs.Arg(0))
	if err != nil {
		return err
	}
	if doc.Commit == "" {
		return fmt.Errorf("flow %q records no commit, so there is nothing to compare it against", doc.Name)
	}

	changed, err := changedSince(repo, doc.Commit)
	if err != nil {
		return err
	}
	return reportStaleness(repo, doc, changed)
}

// symbolsTouched reads the function names git puts in each hunk header, which is a cheap enclosing
// scope for free — no parsing of our own, and it survives the line numbers shifting.
func symbolsTouched(repo, commit, file string) map[string]bool {
	out, err := exec.Command("git", "-C", repo, "diff", "--unified=0", commit+"..HEAD", "--", file).Output()
	if err != nil {
		return nil
	}

	names := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.HasPrefix(line, "@@") {
			continue
		}
		context := line[strings.LastIndex(line, "@@")+2:]
		for _, word := range strings.FieldsFunc(context, func(r rune) bool {
			return !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
		}) {
			names[word] = true
		}
	}
	return names
}

func fetchFlow(server, id string) (*flowDocument, error) {
	res, err := http.Get(strings.TrimRight(server, "/") + "/api/flows/" + id)
	if err != nil {
		return nil, fmt.Errorf("reading the flow: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("reading the flow: %s", res.Status)
	}

	var doc flowDocument
	if err := json.NewDecoder(res.Body).Decode(&doc); err != nil {
		return nil, fmt.Errorf("reading the flow: %w", err)
	}
	return &doc, nil
}

// git already records exactly what moved, so nothing here hashes or watches anything.
func changedSince(repo, commit string) (map[string]bool, error) {
	cmd := exec.Command("git", "-C", repo, "diff", "--name-only", commit+"..HEAD")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git diff against %s: %w", commit[:min(7, len(commit))], err)
	}

	changed := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			changed[line] = true
		}
	}
	return changed, nil
}

// A node whose code moved is suspect, never wrong. Over-reporting is the safe direction: this says
// look here, and must never say this is fine when it is not.
//
// File granularity alone answers "re-trace everything" the moment the gap is more than a few
// commits, which is no answer. The symbol each node stores is what narrows it: git names the
// enclosing function in every hunk header, so a file that changed elsewhere leaves the node alone.
func reportStaleness(repo string, doc *flowDocument, changed map[string]bool) error {
	touched := map[string]map[string]bool{}
	var suspect []flowNode

	for _, n := range doc.Nodes {
		if !changed[n.File] {
			continue
		}
		if n.Symbol != "" {
			if _, read := touched[n.File]; !read {
				touched[n.File] = symbolsTouched(repo, doc.Commit, n.File)
			}
			// An empty set means git named no function in any hunk, so fall back to the file.
			if len(touched[n.File]) > 0 && !touched[n.File][n.Symbol] {
				continue
			}
		}
		suspect = append(suspect, n)
	}

	fmt.Printf("%s — traced at %s, %d nodes\n", doc.Name, doc.Commit[:min(7, len(doc.Commit))], len(doc.Nodes))
	if len(suspect) == 0 {
		fmt.Printf("Nothing this trace cites has changed since. %d file(s) moved elsewhere.\n", len(changed))
		return nil
	}

	fmt.Printf("\n%d of %d nodes cite a file that has changed since the trace:\n\n", len(suspect), len(doc.Nodes))
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "KIND\tLABEL\tWHERE")
	sort.Slice(suspect, func(a, b int) bool { return suspect[a].File < suspect[b].File })
	for _, n := range suspect {
		fmt.Fprintf(w, "%s\t%s\t%s:%d\n", n.Kind, n.Label, n.File, n.Line)
	}
	if err := w.Flush(); err != nil {
		return err
	}

	fmt.Printf("\nRe-trace only these segments. Copy the untouched ones forward verbatim: a whole\n")
	fmt.Printf("re-trace rephrases what nobody touched, and a change list full of that is unread.\n")
	return nil
}
