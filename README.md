# lighten

Reviewable plans for AI agents. An agent writes a plan over MCP; a human reads it as a graph
of steps with typed blocks, comments on the exact step or block that is wrong, and approves.
Only an approved plan is meant to unlock writing code.

This repository currently implements the **plan viewer** half of [idea.md](idea.md).
The code map (Go indexer, call graph, dead code, the graph MCP tool family) is a later version.

## What works today

- **Plan model** — a DAG of steps plus twelve typed block types, validated server-side. A
  malformed plan is rejected at the edge and never reaches the UI.
- **Review lifecycle** — `draft → in_review → changes_requested ⇄ in_review → approved → done`,
  with `rejected` as an exit. An approved plan is frozen: the agent can no longer edit it.
  Archiving is deliberately *orthogonal* to this — an archived plan keeps whatever status it had.
- **Comments anchored** to a block, a step, or the plan, each resolved with a written reply.
- **Archive, then delete** — archiving takes a plan out of the list and out of the agent's reach
  without touching the decision it records; an archived plan can be restored, or deleted for good.
  Deleting is refused on anything that was not archived first, so the one destructive action in
  the product takes two deliberate steps.
- **The plan as a document** — a sidebar with the review queue and a ⌘K palette, then the plan
  itself: a numbered spine of steps, the step DAG at the top, typed blocks rendered one
  component per type, a table of contents that tracks where you are, and one Open questions
  section collecting everything still awaiting a decision. Dark theme throughout.
- **Editing in place** — any block can be edited from the UI, through a typed form where one
  exists and a JSON editor everywhere else. Both go through the same server-side validation the
  agent's input does, and both are refused once a plan is approved.
- **Hand-drawn diagrams** — Mermaid stays the stored format; Excalidraw renders it as a sketch,
  toggleable per reader. Fonts ship in the binary, so nothing is fetched from a CDN.
- **The plan is in the reviewer's language.** The agent infers it from the conversation and
  stores a BCP 47 tag on the plan; the UI marks it and sets `lang` on the document. Prose
  follows the reviewer, identifiers never do — paths, symbols, routes and field names stay as
  they are in the codebase.
- **MCP server** over Streamable HTTP at `/mcp`, bearer-token authenticated.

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
| `flow_ref` | The call-graph flow a step touches (lights up with the code map) |
| `risk` | A targeted risk callout |
| `note` | A plain note |

Blocks are typed JSON validated against the domain, never MDX and never agent-authored HTML —
`diagram` accepts Mermaid only, rendered with scripting disabled. Prose fields are markdown
without `rehype-raw`, so embedded HTML is dropped rather than rendered. This is the deliberate
difference from MDX-based plan tools: nothing the agent writes is executed by the viewer.

## Quick start

```bash
make build          # builds the UI, then the Go binary that embeds it
./lighten seed      # a demo source and four plans, one of them in Spanish
./lighten serve     # http://localhost:8080
```

On Windows without `make`:

```powershell
cd web; pnpm install; pnpm run build; cd ..
go build -o lighten.exe ./cmd/lighten
.\lighten.exe seed
.\lighten.exe serve
```

With Docker:

```bash
docker compose up --build
```

`seed` is for looking around. For real use, skip it and register your own source instead —
otherwise the demo plans sit in the queue next to yours:

```bash
docker compose exec lighten lighten source add --name your-repo
docker compose exec lighten lighten source list
```

## Connecting Claude Code

Register a source for plans to hang off, then issue a token:

```bash
./lighten source add --name your-repo     # nothing discovers one until the indexer lands
./lighten token --login your-github-login --scope mcp --label "claude code"
```

Issue one token per person rather than sharing one — the plan records who created it.

`docker-compose.yml` ships with `LIGHTEN_MCP_OPEN=true` and the port bound to `127.0.0.1`,
so on your own machine you can skip the token entirely and register the server once for
every project:

```bash
claude mcp add --scope user --transport http lighten http://localhost:8080/mcp
```

A token is still honoured when sent, and an invalid one is still rejected. The moment the
port stops being loopback-only, drop `LIGHTEN_MCP_OPEN` and go back to tokens.

`.mcp.json` in the project you are working on:

```json
{
  "mcpServers": {
    "lighten": {
      "type": "http",
      "url": "http://localhost:8080/mcp",
      "headers": { "Authorization": "Bearer ${LIGHTEN_TOKEN}" }
    }
  }
}
```

### MCP tools

| Tool | What it is for |
|---|---|
| `list_sources` | Get a `source_id` before creating a plan |
| `create_plan` | Create the plan as steps + typed blocks; optionally publish it |
| `publish_plan` | Send a draft for review |
| `get_plan` | Read the plan back |
| `get_plan_status` | Poll while waiting for a decision |
| `get_plan_feedback` | Unresolved comments, anchored to step or block |
| `update_plan_step` | Revise one step, and optionally its blocks |
| `resolve_comment` | Close a comment with the reply describing the fix |
| `list_plans` | Find plans by source, status or title (archived ones are left out) |

Tool output is compact text sized for an LLM context window, not JSON to re-parse.

### The agent-side skill

The tools alone do not teach an agent *when* to plan or what a reviewable plan looks like.
[skills/lighten-plan](skills/lighten-plan/SKILL.md) does — copy it into the project the
agent works in, or into `~/.claude/skills/` for all of them. See
[skills/README.md](skills/README.md) for the install and the `.mcp.json` snippet.

There is deliberately **no tool that archives, restores or deletes a plan**. Those are the
reviewer's controls: an agent that could delete the plan you rejected would have no review loop
left. `get_plan` on an archived plan still works, and says out loud that it is archived.

## Architecture

Onion, with dependencies pointing inward only:

```
cmd/lighten          composition root: flags, wiring, serve/seed/token commands
internal/domain      plan, comment, source, user, auth — pure, no SQL and no HTTP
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
Deleting a plan relies on the `ON DELETE CASCADE` declared on its steps, blocks and comments,
so nothing is left orphaned.
`schema.sql` runs on every start and only creates what is missing, so a new column on an
existing table is added by the idempotent `addColumn` steps in `migrate`.
`plan_steps.refs` holds plain file paths for now; it becomes a join onto indexed symbols
(`step_refs` in the design doc) once the code map exists.

## Development

```bash
cd web && pnpm run dev     # Vite on :5173, proxying /api and /mcp to :8080
go run ./cmd/lighten serve # backend on :8080
```

```bash
go test ./...              # domain, use cases, SQLite round trips
cd web && pnpm run typecheck
```

## Configuration

| Variable | Default | Meaning |
|---|---|---|
| `LIGHTEN_PORT` | `8080` | Listen port |
| `LIGHTEN_DB` | `data/lighten.db` | SQLite file |
| `LIGHTEN_BASE_URL` | `http://localhost:8080` | Used for the plan links handed to the agent |
| `LIGHTEN_LOCAL_USER` | `local` | Identity the web UI acts as until GitHub login exists |
| `LIGHTEN_MCP_OPEN` | unset | `true` serves `/mcp` without a token, attributing calls to `LIGHTEN_LOCAL_USER`. Only set this while the port is bound to loopback |

## Not implemented yet

See [TODO.md](TODO.md) for the full list with context. The headlines:

- **GitHub App login.** The MCP API is properly authenticated with hashed bearer tokens, but the
  web UI attributes actions to `LIGHTEN_LOCAL_USER`. Set it to empty to require a token instead.
  Until real login lands, do not expose the UI beyond a trusted network.
- **The code map**: indexer, call graph, dead code, `trace_flow`/`impact_of` and the rest of the
  graph tool family. `flow_ref` blocks record the intent and will light up when it arrives.
- **The enforcement hook** that blocks edits without an approved plan.
- Sources are placeholders; nothing is cloned or watched yet.
