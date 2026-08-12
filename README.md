# LightMap

[![CI](https://github.com/jorgelhd94/lightmap/actions/workflows/ci.yml/badge.svg)](https://github.com/jorgelhd94/lightmap/actions/workflows/ci.yml)
[![Docker Hub](https://img.shields.io/docker/v/jorgelhd94/lightmap?label=docker&sort=semver)](https://hub.docker.com/r/jorgelhd94/lightmap)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**Reviewable plans and readable code flows for AI agents.** Two halves of the same problem, both
driven over MCP:

- An agent writes a **plan**; a human reads it as a document of typed blocks, comments on the
  exact block that is wrong, and approves. Only an approved plan is meant to unlock writing code.
- An agent traces a **flow**; a human reads it as a diagram whose every box cites the file and
  line it came from, and a **lifecycle** above it says which states a thing moves between.

A plan proposes a change and is approved. A flow reports what the code does today and is only
read — so it carries no status, no revision and no review loop.

The code map that both were designed to sit on top of — Go indexer, call graph, dead code, the
graph MCP tool family described in [idea.md](idea.md) — is a later version.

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
- **The review queue** — filters by status, per-row signals for open questions and unresolved
  comments, and a ⌘K palette over plans, flows and lifecycles. Navigation is two columns: a rail
  picks the feature, the panel beside it is that feature's own menu. Dark theme throughout, fonts
  in the binary, nothing from a CDN.
- **Flows** — a traced path drawn on a canvas, nine node kinds from `entry` to `exit`, every one
  of them carrying the file and line it was read from; the domain refuses a node without them,
  because one invented box costs the whole drawing its credit. Queue hops are drawn detached,
  since nothing calls across a queue.
- **Lifecycles** — the second layer a flowchart cannot hold: the states a thing moves between,
  each transition naming the flow that carries it out. `Stuck()` derives the answer no chain of
  flows gives — which states nothing can leave that are not endings — and a transition nothing
  emits is drawn and marked rather than omitted. Both canvases are laid out with dagre.
- **Drift** — `lightmap flow check` asks git what moved since the commit a trace carries and
  reports the nodes that cite it, narrowed by the symbol each node stores rather than by file
  alone. `lightmap routes` and `lightmap tasks` scan a chi router and an asynq queue for the
  endpoint and event inventory a trace is written against.

**The plan view is being rebuilt from zero.** A person edits the prose — `note`, `heading`, lists,
`quote`, `divider` and `callout`, with bold, italic, strike, inline code and links stored
as markdown inside the prose fields, the form the agent already writes. Everything else the agent
authors over MCP and the UI only draws — all thirteen types, with `open_question` answered in
place. **No block is ever lost** — a type with no renderer
still round-trips its payload untouched, so a save returns the document exactly as it arrived.
Whole-document saves are guarded by a revision number: a write against a document someone else
has since changed is refused with a 409 rather than silently overwriting it.
- **The plan is in the reviewer's language.** The agent infers it from the conversation and
  stores a BCP 47 tag on the plan; the UI marks it and sets `lang` on the document. Prose
  follows the reviewer, identifiers never do — paths, symbols, routes and field names stay as
  they are in the codebase.
- **MCP server** over Streamable HTTP at `/mcp`.

There is **no authentication anywhere**. LightMap runs on the machine of the person using it,
the port is bound to loopback, and the user identity exists only so a plan records who wrote
it. Do not put this on a network. Every action belongs to a single `Guest` user; there is no sign-in and no token anywhere.

### Block types

| Block | Carries |
|---|---|
| `open_question` | A set of decisions the plan needs from the human: options, a recommendation, single or multiple choice, and the answers they pick or write |
| `callout` | One line the reader must not miss, toned info / decision / warning / danger / success |
| `diagram` | A Mermaid diagram: architecture, sequence, data flow |
| `data_model` | A schema as a field table, with primary and foreign keys and relations |
| `api_contract` | Method, route, auth, parameters and responses |
| `code` | A snippet with a filename, a language and optional per-line annotations |
| `diff` | A unified diff, rendered with added and removed lines coloured |
| `file_tree` | Where the change lands: a tree with an add/modify/delete badge and a note per file |
| `heading` | Names a part of the document; level 2 is a section, 3 a subsection |
| `list_item` | One item of a list; consecutive items are drawn as one |
| `quote` | Words that are not the plan's own |
| `divider` | A rule where the document turns to something else |
| `note` | A plain note |

Blocks are typed JSON validated against the domain, never MDX and never agent-authored HTML —
`diagram` accepts Mermaid only, and raw HTML or SVG is refused by the validator. This is the deliberate
difference from MDX-based plan tools: nothing the agent writes is executed by the viewer.

## Quick start

```bash
docker run -d --name lightmap \
  -p 127.0.0.1:8080:8080 \
  -v lightmap-data:/data \
  jorgelhd94/lightmap:latest
```

Open http://localhost:8080. Images are published for `linux/amd64` and `linux/arm64`; the
loopback binding is not decoration — see the warning below.

Your plans live in the `lightmap-data` volume, not in the image, so pulling a newer one keeps
them. Pin a version rather than `latest` if that matters to you: an upgrade can migrate the
database, and a migration is not reversible. It copies the database to `<db>.v<n>.bak` before
touching it, and an older binary refuses a database a newer one has written rather than
corrupting it — but the backup it leaves is the only way back.

### From source

```bash
make build          # builds the UI, then the Go binary that embeds it
./lightmap seed      # a demo project and four plans, one of them in Spanish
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

`seed` is for looking around. For real use, skip it and create your own project instead —
otherwise the demo plans sit in the queue next to yours:

```bash
docker compose exec lightmap lightmap project add --name your-repo --repo git@github.com:you/your-repo.git
docker compose exec lightmap lightmap project list
```

## Connecting Claude Code

No credentials, no headers. Register the server once and every project on the machine
sees it:

```bash
claude mcp add --scope user --transport http lightmap http://localhost:8080/mcp
```

Everything is attributed to the one `Guest` user, so a plan reads Guest as both its author
and its decider. What still tells the two apart is `agentSession`, recorded on the plan.

### MCP tools

| Tool | What it is for |
|---|---|
| `resolve_project` | Work out which project the repository is; never creates, and says so when it cannot tell |
| `create_project` | Create one, after the human has said which it should be |
| `list_projects` | List the projects plans are filed under |
| `create_plan` | Create the plan as one ordered document of typed blocks; optionally publish it |
| `publish_plan` | Send a draft for review |
| `get_plan` | Read the plan back, every block with the id that addresses it |
| `get_plan_status` | Poll while waiting for a decision |
| `get_plan_feedback` | Unresolved comments, anchored to the block they are about |
| `update_plan_blocks` | Revise the document: edit, add, move or remove blocks by id |
| `resolve_comment` | Close a comment with the reply describing the fix |
| `list_plans` | Find plans by project, status or title (archived ones are left out) |
| `create_flow` | Record one traced path as nodes and edges, every node citing file and line |
| `update_flow` | Re-record a flow in place, keeping its id and its links; the server diffs it |
| `list_flows` | The flows traced for a project |
| `create_process` | Record a lifecycle: the states and what moves between them |
| `update_process` | Re-record a lifecycle in place, same rule as a flow |
| `list_processes` | The lifecycles recorded for a project |

Tool output is compact text sized for an LLM context window, not JSON to re-parse.

A trace is re-recorded, never deleted and re-created: a lifecycle transition names its flow, the
sidebar links to it and somebody has the URL open. The whole recording is sent rather than a
patch, and the server reports the drift against what it replaced.

### The agent-side skills

The tools alone do not teach an agent *when* to plan, what a reviewable plan looks like, or where
a flow's boundaries are. Two skills do — copy them into the project the agent works in, or into
`~/.claude/skills/` for all of them. See [skills/README.md](skills/README.md) for the install and
the `.mcp.json` snippet.

| Skill | For |
|---|---|
| [lightmap-plan](skills/lightmap-plan/SKILL.md) | Writing a plan and getting it reviewed before any code is written |
| [lightmap-flow](skills/lightmap-flow/SKILL.md) | Tracing a process end to end and recording it as a flow |

There is deliberately **no tool that archives, restores or deletes a plan**. Those are the
reviewer's controls: an agent that could delete the plan you rejected would have no review loop
left. `get_plan` on an archived plan still works, and says out loud that it is archived.

## Architecture

Onion, with dependencies pointing inward only:

```
cmd/lightmap          composition root: flags, wiring, serve/project/seed commands
internal/domain      plan, comment, project, user — pure, no SQL and no HTTP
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

## Not implemented yet

See [TODO.md](TODO.md) for the full list with context. The headlines:

- **Any authentication at all.** There is none, by design for a single-user local tool: every
  action belongs to one `Guest`. Keep the port on loopback. Sharing it would need an identity
  per person, which is the deferred design in idea.md §11.
- **The code map**: indexer, call graph, dead code, `trace_flow`/`impact_of` and the rest of the
  graph tool family.
- **The enforcement hook** that blocks edits without an approved plan.
- A project stores the repository that names it, but nothing is cloned, indexed or watched yet.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) first — the short version is that `CLAUDE.md` records
decisions that are closed and why, and a change that reopens one needs to answer the reason
rather than restate the preference.

## Security

There is no authentication and that is deliberate; see [SECURITY.md](SECURITY.md) for what that
does and does not mean, and how to report something.

## License

MIT — see [LICENSE](LICENSE).
