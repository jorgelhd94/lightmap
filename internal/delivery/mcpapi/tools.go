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
	"github.com/jorgelhd94/lightmap/internal/domain/project"
	"github.com/jorgelhd94/lightmap/internal/domain/user"
)

type blockInput struct {
	Type    string         `json:"type" jsonschema:"one of: open_question, callout, note, heading, list_item, quote, divider, diagram, api_contract, data_model, code, diff, file_tree"`
	Payload map[string]any `json:"payload" jsonschema:"fields for this block type. open_question{questions:[{q,options?,recommended?,multi?,chosen?,answer?}]} where ONE BLOCK IS A SET of questions — put everything the reviewer must decide about one part of the plan in a single block rather than one block each; recommended must be one of options, multi lets them pick more than one, and chosen and answer are theirs to fill in, the picked options and the words they added, both read back by get_plan; callout{tone,title?,text} where tone is info, decision, warning, danger or success — this is also how a risk is stated, with danger for what could lose money, auth or data and warning for scope you cut, and a plan carries its loudest one into the review queue; note{text}; heading{text,level?} where level is 2 or 3 and names a section of the document; list_item{text,marker?,checked?,indent?} where marker is bullet, ordered or todo, checked ticks a todo, indent is 0 to 5, and ONE BLOCK IS ONE ITEM — send consecutive list_item blocks and the list is drawn around them, so never put a whole list in a single block and never number an ordered item yourself; quote{text}; divider{} for a rule between two parts of the document; diagram{source,kind?,caption?} where source is Mermaid syntax and kind must be mermaid, raw HTML or SVG is rejected, every node and edge label must be wrapped in double quotes as in A[\"do (x)\"] -->|\"call()\"| B because a bare parenthesis in a label is a parse error, and colours are the theme's job so no style or classDef lines; api_contract{method,route,summary?,status?,auth?,parameters?,responses?,request?,response?} where status is the success code such as 201, auth is a boolean, parameters is [{name,in?,type?,required?,description?}] with in one of body, query, path, header or cookie, and responses is [{status,description?,example?}]; data_model{name,fields,relations?,notes?} where fields is [{name,type,required?,pk?,fk?,notes?}] with fk pointing at the referenced column such as posts.id and pk implying required, and relations is [{from,to,cardinality,notes?}]; code{content,language?,filename?,annotations?:[{line,note}]} where content is SOURCE — what the repository holds today or what you are proposing to write — with language the language it is written in and filename its path; a mock of a screen, a table or a list of explanations is not code however it is laid out, and reaching for language text is the sign those words wanted note or list_item blocks instead; an annotation labels one line in a few words and never runs to a sentence, because the reviewer cannot edit this block and the whole of it takes a single comment; diff{filename,patch} with patch in unified diff format; file_tree{entries:[{path,kind?,note?,change?}],root?} where change is add, modify or delete and is what says where a change lands — the folders are derived from the paths, so send full paths and never spell the hierarchy out"`
}

type createPlanInput struct {
	ProjectID    string       `json:"project_id" jsonschema:"id of the repository this plan is about, as returned by ensure_source; work it out from the repository you are in rather than asking the human"`
	Title        string       `json:"title" jsonschema:"one line describing the change being planned"`
	Summary      string       `json:"summary,omitempty" jsonschema:"the problem and the outcome, in two or three sentences. 500 characters is a hard limit the server enforces. Not a table of contents for the blocks below"`
	Language     string       `json:"language,omitempty" jsonschema:"BCP 47 tag for the language you wrote the plan in, such as en, es or pt-BR; infer it from the language the user is speaking to you in, and honour an explicit request to use another. Defaults to en"`
	Blocks       []blockInput `json:"blocks,omitempty" jsonschema:"typed blocks that carry questions, contracts, diagrams and file trees"`
	Publish      bool         `json:"publish,omitempty" jsonschema:"true sends it straight to review; false leaves it as a draft"`
	AgentSession string       `json:"agent_session,omitempty" jsonschema:"identifier of your session, used to trace which run produced the plan"`
}

type resolveProjectInput struct {
	Repo string `json:"repo,omitempty" jsonschema:"clone URL from git remote get-url origin, or the absolute path of the repository root when there is no remote; this is what makes a match certain"`
	Name string `json:"name,omitempty" jsonschema:"repository name as a human would say it, such as payments or acme-web; only ever a hint, never proof"`
}

type createProjectInput struct {
	Name        string `json:"name" jsonschema:"what the human calls this project"`
	Repo        string `json:"repo,omitempty" jsonschema:"clone URL or absolute path of the repository root, so the project is recognised next time without asking"`
	Description string `json:"description,omitempty" jsonschema:"one line on what the project is; 300 characters is a hard limit"`
}

type planIDInput struct {
	PlanID string `json:"plan_id" jsonschema:"id returned by create_plan"`
}

type feedbackInput struct {
	PlanID string `json:"plan_id" jsonschema:"id returned by create_plan"`
	Since  string `json:"since,omitempty" jsonschema:"RFC3339 timestamp; only comments created after it are returned"`
}

type blockEditInput struct {
	BlockID string         `json:"block_id" jsonschema:"id of the block, shown in square brackets by get_plan"`
	Payload map[string]any `json:"payload" jsonschema:"the complete new payload for this block, in the shape its type requires; it replaces the old one, so send every field you want to keep"`
}

type blockInsertInput struct {
	blockInput
	After *string `json:"after,omitempty" jsonschema:"where it goes: the id of the block it follows, shown in square brackets by get_plan. An empty string puts it at the top of the document, and leaving it out appends to the end. Anchoring to a block this same call removes or moves is an error"`
}

type blockMoveInput struct {
	BlockID string  `json:"block_id" jsonschema:"id of the block to move, shown in square brackets by get_plan"`
	After   *string `json:"after,omitempty" jsonschema:"where it goes: the id of the block it follows. An empty string moves it to the top of the document, and leaving it out moves it to the end"`
}

type updateBlocksInput struct {
	PlanID string             `json:"plan_id" jsonschema:"id of the plan to revise"`
	Edit   []blockEditInput   `json:"edit,omitempty" jsonschema:"rewrite blocks that already exist; each keeps its id and its place in the document"`
	Add    []blockInsertInput `json:"add,omitempty" jsonschema:"new blocks, each placed by its after field; several sharing one anchor land in the order you list them"`
	Move   []blockMoveInput   `json:"move,omitempty" jsonschema:"blocks that belong somewhere else in the document; a move keeps the block's id and its comments, so it reads as one reordering rather than a removal and a rewrite"`
	Remove []string           `json:"remove,omitempty" jsonschema:"ids of blocks that no longer belong in the plan"`
}

type resolveCommentInput struct {
	CommentID string `json:"comment_id" jsonschema:"id of the comment, as reported by get_plan_feedback"`
	Reply     string `json:"reply" jsonschema:"what you changed in response; it is shown to the reviewer"`
}

type listPlansInput struct {
	ProjectID string `json:"project_id,omitempty" jsonschema:"restrict to one code source"`
	Status    string `json:"status,omitempty" jsonschema:"comma separated: draft, in_review, changes_requested, approved, done, rejected"`
	Query     string `json:"query,omitempty" jsonschema:"substring match on the title"`
	Limit     int    `json:"limit,omitempty" jsonschema:"maximum number of plans to return; defaults to 20"`
}

func (s *Server) serverFor(caller *user.User) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "lightmap",
		Title:   "LightMap plans",
		Version: s.version,
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name: "resolve_project",
		Description: "Work out which LightMap project the repository you are in belongs to. Never creates one. " +
			"Pass repo as the clone URL from git remote get-url origin, or the absolute path of the repository root " +
			"when there is no remote; the same repository resolves the same way however the URL is spelled. " +
			"A repo match is certain and you can go straight to create_plan with it. Anything else is not: " +
			"show the human the candidates it returns, ask which project this is, and only then call create_project " +
			"or use the id they pick. Do not guess, and do not file a plan under a project nobody chose.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in resolveProjectInput) (*mcp.CallToolResult, any, error) {
		match, err := s.projects.Resolve(ctx, in.Repo, in.Name)
		if err != nil {
			return nil, nil, err
		}
		if match.Confident {
			return textResultf("certain: %s  %s\nthis is the project; use its id for create_plan.\n",
				match.Project.ID, renderProjectLine(match.Project))
		}

		var b strings.Builder
		if match.Project != nil {
			fmt.Fprintf(&b, "uncertain: %s  %s matches by name only, which two checkouts can share.\n",
				match.Project.ID, renderProjectLine(match.Project))
		} else {
			b.WriteString("no match: lightmap has never seen this repository.\n")
		}
		b.WriteString(renderProjectList(match.Candidates))
		b.WriteString("\nask the human which project this is, or whether to create one, before going further.\n")
		return textResult(b.String())
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "create_project",
		Description: "Create a project to file plans under. Only call this after the human has said to: resolve_project " +
			"tells you when it cannot identify the repository, and inventing a project they did not ask for scatters " +
			"their plans across duplicates that are tedious to merge.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in createProjectInput) (*mcp.CallToolResult, any, error) {
		created, err := s.projects.Create(ctx, app.SaveProjectInput{
			Name:        in.Name,
			Description: in.Description,
			Repo:        in.Repo,
		})
		if err != nil {
			return nil, nil, err
		}
		return textResultf("%s  %s (created)\n", created.ID, renderProjectLine(created))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_projects",
		Description: "List the projects plans are filed under. Use resolve_project instead when you need the one for the repository you are in.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		projects, err := s.projects.List(ctx)
		if err != nil {
			return nil, nil, err
		}
		return textResult(renderProjectList(projects))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "create_plan",
		Description: "Create a reviewable plan: one document of typed blocks, read top to bottom in the order you send them. " +
			"Use it before implementing anything non-trivial: the human approves here, and only an approved plan unlocks writing code.\n\n" +
			"Write it to be SCANNED, not read. A reviewer gives this ninety seconds before deciding whether to trust it. " +
			"Prose is the most expensive thing on the page and the first thing they skip, so every sentence has to earn its line:\n" +
			"- Hard budget. Summary: 3 sentences. A note: a short paragraph. Nothing else in prose at all.\n" +
			"- If you are explaining a mechanism, you wanted a block. A diagram, a data_model, a code snippet or a diff " +
			"says it faster and is what the reviewer actually looks at.\n" +
			"- Never restate a block in prose. A note says WHY; the block beside it shows WHAT.\n" +
			"- Cut every hedge, every \"note that\", every sentence that would survive being deleted.\n\n" +
			"Order and headings are the plan's only structure, so they carry the weight a step list used to. " +
			"Put the work in the order it happens, open each part with a heading block that names it in at most 80 " +
			"characters, and let the blocks that follow the heading be that part. Level 2 is a section, level 3 is a " +
			"subsection, and a document with no headings is one the reviewer cannot navigate.\n\n" +
			"What makes a plan worth reviewing:\n" +
			"- Standalone. It reads without the chat that produced it. No \"as discussed\" and no \"this revision changes\".\n" +
			"- Concrete. Real file names, real symbols, real data shapes taken from the codebase, never invented examples.\n" +
			"- Outcome first. Say what changes for the user, then put the mechanics in blocks.\n" +
			"- Committed. Resolve options down to one direction with a rationale; do not hand over a menu.\n" +
			"- Surface the irreversible bets early: wire formats, public ids, data-model shape, auth boundaries.\n" +
			"- Say what the change reuses before what it adds.\n\n" +
			"Reach for the visual blocks rather than prose: diagram for architecture and flow, data_model for schemas, " +
			"diff and annotated code for the change itself, file_tree for where it lands and what happens to each file, api_contract for endpoints, " +
			"callout to make one decision or warning impossible to miss. " +
			"Put every unresolved decision in an open_question block, with options and the one you recommend; the UI collects them " +
			"all into a single Open questions section, so never scatter asks into the chat instead.\n\n" +
			"Rules the server checks and reports back on, because they are what decides whether a plan gets read:\n" +
			"- A callout is one line, budgeted far tighter than a note. Keep `danger` for what loses money, auth or data and " +
			"use `warning` for scope you cut — past two dangers the reader stops seeing any of them.\n" +
			"- Keep sentences under 30 words. Past that a reviewer takes in less than half of one.\n" +
			"- Keep a block under six sentences. Past that it is a section, and a section wants a heading of its own.\n" +
			"- One list_item is one sentence. A second sentence belongs to its own item or to the note beside the list.\n" +
			"- Bold is a pointer at the one phrase they must not miss. Two in a block cancel each other, and a document " +
			"where most blocks carry one is pointing at itself — keep it under half of them.\n" +
			"- Never stack more than three prose blocks in a row. Put a diagram, data_model, code, diff or file_tree between " +
			"them; a wall of text is skimmed, and the structured blocks are what the eye lands on.\n" +
			"- A precise number needs evidence beside it. \"the 16 call sites are unaffected\" is unverifiable from the plan " +
			"and invites the question it was meant to close: either list them in a block or write it without the count. " +
			"A number you measured — \"1019 errors before and 1019 after\" — is the opposite, and worth its own line.\n\n" +
			"Write it the way you would say it to a colleague standing next to you. What gives an agent-written plan away is " +
			"not its length, it is the register: verbless fragments used as punchlines (\"Hence the gate.\", \"No flags.\"), " +
			"three-part lists where two would do (\"no X, no Y and no Z\"), and the grand equation that restates the paragraph " +
			"it closes (\"the permission is the feature flag\"). Say the thing plainly once and move on; the reviewer is reading " +
			"to decide, not to be persuaded.\n\n" +
			"Inline markdown — bold, italic, strike, `code` and links — renders in the text of note, heading, quote, " +
			"list_item and callout blocks, and nowhere else. The plan summary and every field of a structured block " +
			"(an api_contract summary, a data_model note, an open_question, a file_tree note, a diagram caption) are " +
			"plain text, and markdown written there reaches the reviewer as literal asterisks and backticks — those " +
			"blocks already set their paths and symbols apart on their own. " +
			"A list is not markdown inside a note — it is a run of list_item blocks, which is what lets the reviewer " +
			"comment on one bullet. Raw HTML is never rendered.\n\n" +
			"Write the prose in the user's language, and set `language` to match. Infer it from the language they are speaking to " +
			"you in, and switch if they ask you to. This covers the title, the summary, heading text and the text " +
			"inside blocks — the reviewer reads them. It does not cover identifiers: file paths, symbol names, block ids, HTTP " +
			"methods and routes, field names in data_model and api_contract, and code and diff contents stay exactly as they are " +
			"in the codebase.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in createPlanInput) (*mcp.CallToolResult, any, error) {
		blocks, err := toBlockDrafts(in.Blocks)
		if err != nil {
			return nil, nil, err
		}

		created, err := s.plans.CreatePlan(ctx, app.CreatePlanInput{
			ProjectID:    in.ProjectID,
			Title:        in.Title,
			Summary:      in.Summary,
			Language:     in.Language,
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
		Description: "Read a plan back: every block in document order with the id that addresses it, and how much feedback is still open.",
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
		Description: "Read the unresolved review comments, anchored to the block they are about. " +
			"Call this when a plan comes back as changes_requested. A comment marked as having had its " +
			"block change since it was written is one you may have already addressed — re-read that block " +
			"before answering it, and say what you changed when you close it.",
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
		outdated, err := s.plans.OutdatedComments(ctx, in.PlanID, comments)
		if err != nil {
			return nil, nil, err
		}
		return textResult(renderFeedback(p, comments, s.userNames(ctx), s.plans.PlanURL(p.ID), outdated))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "update_plan_blocks",
		Description: "Revise a plan's blocks — the heading, the note, the diagram, the data model, the API " +
			"contract, the file map. It owns every block in the document; send only the ones you are changing. " +
			"Order is the plan's structure, so add and move both take an `after` block id: put a new section " +
			"where it belongs rather than at the bottom, and move a block instead of removing and re-adding it, " +
			"which would lose its comments and read as two changes. Approved plans are frozen and cannot be " +
			"edited. After renaming anything, check every block that mentions it: leaving one on the old name " +
			"is the most common way a revised plan contradicts itself.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in updateBlocksInput) (*mcp.CallToolResult, any, error) {
		patch := plan.BlockPatch{Remove: in.Remove}
		for i, edit := range in.Edit {
			payload, err := json.Marshal(edit.Payload)
			if err != nil {
				return nil, nil, fmt.Errorf("edit[%d].payload: %w", i, err)
			}
			patch.Edit = append(patch.Edit, plan.BlockEdit{BlockID: edit.BlockID, Payload: payload})
		}
		for i, add := range in.Add {
			payload, err := json.Marshal(add.Payload)
			if err != nil {
				return nil, nil, fmt.Errorf("add[%d].payload: %w", i, err)
			}
			patch.Add = append(patch.Add, plan.BlockInsert{
				Draft: plan.BlockDraft{Type: plan.BlockType(add.Type), Payload: payload},
				At:    anchorFrom(add.After),
			})
		}
		for _, move := range in.Move {
			patch.Move = append(patch.Move, plan.BlockMove{
				BlockID: move.BlockID,
				At:      anchorFrom(move.After),
			})
		}

		updated, err := s.plans.UpdateBlocks(ctx, in.PlanID, patch)
		if err != nil {
			return nil, nil, err
		}
		return s.renderPlanResult(ctx, updated)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "resolve_comment",
		Description: "Close a review comment with the reply describing what you changed. The reply is required here: closing feedback silently would let a plan look reviewed without anything having been fixed. Do this after fixing the plan, not before.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in resolveCommentInput) (*mcp.CallToolResult, any, error) {
		// The domain lets a reviewer close their own remark unanswered; an agent owes the answer.
		if strings.TrimSpace(in.Reply) == "" {
			return nil, nil, fmt.Errorf("%w: reply must say what you changed", plan.ErrValidation)
		}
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
		filter := app.PlanFilter{ProjectID: in.ProjectID, Query: in.Query, Limit: in.Limit}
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
		items := make([]planListItem, 0, len(summaries.Items))
		for _, summary := range summaries.Items {
			items = append(items, planListItem{
				ID:            summary.ID,
				Status:        string(summary.Status),
				Title:         summary.Title,
				Blocks:        summary.BlockCount,
				OpenQuestions: summary.OpenQuestions,
				Unresolved:    summary.UnresolvedComments,
			})
		}
		return textResult(renderPlanList(items))
	})

	s.addFlowTools(server)
	s.addProcessTools(server)

	return server
}

func (s *Server) renderPlanResult(ctx context.Context, p *plan.Plan) (*mcp.CallToolResult, any, error) {
	comments, err := s.plans.ListComments(ctx, p.ID)
	if err != nil {
		return nil, nil, err
	}

	var src *project.Project
	if found, err := s.projects.Get(ctx, p.ProjectID); err == nil {
		src = found
	}
	return textResult(renderPlan(p, src, comments, s.userNames(ctx), s.plans.PlanURL(p.ID), s.clock.Now()))
}

// An absent after means the end of the document; an explicit empty one means the top.
func anchorFrom(after *string) *plan.Anchor {
	switch {
	case after == nil:
		return nil
	case *after == "":
		return plan.Top()
	default:
		return plan.After(*after)
	}
}

func toBlockDrafts(blocks []blockInput) ([]plan.BlockDraft, error) {
	out := make([]plan.BlockDraft, 0, len(blocks))
	for i, b := range blocks {
		payload, err := json.Marshal(b.Payload)
		if err != nil {
			return nil, fmt.Errorf("blocks[%d].payload: %w", i, err)
		}
		out = append(out, plan.BlockDraft{
			Type:    plan.BlockType(b.Type),
			Payload: payload,
		})
	}
	return out, nil
}
