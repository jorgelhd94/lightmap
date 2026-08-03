package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/jorgelhd94/lighten/internal/domain/source"
)

// A plan has to hang off a source, and until the indexer lands there is nothing
// that discovers one. Without this command a clean install has nowhere to put a
// plan, and `seed` — which drags four demo plans along — is not an answer for
// real use.
func runSource(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: lighten source <add|list>")
	}
	switch args[0] {
	case "add":
		return runSourceAdd(args[1:])
	case "list":
		return runSourceList(args[1:])
	case "rm":
		return runSourceRemove(args[1:])
	default:
		return fmt.Errorf("unknown source command %q, expected add, list or rm", args[0])
	}
}

func runSourceAdd(args []string) error {
	fs := flag.NewFlagSet("source add", flag.ContinueOnError)
	name := fs.String("name", "", "what the reviewer will see, usually the repository name")
	kind := fs.String("kind", string(source.KindPlaceholder),
		"github, local_mount, local_push or placeholder")
	location := fs.String("location", "", "clone URL or path; free text until the indexer uses it")
	branch := fs.String("branch", "main", "default branch")

	cfg, err := loadConfig(fs, args)
	if err != nil {
		return err
	}
	if strings.TrimSpace(*name) == "" {
		return errors.New("--name is required")
	}

	svc, err := wire(cfg)
	if err != nil {
		return err
	}
	defer svc.db.Close()

	ctx := context.Background()
	if existing, err := svc.sources.GetByName(ctx, *name); err == nil {
		fmt.Printf("%s  %s (already exists)\n", existing.ID, existing.Name)
		return nil
	} else if !errors.Is(err, source.ErrNotFound) {
		return err
	}

	src, err := source.New(source.NewParams{
		ID:            svc.ids.NewID(),
		Kind:          source.Kind(*kind),
		Name:          *name,
		Location:      *location,
		DefaultBranch: *branch,
		Now:           svc.clock.Now(),
	})
	if err != nil {
		return err
	}
	if err := svc.sources.Create(ctx, src); err != nil {
		return err
	}

	fmt.Printf("%s  %s\n", src.ID, src.Name)
	fmt.Println("\nHand this id to the agent, or let it call list_sources.")
	return nil
}

func runSourceList(args []string) error {
	fs := flag.NewFlagSet("source list", flag.ContinueOnError)
	cfg, err := loadConfig(fs, args)
	if err != nil {
		return err
	}
	svc, err := wire(cfg)
	if err != nil {
		return err
	}
	defer svc.db.Close()

	sources, err := svc.sources.List(context.Background())
	if err != nil {
		return err
	}
	if len(sources) == 0 {
		fmt.Println("No sources yet. Add one with: lighten source add --name <name>")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tKIND\tNAME\tLOCATION")
	for _, s := range sources {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", s.ID, s.Kind, s.Name, s.Location)
	}
	return w.Flush()
}

func runSourceRemove(args []string) error {
	fs := flag.NewFlagSet("source rm", flag.ContinueOnError)
	name := fs.String("name", "", "name of the source to remove")

	cfg, err := loadConfig(fs, args)
	if err != nil {
		return err
	}
	if strings.TrimSpace(*name) == "" {
		return errors.New("--name is required")
	}

	svc, err := wire(cfg)
	if err != nil {
		return err
	}
	defer svc.db.Close()

	ctx := context.Background()
	src, err := svc.sources.GetByName(ctx, *name)
	if err != nil {
		return err
	}

	plans, err := svc.sources.DeleteIfEmpty(ctx, src.ID)
	if err != nil {
		return err
	}
	if plans > 0 {
		return fmt.Errorf("%q still has %d plan(s); archive and delete them first", src.Name, plans)
	}

	fmt.Printf("removed %s  %s\n", src.ID, src.Name)
	return nil
}
