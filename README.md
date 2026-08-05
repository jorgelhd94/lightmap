# LightMap

Reviewable plans for AI agents. An agent writes a plan over MCP; a human reads it as a document
of typed blocks, comments on the exact block that is wrong, and approves. Only an approved plan
is meant to unlock writing code.

This repository currently implements the **plan viewer** half of [idea.md](idea.md).
The code map (Go indexer, call graph, dead code, the graph MCP tool family) is a later version.

## What works today

- **Plan model** — one ordered list of thirteen typed block types, validated server-side. A
  malformed plan is rejected at the edge and never reaches the UI. Document order is the whole
  structure; `heading` blocks name its parts, and the outline is derived from them on every read.
- **Review lifecycle** — `draft → in_review → changes_requested ⇄ in_review → approved → done`,
  with `rejected` as an exit. An approved plan is frozen: the agent can no longer edit it.
  Archiving is deliberately *orthogonal* to this — an archived plan keeps whatever status it had.
- **Comments anchored** to a block or to the plan, each resolved with a written reply. A comment
  on a `heading` is a comment on the section it opens.
- **Archive, then delete** — archiving takes a plan out of the list and out of the agent's reach
  without touching the decision it records; an archived plan can be restored, or deleted for good.
  Deleting is refused on anything that was not archived first, so the one destructive action in
  the product takes two deliberate steps.
- **The review queue** — a sidebar of plans with a ⌘K palette, filters by source and status, and
  per-row signals: block count, open questions, unresolved comments and the highest risk the plan
  states. Dark theme throughout, fonts in the binary, nothing fetched from a CDN.

**The plan view is being rebuilt from zero.** A person edits the prose — `note`, `heading`, lists,
`quote`, `divider`, `callout` and `risk`, with bold, italic, strike, inline code and links stored
as markdown inside the prose fields, the form the agent already writes. Everything else the agent
authors over MCP and the UI only draws: `code`, `diff`, `file_tree` and `flow_ref` have renderers,
the rest show a placeholder until they do. **No block is ever lost** — a type with no renderer
still round-trips its payload untouched, so a save returns the document exactly as it arrived. Everything on the page is editable,
which means a block of any other type is left out of the document and dropped by the next save.
Renderers are being added one type at a time; until they are, do not open a plan you care about. Whole-document saves are guarded by a revision number: a write
against a document someone else has since changed is refused with a 409 rather than silently
overwriting it.
- **The plan is in the reviewer's language.** The agent infers it from the conversation and
  stores a BCP 47 tag on the plan; the UI marks it and sets `lang` on the document. Prose
  follows the reviewer, identifiers never do — paths, symbols, routes and field names stay as
  they are in the codebase.
- **MCP server** over Streamable HTTP at `/mcp`.

There is **no authentication anywhere**. LightMap runs on the machine of the person using it,
the port is bound to loopback, and the user identity exists only so a plan records who wrote
it. Do not put this on a network. Real authentication arrives with the GitHub App.

### Block types

| Block | Carries |
|---|---|
| `open_question` | A decision the plan needs from the human, with options, a recommendation and an answer |
| `callout` | One line the reader must not miss, toned info / decision / warning / danger / success |
| `diagram` | A Mermaid diagram: architecture, sequence, data flow |
| `data_model` | A schema as a field table, with primary and foreign keys and relations |
| `api_contract` | Method, route, auth, parameters and responses |
| `code` | A snippet with a filename, a language and optional per-line annotations |
| `diff` | A unified diff, rendered with added and removed lines coloured |
| `file_tree` | Directory structure with per-entry notes |
| `file_map` | Files grouped into create / modify / delete |
| `flow_ref` | The call-graph flow the change touches (lights up with the code map) |
| `heading` | Names a part of the document; level 2 is a section, 3 a subsection |
| `risk` | A targeted risk callout |
| `note` | A plain note |

Blocks are typed JSON validated against the domain, never MDX and never agent-authored HTML —
`diagram` accepts Mermaid only, and raw HTML or SVG is refused by the validator. This is the deliberate
difference from MDX-based plan tools: nothing the agent writes is executed by the viewer.

## Quick start

```bash
make build          # builds the UI, then the Go binary that embeds it
./lightmap seed      # a demo source and four plans, one of them in Spanish
./lightmap serve     # http://localhost:8080
```

On Windows without `make`:

```powershell
cd web; pnpm install; pnpm run build; cd ..
go build -o lightmap.exe ./cmd/lightmap
.\lightmap.exe seed
.\lightmap.exe serve
```

With Docker:

```bash
docker compose up --build
```

`seed` is for looking around. For real use, skip it and register your own source instead —
otherwise the demo plans sit in the queue next to yours:

```bash
docker compose exec lightmap lightmap source add --name your-repo
docker compose exec lightmap lightmap source list
```

## Connecting Claude Code

No credentials, no headers. Register the server once and every project on the machine
sees it:

```bash
claude mcp add --scope user --transport http lightmap http://localhost:8080/mcp
```

Plans written over MCP are attributed to `LIGHTMAP_AGENT_USER`, so the review trail
distinguishes what the agent wrote from what you decided.

### MCP tools

| Tool | What it is for |
|---|---|
| `ensure_source` | Resolve the `source_id` for the repository the agent is in, creating it once |
| `list_sources` | List the sources plans are filed under |
| `create_plan` | Create the plan as one ordered document of typed blocks; optionally publish it |
| `publish_plan` | Send a draft for review |
| `get_plan` | Read the plan back, every block with the id that addresses it |
| `get_plan_status` | Poll while waiting for a decision |
| `get_plan_feedback` | Unresolved comments, anchored to the block they are about |
| `update_plan_blocks` | Revise the document: edit, add, move or remove blocks by id |
| `resolve_comment` | Close a comment with the reply describing the fix |
| `list_plans` | Find plans by source, status or title (archived ones are left out) |

Tool output is compact text sized for an LLM context window, not JSON to re-parse.

### The agent-side skill

The tools alone do not teach an agent *when* to plan or what a reviewable plan looks like.
[skills/lightmap-plan](skills/lightmap-plan/SKILL.md) does — copy it into the project the
agent works in, or into `~/.claude/skills/` for all of them. See
[skills/README.md](skills/README.md) for the install and the `.mcp.json` snippet.

There is deliberately **no tool that archives, restores or deletes a plan**. Those are the
reviewer's controls: an agent that could delete the plan you rejected would have no review loop
left. `get_plan` on an archived plan still works, and says out loud that it is archived.

## Architecture

Onion, with dependencies pointing inward only:

```
cmd/lightmap          composition root: flags, wiring, serve/source/seed commands
internal/domain      plan, comment, source, user — pure, no SQL and no HTTP
internal/app         use cases and the ports they need (repositories, clock, ids)
internal/infra       SQLite (database/sql + modernc.org/sqlite, no CGO), system clock, ids
internal/delivery    httpapi (chi REST for the UI) and mcpapi (MCP tools) — two adapters,
                     one set of use cases
internal/ui          the embedded frontend build
web                  React + TypeScript + Vite + Tailwind
```

The lifecycle lives in the domain. The API hands the UI an `actions` object saying which
transitions are legal right now, so the frontend renders buttons instead of reimplementing
the state machine.

### Storage

SQLite on `/data`, WAL mode, foreign keys on. Backups are a copy of the volume.
Deleting a plan relies on the `ON DELETE CASCADE` declared on its blocks and comments,
so nothing is left orphaned. Replacing a plan's blocks detaches the comments anchored to the ones
that went, rather than deleting them — losing the feedback would defeat the point of the review.
`schema.sql` runs on every start and only creates what is missing, so a new column on an
existing table is added by the idempotent `addColumn` steps in `migrate`.
Blocks carry no hand-authored refs; anchoring them to indexed symbols (`block_refs` in the design
doc) is derived from their payloads once the code map exists.

## Development

```bash
cd web && pnpm run dev     # Vite on :5173, proxying /api and /mcp to :8080
go run ./cmd/lightmap serve # backend on :8080
```

```bash
go test ./...              # domain, use cases, SQLite round trips
cd web && pnpm run typecheck
```

## Configuration

| Variable | Default | Meaning |
|---|---|---|
| `LIGHTMAP_PORT` | `8080` | Listen port |
| `LIGHTMAP_DB` | `data/lightmap.db` | SQLite file |
| `LIGHTMAP_BASE_URL` | `http://localhost:8080` | Used for the plan links handed to the agent |
| `LIGHTMAP_LOCAL_USER` | `local` | Identity the web UI acts as until GitHub login exists |
| `LIGHTMAP_AGENT_USER` | `agent` | Identity plans written over MCP are attributed to |

## Not implemented yet

See [TODO.md](TODO.md) for the full list with context. The headlines:

- **Any authentication at all.** There is none, by design for a single-user local tool: the UI
  acts as `LIGHTMAP_LOCAL_USER` and MCP as `LIGHTMAP_AGENT_USER`. Keep the port on loopback.
  The GitHub App is what makes this multi-user.
- **The code map**: indexer, call graph, dead code, `trace_flow`/`impact_of` and the rest of the
  graph tool family. `flow_ref` blocks record the intent and will light up when it arrives.
- **The enforcement hook** that blocks edits without an approved plan.
- Sources are placeholders; nothing is cloned or watched yet.
