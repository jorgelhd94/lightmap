package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/project"
)

func runPlan(args []string) error {
	if len(args) == 0 {
		return errors.New("expected a plan command: move")
	}
	switch args[0] {
	case "move":
		return runPlanMove(args[1:])
	default:
		return fmt.Errorf("unknown plan command %q, expected move", args[0])
	}
}

func runPlanMove(args []string) error {
	fs := flag.NewFlagSet("plan move", flag.ContinueOnError)
	to := fs.String("to", "", "name of the source to file the plans under")
	from := fs.String("from", "", "move every plan currently under this source")
	planID := fs.String("plan", "", "move a single plan by id")

	cfg, err := loadConfig(fs, args)
	if err != nil {
		return err
	}
	if strings.TrimSpace(*to) == "" {
		return errors.New("--to is required")
	}
	if (*from == "") == (*planID == "") {
		return errors.New("pass exactly one of --from or --plan")
	}

	svc, err := wire(cfg)
	if err != nil {
		return err
	}
	defer svc.db.Close()

	ctx := context.Background()
	target, err := svc.projects.GetByName(ctx, *to)
	if err != nil {
		if errors.Is(err, project.ErrNotFound) {
			return fmt.Errorf("no source named %q; create it with: lightmap source add --name %s", *to, *to)
		}
		return err
	}

	ids, err := plansToMove(ctx, svc, *from, *planID)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		fmt.Println("nothing to move")
		return nil
	}

	for _, id := range ids {
		moved, err := svc.plans.MovePlan(ctx, id, target.ID)
		if err != nil {
			return fmt.Errorf("moving %s: %w", id, err)
		}
		fmt.Printf("moved %s  %s\n", moved.ID, moved.Title)
	}
	fmt.Printf("\n%d plan(s) now under %s\n", len(ids), target.Name)
	return nil
}

func plansToMove(ctx context.Context, svc *services, from, planID string) ([]string, error) {
	if planID != "" {
		return []string{planID}, nil
	}

	origin, err := svc.projects.GetByName(ctx, from)
	if err != nil {
		if errors.Is(err, project.ErrNotFound) {
			return nil, fmt.Errorf("no source named %q", from)
		}
		return nil, err
	}

	// Archived plans are hidden from the list view, and refiling has to reach them too.
	var ids []string
	for _, archived := range []bool{false, true} {
		found, err := svc.plans.ListPlans(ctx, app.PlanFilter{ProjectID: origin.ID, Archived: archived, Limit: 500})
		if err != nil {
			return nil, err
		}
		for _, summary := range found.Items {
			ids = append(ids, summary.ID)
		}
	}
	return ids, nil
}
