package mcpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/source"
	"github.com/jorgelhd94/lightmap/internal/domain/user"
)

type stepInput struct {
	ID        string   `json:"id" jsonschema:"short id unique inside this plan, for example s1. It is a handle for update_plan_step and for anchoring comments; the reviewer never sees it, so never write it into prose — refer to a step by its title"`
	Parents   []string `json:"parents,omitempty" jsonschema:"ids of steps that must happen first; they must exist in this same plan"`
	Title     string   `json:"title" jsonschema:"one line describing what this step does; a label, not a sentence; 80 characters is a hard limit the server enforces, aim well under it, no trailing period"`
	Rationale string   `json:"rationale,omitempty" jsonschema:"why this step is needed, in one or two sentences. 280 characters is a hard limit the server enforces. Not a summary of what the blocks already show: if it needs a paragraph, it needs a block instead"`
	Risk      string   `json:"risk,omitempty" jsonschema:"low, med or high; defaults to low"`
	Refs      []string `json:"refs,omitempty" jsonschema:"files or symbols this step touches"`
}

type blockInput struct {
	Step    string         `json:"step,omitempty" jsonschema:"id of the step this block belongs to; omit to attach it to the whole plan"`
	Type    string         `json:"type" jsonschema:"one of: open_question, callout, risk, note, heading, diagram, api_contract, data_model, code, diff, file_tree, file_map, flow_ref"`
	Payload map[string]any `json:"payload" jsonschema:"fields for this block type. open_question{q,options?,recommended?,answer?} where recommended must be one of options; callout{tone,title?,text} where tone is info, decision, warning, danger or success; risk{level,text} where level is low, med or high; note{text}; heading{text,level?} where level is 2 or 3 and names a section of the document; diagram{source,kind?,caption?} where source is Mermaid syntax and kind must be mermaid, raw HTML or SVG is rejected, every node and edge label must be wrapped in double quotes as in A[\"do (x)\"] -->|\"call()\"| B because a bare parenthesis in a label is a parse error, and colours are the theme's job so no style or classDef lines; api_contract{method,route,summary?,status?,auth?,parameters?,responses?,request?,response?} where status is the success code such as 201, auth is a boolean, parameters is [{name,in?,type?,required?,description?}] with in one of body, query, path, header or cookie, and responses is [{status,description?,example?}]; data_model{name,fields,relations?,notes?} where fields is [{name,type,required?,pk?,fk?,notes?}] with fk pointing at the referenced column such as posts.id and pk implying required, and relations is [{from,to,cardinality,notes?}]; code{content,language?,filename?,annotations?:[{line,note}]}; diff{filename,patch} with patch in unified diff format; file_tree{entries:[{path,kind?,note?}],root?}; file_map{create?,modify?,delete?}; flow_ref{entry,depth?}"`
}

type createPlanInput struct {
	SourceID     string       `json:"source_id" jsonschema:"id of the repository this plan is about, as returned by ensure_source; work it out from the repository you are in rather than asking the human"`
	Title        string       `json:"title" jsonschema:"one line describing the change being planned"`
	Summary      string       `json:"summary,omitempty" jsonschema:"the problem and the outcome, in two or three sentences. 500 characters is a hard limit the server enforces. Not a table of contents for the steps below"`
	Language     string       `json:"language,omitempty" jsonschema:"BCP 47 tag for the language you wrote the plan in, such as en, es or pt-BR; infer it from the language the user is speaking to you in, and honour an explicit request to use another. Defaults to en"`
	Steps        []stepInput  `json:"steps" jsonschema:"the steps as a DAG; at least one is required"`
	Blocks       []blockInput `json:"blocks,omitempty" jsonschema:"typed blocks that carry questions, contracts, file maps and risks"`
	Publish      bool         `json:"publish,omitempty" jsonschema:"true sends it straight to review; false leaves it as a draft"`
	AgentSession string       `json:"agent_session,omitempty" jsonschema:"identifier of your session, used to trace which run produced the plan"`
}

type ensureSourceInput struct {
	Name     string `json:"name" jsonschema:"repository name as a human would say it, such as payments or acme-web"`
	Location string `json:"location,omitempty" jsonschema:"clone URL from git remote get-url origin, or the absolute path of the repository root when there is no remote"`
	Kind     string `json:"kind,omitempty" jsonschema:"github, local_mount, local_push or placeholder; omit it, the default is placeholder until an indexer claims the source"`
}

type planIDInput struct {
	PlanID string `json:"plan_id" jsonschema:"id returned by create_plan"`
}

type feedbackInput struct {
	PlanID string `json:"plan_id" jsonschema:"id returned by create_plan"`
	Since  string `json:"since,omitempty" jsonschema:"RFC3339 timestamp; only comments created after it are returned"`
}

type updateStepInput struct {
	PlanID    string        `json:"plan_id" jsonschema:"id of the plan to revise"`
	StepID    string        `json:"step_id" jsonschema:"id of the step inside that plan"`
	Title     *string       `json:"title,omitempty" jsonschema:"replaces the step title"`
	Rationale *string       `json:"rationale,omitempty" jsonschema:"replaces the step rationale"`
	Risk      *string       `json:"risk,omitempty" jsonschema:"replaces the risk: low, med or high"`
	Refs      *[]string     `json:"refs,omitempty" jsonschema:"replaces the whole list of references"`
	Parents   *[]string     `json:"parents,omitempty" jsonschema:"replaces the whole list of parent steps"`
	Blocks    *[]blockInput `json:"blocks,omitempty" jsonschema:"replaces every block anchored to this step"`
}

type blockEditInput struct {
	BlockID string         `json:"block_id" jsonschema:"id of the block, shown in square brackets by get_plan"`
	Payload map[string]any `json:"payload" jsonschema:"the complete new payload for this block, in the shape its type requires; it replaces the old one, so send every field you want to keep"`
}

type updateBlocksInput struct {
	PlanID string           `json:"plan_id" jsonschema:"id of the plan to revise"`
	Edit   []blockEditInput `json:"edit,omitempty" jsonschema:"rewrite blocks that already exist; each keeps its id and its place in the document"`
	Add    []blockInput     `json:"add,omitempty" jsonschema:"new plan-level blocks, appended after the existing ones; the step field is ignored here"`
	Remove []string         `json:"remove,omitempty" jsonschema:"ids of plan-level blocks that no longer belong in the plan"`
}

type resolveCommentInput struct {
	CommentID string `json:"comment_id" jsonschema:"id of the comment, as reported by get_plan_feedback"`
	Reply     string `json:"reply" jsonschema:"what you changed in response; it is shown to the reviewer"`
}

type listPlansInput struct {
	SourceID string `json:"source_id,omitempty" jsonschema:"restrict to one code source"`
	Status   string `json:"status,omitempty" jsonschema:"comma separated: draft, in_review, changes_requested, approved, done, rejected"`
	Query    string `json:"query,omitempty" jsonschema:"substring match on the title"`
	Limit    int    `json:"limit,omitempty" jsonschema:"maximum number of plans to return; defaults to 20"`
}

func (s *Server) serverFor(caller *user.User) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "lightmap",
		Title:   "LightMap plans",
		Version: s.version,
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name: "ensure_source",
		Description: "Resolve the source id for the repository you are working in, creating it the first time lightmap sees it. " +
			"Work it out yourself, never ask the human: name is the repository name and location is its clone URL " +
			"(git remote get-url origin), or the absolute path of the repository root when there is no remote. " +
			"The same repository always resolves to the same id however the URL is spelled, so call this before every create_plan.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ensureSourceInput) (*mcp.CallToolResult, any, error) {
		src, created, err := s.sources.Ensure(ctx, app.EnsureSourceInput{
			Name:     in.Name,
			Location: in.Location,
			Kind:     source.Kind(in.Kind),
		})
		if err != nil {
			return nil, nil, err
		}
		state := "existing"
		if created {
			state = "created"
		}
		return textResult(fmt.Sprintf("%s  %s (%s)\n", src.ID, renderSourceLine(src), state))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_sources",
		Description: "List the code sources plans are attached to. Use ensure_source instead when you need an id for the repository you are in.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		sources, err := s.sources.List(ctx)
		if err != nil {
			return nil, nil, err
		}
		if len(sources) == 0 {
			return textResult("no sources yet; ensure_source creates one from the repository you are in.")
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d source(s):\n", len(sources))
		for _, src := range sources {
			fmt.Fprintf(&b, "  %s  %s\n", src.ID, renderSourceLine(&src))
		}
		return textResult(b.String())
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "create_plan",
		Description: "Create a reviewable plan as a DAG of steps with typed blocks, rendered as a document the human reads top to bottom. " +
			"Use it before implementing anything non-trivial: the human approves here, and only an approved plan unlocks writing code.\n\n" +
			"Write it to be SCANNED, not read. A reviewer gives this ninety seconds before deciding whether to trust it. " +
			"Prose is the most expensive thing on the page and the first thing they skip, so every sentence has to earn its line:\n" +
			"- Hard budget. Summary: 3 sentences. Step rationale: 1, occasionally 2. Nothing else in prose at all.\n" +
			"- If you are explaining a mechanism, you wanted a block. A diagram, a data_model, a code snippet or a diff " +
			"says it faster and is what the reviewer actually looks at.\n" +
			"- Never restate a block in prose. The rationale says WHY the step exists; the blocks show WHAT it does.\n" +
			"- Cut every hedge, every \"note that\", every sentence that would survive being deleted.\n\n" +
			"What makes a plan worth reviewing:\n" +
			"- Standalone. It reads without the chat that produced it. No \"as discussed\" and no \"this revision changes\".\n" +
			"- Concrete. Real file names, real symbols, real data shapes taken from the codebase, never invented examples.\n" +
			"- Outcome first. Say what changes for the user, then put the mechanics in blocks.\n" +
			"- Committed. Resolve options down to one direction with a rationale; do not hand over a menu.\n" +
			"- Surface the irreversible bets early: wire formats, public ids, data-model shape, auth boundaries.\n" +
			"- Say what each step reuses before what it adds.\n\n" +
			"Reach for the visual blocks rather than prose: diagram for architecture and flow, data_model for schemas, " +
			"diff and annotated code for the change itself, file_tree and file_map for where it lands, api_contract for endpoints, " +
			"callout to make one decision or warning impossible to miss. " +
			"Put every unresolved decision in an open_question block, with options and the one you recommend; the UI collects them " +
			"all into a single Open questions section, so never scatter asks into the chat instead.\n\n" +
			"Prose renders as markdown: the plan summary, every step rationale, and the text of note, risk, callout, open_question " +
			"and data_model blocks. Use bold lead-ins, inline `code` for symbols and paths, and short lists. Raw HTML is never rendered.\n\n" +
			"Write the prose in the user's language, and set `language` to match. Infer it from the language they are speaking to " +
			"you in, and switch if they ask you to. This covers the title, the summary, step titles and rationales, and the text " +
			"inside blocks — the reviewer reads them. It does not cover identifiers: file paths, symbol names, step ids, HTTP " +
			"methods and routes, field names in data_model and api_contract, and code and diff contents stay exactly as they are " +
			"in the codebase.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in createPlanInput) (*mcp.CallToolResult, any, error) {
		blocks, err := toBlockDrafts(in.Blocks)
		if err != nil {
			return nil, nil, err
		}

		created, err := s.plans.CreatePlan(ctx, app.CreatePlanInput{
			SourceID:     in.SourceID,
			Title:        in.Title,
			Summary:      in.Summary,
			Language:     in.Language,
			Steps:        toStepDrafts(in.Steps),
			Blocks:       blocks,
			CreatedBy:    caller.ID,
			AgentSession: in.AgentSession,
			Publish:      in.Publish,
		})
		if err != nil {
			return nil, nil, err
		}
		return s.renderPlanResult(ctx, created)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "publish_plan",
		Description: "Send a draft plan for human review. The plan becomes read-only for you once it is approved.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in planIDInput) (*mcp.CallToolResult, any, error) {
		published, err := s.plans.PublishPlan(ctx, in.PlanID)
		if err != nil {
			return nil, nil, err
		}
		return s.renderPlanResult(ctx, published)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_plan",
		Description: "Read a plan back: its steps, blocks and how much feedback is still open.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in planIDInput) (*mcp.CallToolResult, any, error) {
		p, err := s.plans.GetPlan(ctx, in.PlanID)
		if err != nil {
			return nil, nil, err
		}
		return s.renderPlanResult(ctx, p)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_plan_status",
		Description: "Check where a plan stands in the review cycle. Poll this while waiting for approval.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in planIDInput) (*mcp.CallToolResult, any, error) {
		p, err := s.plans.GetPlan(ctx, in.PlanID)
		if err != nil {
			return nil, nil, err
		}
		pending, err := s.plans.Feedback(ctx, p.ID, nil)
		if err != nil {
			return nil, nil, err
		}
		return textResultf("plan %s [%s] %q\nurl: %s\nunresolved comments: %d\nimplementation unlocked: %t\n%s",
			p.ID, p.Status, p.Title, s.plans.PlanURL(p.ID), len(pending),
			p.Status.UnlocksImplementation(), nextStepHint(p.Status))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_plan_feedback",
		Description: "Read the unresolved review comments, anchored to the step or block they are about. " +
			"Call this when a plan comes back as changes_requested.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in feedbackInput) (*mcp.CallToolResult, any, error) {
		var since *time.Time
		if in.Since != "" {
			parsed, err := time.Parse(time.RFC3339, in.Since)
			if err != nil {
				return nil, nil, fmt.Errorf("since: expected an RFC3339 timestamp: %w", err)
			}
			since = &parsed
		}

		p, err := s.plans.GetPlan(ctx, in.PlanID)
		if err != nil {
			return nil, nil, err
		}
		comments, err := s.plans.Feedback(ctx, in.PlanID, since)
		if err != nil {
			return nil, nil, err
		}
		return textResult(renderFeedback(p, comments, s.userNames(ctx), s.plans.PlanURL(p.ID)))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "update_plan_step",
		Description: "Revise one step of a plan, and optionally replace the blocks anchored to it. " +
			"Only fields you send are changed. Approved plans are frozen and cannot be edited.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in updateStepInput) (*mcp.CallToolResult, any, error) {
		patch := plan.StepPatch{
			Title:     in.Title,
			Rationale: in.Rationale,
			Refs:      in.Refs,
			ParentIDs: in.Parents,
		}
		if in.Risk != nil {
			risk := plan.Risk(*in.Risk)
			patch.Risk = &risk
		}
		if in.Blocks != nil {
			blocks, err := toBlockDrafts(*in.Blocks)
			if err != nil {
				return nil, nil, err
			}
			patch.Blocks = &blocks
		}

		updated, _, err := s.plans.UpdateStep(ctx, in.PlanID, in.StepID, patch)
		if err != nil {
			return nil, nil, err
		}
		return s.renderPlanResult(ctx, updated)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "update_plan_blocks",
		Description: "Revise the blocks that hang off the whole plan — the diagram, the data model, the API " +
			"contract, the file map. Send only the ones you are changing. Blocks anchored to a step belong " +
			"to update_plan_step, and this tool refuses them. Approved plans are frozen and cannot be edited. " +
			"After renaming anything the steps mention, check these too: leaving them on the old name is the " +
			"most common way a revised plan ends up contradicting itself.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in updateBlocksInput) (*mcp.CallToolResult, any, error) {
		patch := plan.BlockPatch{Remove: in.Remove}
		for i, edit := range in.Edit {
			payload, err := json.Marshal(edit.Payload)
			if err != nil {
				return nil, nil, fmt.Errorf("edit[%d].payload: %w", i, err)
			}
			patch.Edit = append(patch.Edit, plan.BlockEdit{BlockID: edit.BlockID, Payload: payload})
		}
		if len(in.Add) > 0 {
			added, err := toBlockDrafts(in.Add)
			if err != nil {
				return nil, nil, err
			}
			patch.Add = added
		}

		updated, err := s.plans.UpdateBlocks(ctx, in.PlanID, patch)
		if err != nil {
			return nil, nil, err
		}
		return s.renderPlanResult(ctx, updated)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "resolve_comment",
		Description: "Close a review comment with the reply describing what you changed. Do this after fixing the plan, not before.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in resolveCommentInput) (*mcp.CallToolResult, any, error) {
		resolved, err := s.plans.ResolveComment(ctx, in.CommentID, in.Reply)
		if err != nil {
			return nil, nil, err
		}
		remaining, err := s.plans.Feedback(ctx, resolved.PlanID, nil)
		if err != nil {
			return nil, nil, err
		}
		return textResultf("comment %s resolved on %s.\n%d unresolved comment(s) left.\n",
			resolved.ID, resolved.Anchor(), len(remaining))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_plans",
		Description: "Find plans by source, status or title. Plans a human has archived are left out; " +
			"archiving is how they take a plan out of circulation, so do not plan against one.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listPlansInput) (*mcp.CallToolResult, any, error) {
		filter := app.PlanFilter{SourceID: in.SourceID, Query: in.Query, Limit: in.Limit}
		if filter.Limit <= 0 {
			filter.Limit = 20
		}
		for _, raw := range strings.Split(in.Status, ",") {
			raw = strings.TrimSpace(raw)
			if raw == "" {
				continue
			}
			status, err := plan.ParseStatus(raw)
			if err != nil {
				return nil, nil, err
			}
			filter.Statuses = append(filter.Statuses, status)
		}

		summaries, err := s.plans.ListPlans(ctx, filter)
		if err != nil {
			return nil, nil, err
		}
		items := make([]planListItem, 0, len(summaries))
		for _, summary := range summaries {
			items = append(items, planListItem{
				ID:            summary.ID,
				Status:        string(summary.Status),
				Title:         summary.Title,
				Steps:         summary.StepCount,
				OpenQuestions: summary.OpenQuestions,
				Unresolved:    summary.UnresolvedComments,
			})
		}
		return textResult(renderPlanList(items))
	})

	return server
}

func (s *Server) renderPlanResult(ctx context.Context, p *plan.Plan) (*mcp.CallToolResult, any, error) {
	comments, err := s.plans.ListComments(ctx, p.ID)
	if err != nil {
		return nil, nil, err
	}

	var src *source.Source
	if found, err := s.sources.Get(ctx, p.SourceID); err == nil {
		src = found
	}
	return textResult(renderPlan(p, src, comments, s.userNames(ctx), s.plans.PlanURL(p.ID), s.clock.Now()))
}

func toStepDrafts(steps []stepInput) []plan.StepDraft {
	out := make([]plan.StepDraft, 0, len(steps))
	for _, s := range steps {
		out = append(out, plan.StepDraft{
			ID:        s.ID,
			ParentIDs: s.Parents,
			Title:     s.Title,
			Rationale: s.Rationale,
			Risk:      plan.Risk(s.Risk),
			Refs:      s.Refs,
		})
	}
	return out
}

func toBlockDrafts(blocks []blockInput) ([]plan.BlockDraft, error) {
	out := make([]plan.BlockDraft, 0, len(blocks))
	for i, b := range blocks {
		payload, err := json.Marshal(b.Payload)
		if err != nil {
			return nil, fmt.Errorf("blocks[%d].payload: %w", i, err)
		}
		out = append(out, plan.BlockDraft{
			StepID:  b.Step,
			Type:    plan.BlockType(b.Type),
			Payload: payload,
		})
	}
	return out, nil
}
