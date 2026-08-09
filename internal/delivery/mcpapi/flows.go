package mcpapi

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/jorgelhd94/lightmap/internal/domain/flow"
	"github.com/jorgelhd94/lightmap/internal/domain/trace"
)

type flowNodeInput struct {
	Key     string `json:"key" jsonschema:"your handle for this node, referenced by the edges; any short string, unique within the flow"`
	Kind    string `json:"kind" jsonschema:"entry, guard, step, decision, write, enqueue, external, callback or exit"`
	Label   string `json:"label" jsonschema:"what goes on the box, at most 60 characters; a name, never a sentence"`
	Detail  string `json:"detail,omitempty" jsonschema:"one line under the label saying what happens here"`
	File    string `json:"file" jsonschema:"path of the file this happens in, relative to the repository root"`
	Symbol  string `json:"symbol,omitempty" jsonschema:"the function or method it sits in, which is what survives an edit above it"`
	Line    int    `json:"line" jsonschema:"the line it is at"`
	Service string `json:"service,omitempty" jsonschema:"which service the file belongs to, when the flow crosses more than one"`
}

type flowEdgeInput struct {
	From  string `json:"from" jsonschema:"key of the node this leaves"`
	To    string `json:"to" jsonschema:"key of the node it reaches"`
	Label string `json:"label,omitempty" jsonschema:"what the branch was, when the source is a decision"`
	Kind  string `json:"kind,omitempty" jsonschema:"call or queue; queue is a hop nothing calls across and is drawn detached"`
}

type createFlowInput struct {
	ProjectID string          `json:"project_id" jsonschema:"id of the repository this flow is in, from resolve_project"`
	ProcessID string          `json:"process_id,omitempty" jsonschema:"id of the lifecycle this path belongs to, from create_process"`
	Key       string          `json:"key,omitempty" jsonschema:"how that lifecycle refers to this path, matching a transition's flow field"`
	Name      string          `json:"name" jsonschema:"the name a person uses for it, such as bank payout; never its route"`
	Entry     string          `json:"entry" jsonschema:"where it starts, such as POST /account/bank-payouts or a scheduled tick"`
	Summary   string          `json:"summary,omitempty" jsonschema:"one paragraph on what it does and when it runs"`
	Gaps      string          `json:"gaps" jsonschema:"what you did NOT follow: branches skipped, error paths not chased. Required, and a trace claiming none is claiming to have read every branch"`
	Commit    string          `json:"commit,omitempty" jsonschema:"the commit the trace was taken at, from git rev-parse HEAD"`
	Nodes     []flowNodeInput `json:"nodes"`
	Edges     []flowEdgeInput `json:"edges,omitempty"`
}

func (s *Server) addFlowTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: "create_flow",
		Description: "Record one traced process as a diagram a human reads: what a request does from its route to " +
			"its response, or what a message sets off. A flow describes what the code does today and proposes " +
			"nothing, so it has no review lifecycle — use create_plan for a change.\n\n" +
			"A node is a BOUNDARY the flow crosses, never a function. That is what turns the two hundred " +
			"functions a request passes through into the dozen boxes someone can actually read: the route, the " +
			"middleware that can refuse it, the branch whose sides end somewhere different, the write, the " +
			"enqueue, the call leaving the system, the response. Everything between two boundaries belongs " +
			"inside the arrow and is not drawn.\n\n" +
			"Every node carries file and line, and the server refuses one that does not. A box a reader cannot " +
			"jump to may have been invented, and one invented box costs the whole diagram its credit. Cite what " +
			"you actually opened.\n\n" +
			"`gaps` is required for the same reason. Say which branches you skipped and which error paths you " +
			"did not chase; a trace that admits its gaps is useful and one that looks complete and is not will " +
			"be trusted exactly once.\n\n" +
			"Use `kind: queue` on the edge into work handed to a queue. Nothing calls across that line, so it is " +
			"drawn detached — and you cannot find the far side by reading, which is what `lightmap tasks` is for.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in createFlowInput) (*mcp.CallToolResult, any, error) {
		created, err := s.flows.CreateFlow(ctx, draftOf(in))
		if err != nil {
			return nil, nil, err
		}
		return textResult(renderFlow(created, s.flows.FlowURL(created.ID)))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "update_flow",
		Description: "Re-record a flow you already traced, keeping its id. Use this rather than tracing it " +
			"again as a new one: a lifecycle transition names this flow, the sidebar links to it, and somebody " +
			"may have its URL open — a fresh id breaks all three.\n\n" +
			"Send the whole trace, not a patch. The server diffs it against the recording it replaces and " +
			"reports what moved: a step gone, a branch that appeared, a queue hop that is no longer there. That " +
			"difference is the reason to re-record rather than delete and start over.\n\n" +
			"`lightmap flow check <id> <repo>` names the nodes citing code that has changed since the trace was " +
			"taken. Re-read those and copy the rest forward as they are: a whole re-trace rephrases what nobody " +
			"touched, and a change list full of that is one nobody reads.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in updateFlowInput) (*mcp.CallToolResult, any, error) {
		updated, changes, err := s.flows.UpdateFlow(ctx, in.FlowID, draftOf(in.createFlowInput))
		if err != nil {
			return nil, nil, err
		}
		return textResult(renderFlow(updated, s.flows.FlowURL(updated.ID)) + renderChanges(changes))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_flows",
		Description: "The processes already traced for a project, so an existing one can be read instead of traced again.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listFlowsInput) (*mcp.CallToolResult, any, error) {
		found, err := s.flows.ListFlows(ctx, in.ProjectID)
		if err != nil {
			return nil, nil, err
		}
		if len(found) == 0 {
			return textResult("no flows traced yet for this project.")
		}

		var b strings.Builder
		fmt.Fprintf(&b, "%d flow(s)\n", len(found))
		for _, f := range found {
			fmt.Fprintf(&b, "  %s  %s — %s (%d nodes)\n    %s\n",
				f.ID, f.Name, f.Entry, f.NodeCount, s.flows.FlowURL(f.ID))
		}
		return textResult(b.String())
	})
}

type listFlowsInput struct {
	ProjectID string `json:"project_id,omitempty" jsonschema:"restrict to one project"`
}

func renderFlow(f *flow.Flow, url string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "flow %s %q\nurl: %s\nentry: %s\n", f.ID, f.Name, url, f.Entry)
	if crosses := f.Crosses(); len(crosses) > 1 {
		fmt.Fprintf(&b, "crosses: %s\n", strings.Join(crosses, " → "))
	}
	fmt.Fprintf(&b, "\n%d node(s):\n", len(f.Nodes))
	for _, n := range f.Nodes {
		fmt.Fprintf(&b, "  [%s] %-9s %s  (%s:%d)\n", n.ID, n.Kind, n.Label, n.File, n.Line)
	}
	b.WriteString("\nhand the url over. A flow is read, not approved, so there is nothing to publish.\n")
	return b.String()
}

type updateFlowInput struct {
	FlowID string `json:"flow_id" jsonschema:"id of the flow to re-record, from its URL or list_flows"`
	createFlowInput
}

func draftOf(in createFlowInput) flow.Draft {
	d := flow.Draft{
		ProjectID: in.ProjectID,
		ProcessID: in.ProcessID,
		Key:       in.Key,
		Name:      in.Name,
		Entry:     in.Entry,
		Summary:   in.Summary,
		Gaps:      in.Gaps,
		Commit:    in.Commit,
	}
	for _, n := range in.Nodes {
		d.Nodes = append(d.Nodes, flow.Node{
			Key: n.Key, Kind: flow.Kind(n.Kind), Label: n.Label, Detail: n.Detail,
			File: n.File, Symbol: n.Symbol, Line: n.Line, Service: n.Service,
		})
	}
	for _, e := range in.Edges {
		d.Edges = append(d.Edges, flow.Edge{
			From: e.From, To: e.To, Label: e.Label, Kind: flow.EdgeKind(e.Kind),
		})
	}
	return d
}

// renderChanges puts the structural rows first and counts the citations that merely shifted, so a
// re-trace of a busy file does not bury the one step that disappeared.
func renderChanges(changes []trace.Change) string {
	if len(changes) == 0 {
		return "\nnothing changed since the last recording.\n"
	}

	notable := trace.Notable(changes)
	var b strings.Builder
	fmt.Fprintf(&b, "\n%d change(s) against the recording this replaces:\n", len(changes))
	for _, c := range notable {
		fmt.Fprintf(&b, "  %s\n", c)
	}
	if shifted := len(changes) - len(notable); shifted > 0 {
		fmt.Fprintf(&b, "  and %d citation(s) that only moved\n", shifted)
	}
	return b.String()
}
