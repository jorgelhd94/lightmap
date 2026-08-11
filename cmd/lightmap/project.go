package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/project"
)

func runProject(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: lightmap project <add|list|rm>")
	}
	switch args[0] {
	case "add":
		return runProjectAdd(args[1:])
	case "list":
		return runProjectList(args[1:])
	case "rm":
		return runProjectRemove(args[1:])
	default:
		return fmt.Errorf("unknown project command %q, expected add, list or rm", args[0])
	}
}

func runProjectAdd(args []string) error {
	fs := flag.NewFlagSet("project add", flag.ContinueOnError)
	name := fs.String("name", "", "what the reviewer will see, usually the repository name")
	repo := fs.String("repo", "", "clone URL or absolute path of the repository root; this is what lets an agent recognise the project")
	description := fs.String("description", "", "one line on what the project is")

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
	if existing, err := svc.projects.GetByName(ctx, *name); err == nil {
		fmt.Printf("%s  %s (already exists)\n", existing.ID, existing.Name)
		return nil
	} else if !errors.Is(err, project.ErrNotFound) {
		return err
	}

	created, err := svc.projectSvc.Create(ctx, app.SaveProjectInput{
		Name:        *name,
		Repo:        *repo,
		Description: *description,
	})
	if err != nil {
		return err
	}

	fmt.Printf("%s  %s\n", created.ID, created.Name)
	fmt.Println("\nThe agent finds this itself with resolve_project once the repo matches.")
	return nil
}

func runProjectList(args []string) error {
	fs := flag.NewFlagSet("project list", flag.ContinueOnError)
	cfg, err := loadConfig(fs, args)
	if err != nil {
		return err
	}
	svc, err := wire(cfg)
	if err != nil {
		return err
	}
	defer svc.db.Close()

	projects, err := svc.projectSvc.List(context.Background())
	if err != nil {
		return err
	}
	if len(projects) == 0 {
		fmt.Println("No projects yet. Add one with: lightmap project add --name <name>")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNAME\tREPO")
	for _, p := range projects {
		fmt.Fprintf(w, "%s\t%s\t%s\n", p.ID, p.Name, p.Repo)
	}
	return w.Flush()
}

func runProjectRemove(args []string) error {
	fs := flag.NewFlagSet("project rm", flag.ContinueOnError)
	name := fs.String("name", "", "name of the project to remove")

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
	found, err := svc.projects.GetByName(ctx, *name)
	if err != nil {
		return err
	}
	if err := svc.projectSvc.Delete(ctx, found.ID); err != nil {
		return err
	}

	fmt.Printf("removed %s  %s\n", found.ID, found.Name)
	return nil
}
