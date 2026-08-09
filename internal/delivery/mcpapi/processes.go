package mcpapi

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/jorgelhd94/lightmap/internal/domain/process"
)

type stateInput struct {
	Key    string `json:"key" jsonschema:"your handle for this state, referenced by the transitions"`
	Name   string `json:"name" jsonschema:"what a person calls it: Settled, Validating"`
	Kind   string `json:"kind" jsonschema:"initial, active, waiting, success or failure. Exactly one state is initial and at least one is an ending"`
	Detail string `json:"detail,omitempty" jsonschema:"one line on what being in this state means"`
	File   string `json:"file" jsonschema:"where the state is declared"`
	Symbol string `json:"symbol,omitempty" jsonschema:"the type or constant it belongs to"`
	Line   int    `json:"line"`
}

type transitionInput struct {
	From    string `json:"from" jsonschema:"key of the state it leaves"`
	To      string `json:"to" jsonschema:"key of the state it reaches"`
	Trigger string `json:"trigger" jsonschema:"what causes it, as the system names it: a task type, a route, a scheduled tick"`
	Detail  string `json:"detail,omitempty"`
	Flow    string `json:"flow,omitempty" jsonschema:"key of the flow that carries it out, matching the key you give create_flow"`
	File    string `json:"file" jsonschema:"where the move happens"`
	Symbol  string `json:"symbol,omitempty" jsonschema:"the function that performs it"`
	Line    int    `json:"line"`
	Unwired bool   `json:"unwired,omitempty" jsonschema:"nothing in the source emits the trigger, so the move cannot happen; say so rather than leaving it out"`
}

type createProcessInput struct {
	ProjectID   string            `json:"project_id"`
	Name        string            `json:"name" jsonschema:"what a person calls the thing: bank payout, KYC session"`
	Entity      string            `json:"entity" jsonschema:"what the states belong to, as the code names it: AccountOrderState"`
	Summary     string            `json:"summary,omitempty"`
	Commit      string            `json:"commit,omitempty" jsonschema:"git rev-parse HEAD"`
	States      []stateInput      `json:"states"`
	Transitions []transitionInput `json:"transitions,omitempty"`
}

func (s *Server) addProcessTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: "create_process",
		Description: "Record the life of one thing across every trigger that touches it: the states it can be in " +
			"and what moves it between them.\n\n" +
			"Use this when a flow cannot hold the answer. A payout created by a request, validated by a queue, " +
			"sent by another and settled by a provider's webhook is not one path — a flowchart is sequential and " +
			"cannot express it, and drawing it as one gives sixty nodes nobody reads. The lifecycle says WHEN " +
			"things happen; each transition names the flow that says WHAT happens, and `create_flow` records " +
			"those separately with a matching `key`.\n\n" +
			"Exactly one state is `initial` and at least one is an ending, `success` or `failure`. A lifecycle " +
			"with no start cannot be read from anywhere and one with no ending claims the thing never finishes; " +
			"both are a trace that stopped halfway, and the server refuses them.\n\n" +
			"Every state and transition carries file and line, the same rule flows carry.\n\n" +
			"Mark a transition `unwired` when nothing in the source emits its trigger — `lightmap tasks` is what " +
			"tells you. Draw it anyway: the code intends the move, and a reader has to see that it cannot happen. " +
			"A lifecycle that quietly omits it looks complete and is not.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in createProcessInput) (*mcp.CallToolResult, any, error) {
		created, err := s.processes.CreateProcess(ctx, processDraftOf(in))
		if err != nil {
			return nil, nil, err
		}
		return textResult(renderProcess(created, s.processes.ProcessURL(created.ID)))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "update_process",
		Description: "Re-record a lifecycle you already captured, keeping its id so the flows that belong to " +
			"it and every link into it survive the correction.\n\n" +
			"Send the whole thing, not a patch. The server diffs it against what it replaces, and the row worth " +
			"the exercise is a transition that gained or lost its producer: nothing fails when an event simply " +
			"stops being published, no test goes red, and orders pile up in a state nothing can leave.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in updateProcessInput) (*mcp.CallToolResult, any, error) {
		updated, changes, err := s.processes.UpdateProcess(ctx, in.ProcessID, processDraftOf(in.createProcessInput))
		if err != nil {
			return nil, nil, err
		}
		return textResult(renderProcess(updated, s.processes.ProcessURL(updated.ID)) + renderChanges(changes))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_processes",
		Description: "The lifecycles already recorded for a project.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listFlowsInput) (*mcp.CallToolResult, any, error) {
		found, err := s.processes.ListProcesses(ctx, in.ProjectID)
		if err != nil {
			return nil, nil, err
		}
		if len(found) == 0 {
			return textResult("no lifecycles recorded yet for this project.")
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d lifecycle(s)\n", len(found))
		for _, p := range found {
			fmt.Fprintf(&b, "  %s  %s — %s (%d states, %d flows)\n    %s\n",
				p.ID, p.Name, p.Entity, p.StateCount, p.FlowCount, s.processes.ProcessURL(p.ID))
		}
		return textResult(b.String())
	})
}

func renderProcess(p *process.Process, url string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "process %s %q over %s\nurl: %s\n", p.ID, p.Name, p.Entity, url)
	fmt.Fprintf(&b, "\n%d state(s), %d transition(s)\n", len(p.States), len(p.Transitions))

	if stuck := p.Stuck(); len(stuck) > 0 {
		b.WriteString("\nnothing can leave these, and they are not endings:\n")
		for _, s := range stuck {
			fmt.Fprintf(&b, "  %s (%s:%d)\n", s.Name, s.File, s.Line)
		}
	}
	if unwired := p.Unwired(); len(unwired) > 0 {
		b.WriteString("\nnothing emits these triggers, so the move cannot happen:\n")
		for _, t := range unwired {
			fmt.Fprintf(&b, "  %s → %s on %s\n", t.From, t.To, t.Trigger)
		}
	}

	missing := []string{}
	for _, t := range p.Transitions {
		if t.Flow == "" && !t.Unwired {
			missing = append(missing, t.Trigger)
		}
	}
	if len(missing) > 0 {
		fmt.Fprintf(&b, "\n%d transition(s) name no flow. Trace them with create_flow and give each the key\n"+
			"this lifecycle refers to, or the reader can see when it happens and never what it does.\n", len(missing))
	}
	return b.String()
}

type updateProcessInput struct {
	ProcessID string `json:"process_id" jsonschema:"id of the lifecycle to re-record, from its URL or list_processes"`
	createProcessInput
}

// Both tools read the same input, so a field added to one cannot go missing from the other.
func processDraftOf(in createProcessInput) process.Draft {
	d := process.Draft{
		ProjectID: in.ProjectID,
		Name:      in.Name,
		Entity:    in.Entity,
		Summary:   in.Summary,
		Commit:    in.Commit,
	}
	for _, st := range in.States {
		d.States = append(d.States, process.State{
			Key: st.Key, Name: st.Name, Kind: process.StateKind(st.Kind),
			Detail: st.Detail, File: st.File, Symbol: st.Symbol, Line: st.Line,
		})
	}
	for _, t := range in.Transitions {
		d.Transitions = append(d.Transitions, process.Transition{
			From: t.From, To: t.To, Trigger: t.Trigger, Detail: t.Detail, Flow: t.Flow,
			File: t.File, Symbol: t.Symbol, Line: t.Line, Unwired: t.Unwired,
		})
	}
	return d
}
