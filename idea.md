# LightMap — Code map and reviewable plans for AI agents

Design document · v0.2 · August 2026

---

## 1. Summary and motivation

Internal, fully self-hosted tool that solves two related but distinct problems:

1. **AI-generated plans are unreadable and have no feedback loop.** Plans today are walls of text nobody reads; developers end up iterating on produced code without context, the AI over-writes code and ignores project conventions.
2. **Nobody can follow the flows of the codebase.** At the current volume of services and features there is no way to know — without relying on memory — what is implemented, which functions are dead or redundant, and how everything connects.

**Core thesis: one graph, two consumers.** A deterministic index of the code feeds, at the same time, a visual UI for humans and a set of MCP tools for agents. The human sees the map; the agent queries it instead of grepping; plans are anchored to nodes of that same map.

Acknowledged inspiration: Builder.io's `visual-plan` skill (typed blocks, first-class open questions, plan as approval gate) and open-source code-graph MCP servers (persistent graph queryable by the agent). No existing tool combines both halves in self-hosted mode, and none uses precise analysis for Go — hence this project.

## 2. Goals and non-goals

**Goals (v1)**
- Precise call graph for Go (interfaces resolved) over the code of one or more projects.
- Structured, commentable, approvable plans, created and revised by the agent via MCP.
- Real enforcement: the agent cannot write code without an approved plan (Claude Code hook).
- Dead-code report and impact analysis.
- Deployment with a single `docker run` on internal infrastructure. Zero code egress.

**Non-goals (v1)**
- Not multi-language (Go only; the design does not preclude it — see the SCIP note in §6).
- Not diff code review (that remains the PR's job).
- Does not execute code or run tests.
- No SaaS and no cloud component of any kind.
- The "long unreadable explanations" problem is addressed only indirectly (the flow view helps explain code), not a v1 focus.

## 3. Architecture overview

A single Go binary, `lightmap`, with two modes:

- **`lightmap serve`** — the server: embedded web UI (`embed.FS`), MCP API over Streamable HTTP, internal REST API for the UI, webhook receiver, and the indexer for remote code. Runs in Docker.
- **`lightmap index` / `lightmap watch`** — CLI mode: indexes a local folder on the developer's machine and pushes the resulting graph to the server over authenticated HTTP.

```
   You (browser) ─────────────┐
   Claude Code (MCP HTTP) ────┤──▶  [ Docker container: lightmap serve ]
   Your PC (lightmap watch) ──┘        Web UI · MCP API · Indexer · SQLite (/data)

   No auth on any of those arrows: it binds to 127.0.0.1 (§11).
```

Storage: SQLite on the `/data` volume (WAL mode, foreign keys on). Backups = copy the volume.

## 4. Technology stack

Guiding criteria: boring, proven technology (this is an internal tool, not a playground), and a stack that coding agents write *well* — much of the implementation will be agent-written, so choosing what the agent masters is an architecture decision, not a taste one.

| Component | Choice | Rationale |
|---|---|---|
| Server language | Go 1.24+ | Single binary, team's language, `embed.FS` for the UI |
| Code analysis | `golang.org/x/tools/go/packages` + SSA + `callgraph/vta` | Interface-resolution precision tree-sitter cannot provide |
| Database | SQLite via `modernc.org/sqlite` | Pure-Go driver, no CGO → trivial cross-compile and Docker |
| MCP | Official `modelcontextprotocol/go-sdk` (fallback: `mark3labs/mcp-go`) | Streamable HTTP supported out of the box |
| HTTP router | `go-chi/chi` | stdlib-compatible, mature middleware, zero magic |
| GitHub | `google/go-github` + `golang-jwt`, *deferred with §11* | The standard for GitHub Apps in Go, for the day one is needed |
| Local watch | `fsnotify` with debounce | The standard, full stop |
| Frontend | React + Vite + Tailwind, built and embedded in the binary | The stack agents write with the fewest mistakes; pragmatism over purity |
| Graph layout | `dagre` for the plan DAG; ELK (`elkjs`) for the hierarchical package map | Deterministic layouts; pure force-directed looks pretty and reads terribly |

## 5. Projects

Plans are filed under a **project**. A project carries a name, an optional description and the
**repository** that identifies it — a clone URL or the absolute path of a checkout. That is all it
carries: no kind, no branch, no index status.

The repository is stored for one reason. `project.Identity()` collapses every spelling of it —
`git@github.com:acme/payments.git`, `https://github.com/ACME/Payments/`, a Windows path — to a
single key, so an agent standing in a checkout recognises the project without asking. When it
cannot, it asks the human rather than inventing one (§8).

A monorepo is one project. Deleting a project that still holds plans is refused, not cascaded.

### 5.1 Connecting code to a project — P1 and P4, not built

Indexing is a separate concern, and it will **hang off** a project rather than replace it. The
three mechanisms, for when that lands:

| Type | Mechanism | Refresh |
|---|---|---|
| `github` | GitHub App clones with an installation token | Push webhook (fallback: configurable polling) |
| `local_mount` | Folder bind-mounted into the container (`-v ~/code/x:/sources/x:ro`) | fsnotify watcher with debounce |
| `local_push` | `lightmap watch <dir> --server URL` on the dev machine | Incremental on save/commit |

**Distinct roles, both needed:**
- `github` is the **team's shared truth**: it reflects main, feeds the map, dead-code reports and weekly drift.
- `local_*` is **your live session**: it reflects the dirty working tree, which is what the agent needs while planning and implementing. The plan loop operates against this one.

A project may end up with both attached. They are two views of the same code, not two projects.

**`local_push` privacy:** by default it uploads structure only — symbols, edges, signatures and positions — not code bodies. Optional `--include-source` flag if code browsing in the UI is wanted.

## 6. Indexer

- **Loading and types:** `golang.org/x/tools/go/packages` with `LoadAllSyntax` (full type-checking, not just parsing).
- **Call graph:** SSA construction + **VTA** analysis (`go/callgraph/vta`), which resolves calls through interfaces — critical in idiomatic Go. This is the decisive advantage over generic tree-sitter-based indexers.
- **Entry points:** detection of `main`, HTTP handlers (net/http, chi, gin, echo), gRPC services and Kafka consumers, via configurable patterns in `lightmap.yaml` per project. Flows are defined as paths from entry points.
- **Dead code:** reachability from entry points (same approach as `x/tools/cmd/deadcode`), nearly free from the same pipeline.
- **Incremental:** per-package hash; on change, only affected packages and their reverse dependents are re-indexed.
- **Conventions:** each project may have a `CONVENTIONS.md`; the `get_conventions` tool serves it verbatim to the agent.
- **Future languages:** the extension path is consuming **SCIP** indexes (Sourcegraph's format, with existing indexers for TypeScript, Python, Java) behind an indexer interface — not writing one analyzer per language. The Go/SSA indexer is simply the first plugin.

## 7. Data model (SQLite)

> **Superseded in part by §16.** `plan_steps` and `step_refs` do not exist: a plan is one ordered list of blocks, `plan_blocks` has no `step_id`, and refs are derived from block payloads rather than authored. The rest of this section stands.

```sql
projects(id, name, description, repo, created_at, updated_at)

-- P1, not built. The indexer hangs off a project; it does not replace it.
code_sources(id, project_id, kind, location, default_branch, last_indexed_at, index_status)
files(id, code_source_id, path, hash)
symbols(id, code_source_id, file_id, kind, name, package, signature,
        pos_start, pos_end, exported)          -- kind: func | method | type | iface | var
edges(id, code_source_id, from_symbol, to_symbol, kind)  -- kind: call | implements | references
entry_points(symbol_id, kind, route)           -- kind: main | http | grpc | kafka

plans(id, project_id, title, status, created_by, agent_session, created_at, updated_at)
  -- status: draft | in_review | changes_requested | approved | done | rejected
plan_blocks(id, plan_id, type, payload, position)   -- payload: schema-validated JSON
block_refs(block_id, symbol_id, file_id)            -- P4: derived from payloads, never authored

comments(id, plan_id, block_id, author_id, body, resolved, created_at)
users(id, name)                                -- one row: the Guest (§11)
```

`block_refs` is the table that joins both worlds: it lets the UI render the plan *on top of* the map (which areas the change touches) and lets the agent reason about real impact. It is P4 work and nothing is built yet — what has to hold today is that a block never carries a hand-authored refs field, so the derivation stays possible (§16.2).

## 8. MCP API

> **Superseded in part by §16.** `update_plan_step` is deleted; `update_plan_blocks` owns every block and takes `edit` / `add` / `move` / `remove`, where `add` and `move` carry an `after` anchor. Nothing takes a `step_id`.
>
> **Superseded by the owner's decision on authentication:** there is none, anywhere. The server binds to `127.0.0.1` and `/mcp` takes no token.
>
> **Superseded by the move to projects:** `ensure_source` is deleted. It created a project silently whenever a name looked close enough, which files plans under duplicates nobody meant to make. `resolve_project` never creates; `create_project` does, and only once the human has said so.

Transport: **Streamable HTTP** at `/mcp`. Living in a container rules out stdio.

**Graph family** (context for the agent):

| Tool | Input | Output |
|---|---|---|
| `trace_flow` | `entry` (symbol or http/grpc/kafka route), `depth` | Summarized call tree from the entry point |
| `get_callers` / `get_callees` | `symbol`, `depth=1` | Symbols with signature and position |
| `impact_of` | `symbol` | Transitive callers + affected entry points |
| `find_dead_code` | `project`, `package?` | Symbols unreachable from any entry point |
| `search_symbols` | `query`, `kind?` | Matches with signature and location |
| `get_conventions` | `project` | The project's CONVENTIONS.md |

**Plan family** (feedback loop):

| Tool | Input | Output |
|---|---|---|
| `resolve_project` | `repo`, `name?` | *certain* when the repository matched; *uncertain* on a name-only match; *no match* otherwise. The last two return the candidates and say to ask the human |
| `create_project` | `name`, `repo?`, `description?` | `project_id`. Only after the human has answered |
| `list_projects` | — | Every project with its repository |
| `create_plan` | `project_id`, `title`, `summary`, `blocks[]` | `plan_id` + URL for the human |
| `get_plan_status` | `plan_id` | Current status |
| `get_plan_feedback` | `plan_id`, `since?` | Unresolved comments, anchored to a block or the plan |
| `update_plan_blocks` | `plan_id`, `edit[]`, `add[]`, `move[]`, `remove[]` | The revised plan |
| `resolve_comment` | `comment_id`, `reply` | Comment marked resolved with a reply |

Tool design rules:
- `create_plan` validates against JSON Schema; a malformed plan is rejected at the edge and never reaches the UI.
- All outputs are compact text designed for LLM context, with per-response token limits and pagination (`depth`, `limit`). The graph exists precisely to spend *less* context, not more.
- Every response includes index freshness ("indexed 4 min ago") so the agent knows whether it is reasoning over stale data.

## 9. Plan schema

> **Superseded by §16.** A plan is **one ordered list of typed blocks**, and document order is its only structure. Steps, `parents`, per-step risk and per-step refs are gone; `heading` blocks name the document's parts and the outline derives from them.

A plan is **typed blocks in order**. No MDX and no executable content: the agent produces validated JSON, and the UI renders it with its own components. Same visual benefit as visual-plan, zero execution of generated content.

Block types (v1):

- `heading` — names a part of the document: level 2 a section, level 3 a subsection. The outline derives from these and nothing else.
- `open_question` — a decision the plan needs from the human. First-class, not a lost paragraph.
- `api_contract` — affected endpoint/message: method, route, request/response.
- `file_tree` — where the change lands: one entry per file with an add/modify/delete marker and a note, folders derived from the paths.
- `data_model` — a schema: fields, keys, relations.
- `diagram` / `code` / `diff` — Mermaid, an annotated snippet, a unified patch.
- `list_item` — one item, never a whole list: the list is drawn from the run of consecutive items, so a reviewer can comment on a single bullet. `marker` is `bullet`, `ordered` or `todo`; `indent` nests.
- `quote` / `divider` — words that are not the plan's own, and a rule between two parts of it.
- `callout` — one line the reader must not miss, toned info / decision / warning / danger / success. A risk is a `danger` or `warning` callout; the plan's loudest one reaches the review queue.
- `note` — everything that fits none of the above.

Minimal example:

```json
{
  "title": "Add idempotency to POST /payments",
  "summary": "A retried charge bills twice. A key on the request makes the second one a no-op.",
  "blocks": [
    {"type": "heading", "payload": {"level": 2, "text": "The change"}},
    {"type": "file_tree",
     "payload": {"entries": [{"path": "internal/storage/idempotency.go", "change": "add"},
                             {"path": "internal/http/middleware.go", "change": "modify"}]}},
    {"type": "heading", "payload": {"level": 2, "text": "Open questions"}},
    {"type": "open_question",
     "payload": {"q": "Key TTL: 24h or configurable per client?"}}
  ]
}
```

Status lifecycle: the agent creates in `draft` and publishes to `in_review`; the human comments (→ `changes_requested`) or approves (→ `approved`); the hook only allows writing code with `approved`; on merge, `done`.

## 10. Web UI

> **Superseded in part by §16 and by the editor rebuild.** There is no step DAG view; the plan is a document and its outline comes from `heading` blocks. The plan view described here was deleted and is being rewritten from zero, one block type at a time — see §10.1.

Three views, in build order:

1. **Plans** — list and detail: the document with its derived outline, rendered blocks, comments anchored per block, approve / request-changes button. The view that replaces the wall of text.
2. **Map** — packages → flows from entry points → functions. Symbol search, impact view ("if I touch this, what is affected?"). Active plans overlay as layers.
3. **Reports** — dead code per project, and weekly drift (diff between index snapshots: what appeared, what died, what became orphaned).

Stack: light SPA embedded in the binary. DAG rendering with dagre; the map with hierarchical per-package layout via ELK (avoid pure force-directed: pretty, unreadable).

### 10.1 The plan editor: three references to study before choosing

The plan detail view is a block editor, and the first attempt at building one failed by stacking
three incompatible editing mechanisms on top of each other. Before the rebuild, these three
open-source products get read properly — **which library each is built on, what it buys them, and
what it costs** — and only then is one chosen and its best parts copied.

- **AppFlowy** — <https://appflowy.com>, <https://github.com/AppFlowy-IO/AppFlowy>
- **AFFiNE** — <https://affine.pro>, <https://github.com/toeverything/AFFiNE>
- **Docmost** — <https://github.com/docmost/docmost>

What the comparison has to answer, per project:

1. **The editor library** and whether it is React-native or needs a bridge.
2. **How a custom typed block is declared**, since LightMap's blocks are a validated schema owned
   by Go, not free-form rich text.
3. **How the document is persisted** — and specifically whether it forces a CRDT, which would
   break `saveWithChanges`: a CRDT has no "state it was loaded in" to diff against.
4. **The licence**, and what copying code from it would impose on this repository.
5. **How it styles**, because the OKLCH tokens must stay the only colour system.

Two of these are already partly surveyed, and the findings stand until contradicted: AFFiNE's
BlockSuite is Lit web components rather than React and mandates Yjs, and Docmost is AGPL-3.0 with
a proprietary `ee/` carve-out but is built on plain Tiptap. AppFlowy is the unstudied one.

The rule for what gets taken is the same as everywhere else here: **take the dependency list and
the patterns, and copy code only where the licence plainly allows it.**

## 11. Authentication and identity

**There is no authentication, and there is one user.** Every action — a plan written over MCP, a
comment, an approval — belongs to a single `Guest` with a fixed id, created on first request. No
sign-in, no session, no token, no avatar. The server binds to `127.0.0.1` on the owner's own
machine, which is the whole reason it can be this way.

The agent and the reviewer are the same row, so a plan reads Guest as both author and decider.
What still tells them apart is `plans.agent_session`, which records the run that wrote it.

Do not add a login, a token or a second user to any surface unless asked.

> **The design for the day this is shared with a team**, kept as the sketch to start from and not
> because any of it is pending. A **GitHub App** (not a plain OAuth App) with `contents:read` +
> `metadata:read` and a `push` webhook, short-lived installation tokens for cloning, and a
> configurable base URL so GitHub Enterprise Server works with the same code; user login through
> the same App's user-to-server flow, so an approval is tied to a real identity; and server-issued
> tokens, hashed and expirable, scoped `mcp` / `cli` / `ui`. Implementing any of it unasked is
> the mistake.

## 12. Claude Code integration

Project `.mcp.json`:

```json
{
  "mcpServers": {
    "lightmap": {
      "type": "http",
      "url": "http://localhost:8080/mcp"
    }
  }
}
```

`CLAUDE.md` (rules for the agent): query `trace_flow`/`impact_of` before touching code; read `get_conventions`; for non-trivial changes, `create_plan` and wait for approval; on `changes_requested`, read `get_plan_feedback`, fix, and `resolve_comment`.

**Enforcement hook** — the piece that turns convention into guarantee. `PreToolUse` on `Edit|Write|MultiEdit`: a script asks the server whether the session has an `approved` plan; if not, it blocks with a message explaining how to create one. **Configurable threshold**: small changes (≤ N lines, or whitelisted paths such as docs/tests) pass without a plan — without this, process fatigue kills the tool in two weeks.

## 13. Deployment

- **Multi-stage Dockerfile**: build stage compiles `lightmap`; the final image is based on `golang:1.x-alpine` because the indexer needs the toolchain (`go/packages` type-checks, it does not just parse) — it cannot be `FROM scratch`.
- **`/data` volume**: SQLite, clones once there is an indexer, `GOMODCACHE`.
- **Env vars**: `LIGHTMAP_BASE_URL`, `LIGHTMAP_PORT`, `GOPRIVATE`. The `GITHUB_*` ones belong to the deferred design in §11.
- Single-service `docker compose` with a healthcheck. Nothing multi-platform to maintain: the platform is Docker.

## 14. Roadmap

Each phase delivers standalone value:

- **P0 (1 day)** — Run `deadcode` and `go-callvis` by hand on the monorepo. Dead-code baseline and team-appetite validation. Zero code written.
- **P1 (1–2 weeks)** — Indexer + graph tool family over MCP + Docker. No UI. Immediate value: Claude Code queries structure instead of grepping, over-writes less code.
- **P2 (2–3 weeks)** — Plans: block schema, tool family, projects, and the plan UI with comments and the review loop.
- **P3 (1 week)** — Enforcement hook with thresholds. Only here does the gate become mandatory.
- **P4** — Navigable map, drift reports, `local_mount`/`local_push` code attached to a project, with watch.

## 15. Risks and mitigations

| Risk | Mitigation |
|---|---|
| Stale index (the historical killer of these tools) | Per-package incremental + watch + freshness visible in the UI and in every MCP response |
| Process fatigue: every change requires a plan | Hook threshold, path whitelist, a plan may be two blocks long |
| VTA slow on a large monorepo | Per-module/service indexing, SSA cache, measure in P1 before committing |
| Team adoption | Start read-only (map + dead code deliver value asking nothing); the gate arrives in P3, not day one |
| Webhooks cannot reach the internal network (github.com) | Configurable polling per project |

---

## 16. Decision: steps are removed — a plan is a flat document of typed blocks

**Decided 2026-08-04, before any code.** A plan no longer has steps. It has one ordered list of typed blocks, and the agent organises that list itself. Where this section conflicts with §7 (`plan_steps`, `step_refs`), §8 (`create_plan`, `update_plan_step`), §9 (*"a plan is a DAG of steps + typed blocks"*) or §10 view 1 (*"step DAG"*), this section wins.

Two alternatives were considered and rejected. **Steps as headings-with-metadata** keeps two grouping mechanisms in the same document — a step run and a heading run — which is the exact failure mode TODO item 1 diagnoses: a slice that adds a mechanism without deleting the one it invalidates. **Leaving steps alone** means the editor schema carries a node type that is neither prose nor block, which is what `StepMarkerView` was, and it is why the editor grew a second schema in edit mode.

---

### 16.1 The model

A plan is a title, a summary, a language, and an ordered list of typed blocks. Order is `Block.Position` — one plan-wide sequence, already authoritative today, persisted as `plan_blocks.position` and read back with `ORDER BY position, id` — and it is the only structure the server stores. Structure *inside* the document is expressed by `heading` blocks that the agent places itself (§16.3).

Nothing is added to `Block`. It keeps `ID`, `Type`, `Payload`, `Position` and loses `StepID`. Blocks do not get `parents`: a dependency between a diagram and a code snippet is meaningless, so the DAG does not move — it dies (§16.8).

**The validity rule.** `a plan needs at least one step` becomes `a plan needs at least one block`, in the same switch in `Draft.Validate`, with `MaxBlocks = 500` as the ceiling that was already there. The intent is unchanged: an empty document is not reviewable.

One gap gets closed in the same place, because the flat model makes it load-bearing: **duplicate non-empty block ids are now a field error.** Today only step ids are checked for duplicates (`Draft.validateStep`, `Document.Flatten`); blocks are never checked, and the differ matches blocks by id with no positional fallback. A document that repeats an id would silently corrupt the change list, which is the one thing the change list must not do.

| | Before | After |
|---|---|---|
| Children of a plan | `Steps []Step` + `Blocks []Block` | `Blocks []Block` |
| Order | two parallel sequences | one, `Block.Position` |
| Ownership of a block | `Block.StepID`, derived from position by `Flatten` | none |
| Grouping | step runs | `heading` block runs, derived |
| Dependencies | `Step.ParentIDs`, linear-extension rule | none |
| Minimum content | ≥ 1 step | ≥ 1 block |

---

### 16.2 Where refs live now, and whether the thesis survives

§7's `step_refs(step_id, symbol_id, file_id)` becomes:

```sql
block_refs(block_id, symbol_id, file_id)       -- anchors blocks to graph nodes
```

`block_refs` is now the table that joins both worlds. Two consequences, both in its favour:

- **It is the shape §7 actually wrote.** Step ids are author-given `s1`/`s2` and unique only inside a plan (`plan_steps PRIMARY KEY (plan_id, id)`), so §7's three-column table was underspecified — it would have had to be `step_refs(plan_id, step_id, …)`. Block ids are `id TEXT PRIMARY KEY`, globally unique. The three-column join only ever worked on blocks.
- **It is derived from payloads, never authored.** No `refs` field is added to `Block`, and `MaxRefs` goes away with `Step.Refs`. The payloads already carry better anchors than `plan_steps.refs` ever did, with the verb attached: `file_tree.entries[].{path,change}`, `diff.filename`, `code.filename`, `api_contract.{method,route}` (an entry point in §6's sense). Against the richest seed plan, 5 of the 6 strings in `plan_steps.refs` are already recoverable from block payloads on the same step. Deriving keeps the rule already applied to `plan_changes` and the ReviewBrief — derived from structure, so no amount of prose can inflate it — and removes the failure where an agent rewrites a unit of work and forgets its `refs` list.

**Does the one-graph-two-consumers thesis survive? Yes, and the join gets more precise, not less.** §1's invariant is *plan → graph node*; the step was the carrier of the anchor, never the thing anchored to. Of the four downstream consumers, exactly one ever read the anchor: the map overlay (§10 view 2). `impact_of` takes a symbol and returns symbols — it never read a ref. Drift reports are snapshot-to-snapshot and never involve a plan. The enforcement hook (§12) asks whether a session has an approved plan, via `plans.agent_session`, and nothing else.

**What is genuinely lost is the unit, not the join, and it is a real loss.** `step_refs` justified itself with "which areas each step touches". A step was one reviewable decision, with a risk and a position in a dependency graph; the overlay could have used that as a legend. Blocks are finer-grained and less meaningful per mark: the reviewer loses the ability to see *these six symbols are all step 3, the high-risk one*. If the motivation for deleting steps were "graph anchoring gets worse", that motivation would be wrong — it gets better. The motivation is that steps fight the document, and the price is paid on the review side (§16.8).

`block_refs` is P4 work and nothing is built now. What must be true today is only this: no hand-authored refs field on a block, so the derivation stays possible.

---

### 16.3 What a heading does

**Headings are load-bearing, and every derivation from them is computed, never stored.** A `heading` block opens a section that runs until the next heading of the same or shallower level; blocks before the first heading are the preamble. That is a pure function of the block list, in the domain, and it replaces `Document.Flatten`'s step cursor as the only grouping the server knows.

Four things derive from it:

1. **The outline** in the plan view and in `renderPlan`'s output — the reviewer's "overview first".
2. **Section grouping in the UI.** `web/src/lib/planSections.ts` groups plan-level blocks by *type* into fixed named sections today; it inverts to grouping by *position under a heading*, with the fixed sections dropped. The agent names its own sections, which is the whole point of the change.
3. **Section-level comment anchoring.** A comment on a heading block covers the section that heading opens. No new anchor kind (§16.6).
4. **The ReviewBrief's blast radius**, which needs some unit larger than a block to attribute anything to.

Headings stay optional — a short plan is one `callout` and one `file_tree`, and it derives as a single unnamed section. Levels stay 2 and 3, level 1 remains the plan title.

**One budget moves rather than disappearing.** `heading.text` is validated against `MaxTitleLen = 200` today, while a step title was 80. Rename `MaxStepTitleLen` to `MaxHeadingLen` and apply it in the heading validator, keeping the message *a heading is a label, not a sentence*. Per the standing rule, a budget is tightened by moving the constant, not by acquiring a second one next to it; without this, the tightest prose budget in the product is silently loosened 2.5x by a refactor.

---

### 16.4 The domain changes, layer by layer

**Domain — `internal/domain/plan`.**

*Deleted:* `Step`, `StepDraft`, `StepPatch`, `Plan.UpdateStep`, `Plan.Step`, `Plan.BlocksForStep`, `spliceStepBlocks`, `stepFollows`, `stepIndex`, `toDraft`'s step loop, `Draft.Steps`, `validateStep`, the parent-existence loop, `dedupe` (its only caller was parent handling), `assertLinearExtension`, `label`, `ErrCycle`, `assertPlanLevel`, `ownerNames`, `ownersInOrder`, `blocksByOwner`, `stepIDs`, the `planBody` constant, `MaxSteps`, `MaxRationaleLen`, `MaxRefs`, `markdown.go`'s step loop and `stepMeta`, `markdown_parse.go`'s `readStep`, `parseStepMeta`, `stripOrdinal`, `stepID`/`stepSeen` (the latter is already dead — assigned, never read).

*Kept, and this is the trap:* `order.go` also holds `movedIDs`, `commonPrefixFilter` and `longestCommonSubsequence`, which reorder detection depends on. Delete `assertLinearExtension` and `label` out of the file; do not delete the file.

*Rewritten:*
- `Block` loses `StepID`; `BlockDraft` loses `StepID`, keeps its private `id`.
- `Document` becomes `{PlanID, Title, Summary, Language, Blocks []BlockDraft}`. `DocumentNode`, `StepNode`, `BlockNode` and `Flatten` are deleted — `Flatten` existed to derive ownership, and there is no ownership. Its surviving checks (non-empty node, duplicate id) move into `Draft.Validate` as the block-id uniqueness rule.
- `ApplyDocument` keeps its shape: validate, rebuild `p.Blocks` with fresh positions, mint ids only for blocks that arrived without one, bump `Revision`. The 409 path is untouched.
- `UpdateBlocks` loses `assertPlanLevel` and its `insertAt` bookkeeping; additions append.
- `Plan.Clone` deep-copies blocks only.
- The summary budget message loses *"the steps carry the rest"*.

**The differ. Eleven change kinds become six.**

| Kind | Fate |
|---|---|
| `plan_edited` | unchanged |
| `block_added`, `block_edited`, `block_removed`, `block_retyped` | unchanged; identity is the block id and only the block id |
| `block_reordered` | one `movedIDs` over the whole block list instead of one per owner |
| `step_added`, `step_edited`, `step_removed`, `step_reordered` | deleted with `differ.steps` |
| `block_moved` | deleted — it fired only when `was.StepID != block.StepID` |

`Change.StepID` and `Change.StepTitle` go, along with `differ.blockChange`'s `p.Step()` lookup and two of `differ.field`'s six parameters. `blockId`/`blockType` are the only per-node marker left. Observable behaviour change to state in the UI copy: dragging a block from under one heading to under another was one `block_moved` row and becomes one `block_reordered` row. No information lost; the before/after owner names are.

Note while you are in this file: the comment stating *identity is the block id, there is no positional fallback* contradicts the closed decision in CLAUDE.md, which still describes an id-then-position fallback. The code is right and the doc is stale; fix the doc in slice 5.

**Application — `internal/app`.** `CreatePlanInput.Steps` and `PlanService.UpdateStep` are deleted. `AddCommentInput.StepID` and the step half of `assertAnchorExists` — including its cross-check that a block and a step given together must agree — are deleted. `saveWithChanges` is untouched and keeps its four remaining callers; `AnswerQuestion` still bypasses it, which is a pre-existing hole unrelated to this change.

`PlanSummary.StepCount` becomes `BlockCount`. `PlanSummary.HighestRisk` loses its source (`plan_steps.risk`) and is re-derived from `risk` blocks — **and becomes nullable.** Today an absent risk is laundered into `low` by a `COALESCE`; with risk no longer mandatory per unit, a plan that writes no `risk` block must render as `—`, not as `low`. Shipping a signal the author controls and presenting it as derived is exactly the inflation the ReviewBrief exists to prevent.

**Delivery.** HTTP: `PATCH /api/plans/{planID}/steps/{stepID}` and `updateStepRequest` deleted; `stepResponse`, `planResponse.steps`, `blockResponse.stepId`, `commentResponse.stepId`, `changeResponse.stepId`/`stepTitle`, `createPlanRequest.Steps`, `stepDraftRequest`, `blockDraftRequest.Step`, `toStepDrafts` deleted; `documentNode` collapses to `{id, type, payload}` with no `kind`; the `plan.ErrCycle → 422` mapping deleted. `decodeBody` uses `DisallowUnknownFields`, so a stale client posting `steps` gets a 400 rather than being quietly ignored — good failure mode, and it means the web build must land in the same slice as the API. MCP is §16.5.

**Frontend.** The plan view is already deleted (commit `9b2116d`), so the surface is small: `web/src/api/types.ts` (`PlanStep`, `Plan.steps`, `stepId` on block/comment/change, the change-kind union), `client.ts`/`queries.ts` (`updateStep`), `PlanRow.tsx` (`stepCount`, `highestRisk`), and in the WIP editor `nodeviews/StepMarkerView.tsx`, the step node in `schema.ts`, and the step branch in `document.ts`.

---

### 16.5 The agent contract

**`create_plan`.** `steps[]` is gone, `stepInput` and `toStepDrafts` are gone, `blockInput.Step` is gone, and `blocks` loses `omitempty` and inherits the *at least one is required* jsonschema tag. The envelope is otherwise byte-for-byte what it already is:

```json
{
  "project_id": "prj_4f2a91",
  "title": "Rate-limit the plan write routes per token",
  "summary": "One runaway agent loop filled the review queue with 300 drafts overnight...",
  "language": "en",
  "publish": true,
  "agent_session": "sess-2026-08-04-0912",
  "blocks": [
    { "type": "callout",  "payload": { "tone": "decision", "title": "In-process counters, not a table", "text": "..." } },
    { "type": "heading",  "payload": { "level": 2, "text": "Architecture" } },
    { "type": "diagram",  "payload": { "kind": "mermaid", "source": "flowchart LR\n  ...", "caption": "..." } },
    { "type": "heading",  "payload": { "level": 2, "text": "API" } },
    { "type": "api_contract", "payload": { "method": "POST", "route": "/api/plans", "status": "201", "auth": true, "responses": [ ... ] } },
    { "type": "heading",  "payload": { "level": 2, "text": "The work" } },
    { "type": "file_tree", "payload": { "entries": [{ "path": "internal/delivery/httpapi/ratelimit.go", "change": "add" }, { "path": "internal/delivery/httpapi/router.go", "change": "modify" }] } },
    { "type": "code",     "payload": { "language": "go", "filename": "internal/delivery/httpapi/ratelimit.go", "content": "..." } },
    { "type": "risk",     "payload": { "level": "med", "text": "A token shared by two agents halves each one's budget." } },
    { "type": "heading",  "payload": { "level": 2, "text": "Open questions" } },
    { "type": "open_question", "payload": { "q": "Does the limiter cover the read routes too?", "options": ["Writes only", "..."], "recommended": "Writes only" } }
  ]
}
```

Array order is document order — `NewPlan` already assigns `Position: i` over `d.Blocks`. Sectioning is carried by `heading`, the one block type whose job is structure rather than content.

**`update_plan_step` is deleted outright**, with `updateStepInput`. Its one capability without an obvious successor is `Blocks *[]blockInput`, the wholesale replacement of a run of blocks. That moves to `PUT /api/plans/{id}/document`, which already replaces the whole document under a revision check; `update_plan_blocks` keeps edit/add/remove by id. Two write shapes, one for surgical edits and one for a rewrite, and the reviewer sees the same derived change list either way.

The §8 plan-family table becomes:

| Tool | Input | Output |
|---|---|---|
| `create_plan` | `project_id`, `title`, `summary`, `blocks[]` | `plan_id` + URL for the human |
| `get_plan` / `get_plan_status` | `plan_id` | The document / current status |
| `get_plan_feedback` | `plan_id`, `since?` | Unresolved comments, anchored to block or plan |
| `update_plan_blocks` | `plan_id`, `edit[]`, `add[]`, `remove[]` | Updated plan |
| `resolve_comment` | `comment_id`, `reply` | Comment marked resolved with a reply |

Strings that must change with it, or they instruct the agent to call a tool that no longer exists: `render.go`'s *"fix the plan with update_plan_step"*, `nextStepHint`'s `changes_requested` line, and `update_plan_blocks`' own description, most of which exists to draw a boundary against the deleted tool. `renderPlan` collapses its `steps (N):` section and its separate `plan-level blocks:` section into one flat listing of `p.Blocks`, keeping the `[block-id]` prefix that `update_plan_blocks` and comment anchors address. `list_plans` prints blocks, not steps.

`skills/lightmap-plan/SKILL.md` ships in the same slice: the two step budget rows collapse to the heading budget, the step-id paragraph and the *two homes for blocks* section are deleted, *"Steps are the order of the work"* becomes *"document order is the order, and headings are how you name its parts"*, and the loop diagram names one revision tool.

---

### 16.6 Comments

`Comment.Anchor()` loses its middle case: `block:<id>` or `plan`, nothing else. `Comment.StepID`, `NewCommentParams.StepID`, `AddCommentInput.StepID`, `addCommentRequest.stepId` and the step branch of `assertAnchorExists` are deleted. `detachOrphanedComments` keeps only its block half. There is still no MCP tool that writes a comment — the reviewer's UI is the only writer.

**A step-anchored comment becomes a comment on the heading block that opens its section**, when one exists, and a plan-level comment otherwise. That is the honest mapping: *this whole unit is wrong* keeps its locality without inventing a third anchor kind, and it is why §16.3 makes headings derivable rather than decorative. In the seeded data both step comments sit under a section that will have a heading, so both survive with locality. `renderFeedback` is unaffected apart from never seeing a `step:` key again.

---

### 16.7 Storage and migration

The database holds seed data and nothing else: four plans, one source, two users, written by `cmd/lightmap/seed.go`. `/data/` and `*.db` are gitignored; the container keeps the file in the `lightmap-data` volume.

**`internal/infra/sqlite/schema.sql`:**

- `DROP` the `plan_steps` table definition entirely. One of the three `ON DELETE CASCADE` chains behind plan deletion goes with it; blocks and comments still cascade.
- Drop `plan_blocks.step_id`. Keep `idx_blocks_plan(plan_id, position)` — it is the flat document order and is what the new model runs on.
- Drop `comments.step_id`. It is in no index. The comment above the table explaining that `block_id` is deliberately not a foreign key stays true and stays useful.
- Drop `plan_changes.step_id` and `plan_changes.step_title`. The fold key in `ChangeRepo.Append` shortens from `(plan_id, kind, step_id, block_id, field)` to `(plan_id, kind, block_id, field)`, which is identical in effect because `block_id` already discriminates.

**Migration: none. Change the schema, delete the database, re-seed.** There is no migration-version table; `db.migrate` applies `schema.sql` as one `CREATE TABLE IF NOT EXISTS` blob plus a hardcoded `addColumn` list, and it already contains a bare `DROP TABLE IF EXISTS tokens` — this exact situation, solved destructively once before. The `addColumn` mechanism exists to preserve live data and there is none. Locally: remove `data/` including the `-wal` and `-shm` sidecars; for the container, `docker compose down -v`. Then `lightmap serve` recreates the schema and `lightmap seed` recreates the four plans.

Do not build a `dropColumn` helper or a table-rebuild path speculatively; SQLite needs a 12-step rebuild for the general case and nothing else in the product would ever call it. **Say all of this in the commit message**, so the next person does not go looking for the migration that is missing on purpose.

`plan_changes` is wiped with the rest, which is the right outcome anyway: rows carrying `step_added`/`step_edited`/`step_removed`/`step_reordered`/`block_moved` would be read back by `ChangeRepo.Since` without validation and land in a TypeScript discriminated union that no longer has those members. Changes are derived history, not source of truth, and the detail response only surfaces rows after `plans.decided_at`.

`cmd/lightmap/seed.go` is rewritten rather than trimmed: the four plans become flat documents with headings where their steps were, the two step-anchored comments re-anchor to those headings, and the fixture that proved plan-level blocks could be authored out of document order has nothing left to prove.

---

### 16.8 What this costs

- **Parallelism and dependencies, unrecoverably.** `parent_ids` was the only way a plan could say two pieces of work are independent — the seed says s1 → {s2, s4}. A flat list can only express sequence. `assertLinearExtension`, `ErrCycle` and the field error *"%q must come before %q in the document"* all go, and with them the only cycle detection in the codebase. Nothing replaces it.
- **Risk stops being mandatory.** Every step carried a risk whether the agent wanted one or not; now only an optional `risk` block does. Mitigated, not fixed, by making `highestRisk` nullable so an absent assessment shows as `—` (§16.4).
- **Scope collapses into document length.** "6 steps" said how much work; "31 blocks" says how long the page is. `stepCount`, `list_plans`' `%d steps` and the ReviewBrief's step count all degrade to that.
- **Per-step progress is foreclosed permanently.** §7 declared `plan_steps.status` and never implemented it; TODO left the question open. This answers it "no, forever" — no unit remains at which *this part is done* could be recorded, which also forecloses a P3 successor hook that checks how much of an approved plan has been executed.
- **The coarse-but-local comment anchor degrades.** Three anchor levels become two, and *this whole unit is wrong* now depends on the agent having written a heading.
- **The step DAG view in §10 dies**, and `dagre` loses its purpose — ELK becomes the only layout engine in the product. Costs no work; the code was already deleted.
- **The markdown projection loses the dependency graph.** `<!-- lightmap step=s1 after=s2 -->` and the `risk: high · after step 2 · touches a.go` meta line have no successor. Headings already round-trip, so the document survives; the DAG does not.
- **Four closed decisions in CLAUDE.md and five sections of SKILL.md are now wrong** — the `step_refs` paragraph, the prose-budget bullet, *"blocks belong to exactly one owner, and one tool each"*, *"plan-level blocks are the document's sections, step blocks are the work"*, and the ReviewBrief bullet citing collapsible steps. TODO's refusal of a `checklist` block loses its stated reason (*"LightMap's steps already are the ordered work"*); that refusal stands for now on different grounds — decide it after the editor lands, not here.

---

### 16.9 Build order

Five slices. Each ends with something to show, and each deletes the mechanism it replaces in the same slice.

**1. Domain.** Everything in `internal/domain/plan`: `Step` and its machinery gone, `Block.StepID` gone, `Document` reduced to a block list, `Draft.Validate` switched to *at least one block* plus block-id uniqueness, `MaxHeadingLen` applied, the differ down to six kinds, `order.go` keeping `movedIDs`, markdown serializer and parser losing their step halves. Rewrite `validate_test.go`, `changes_test.go`, `changes_reorder_test.go`, `markdown_test.go`, `markdown_parse_test.go`, `budget_test.go`, `blocks_update_test.go`, `archive_test.go`; delete `order_test.go`'s linear-extension cases. **Demo:** `go test ./internal/domain/...` green, including a markdown round trip of a document whose only structure is headings.

**2. Storage and seed.** `schema.sql` edits, `writeStepsAndBlocks` → `writeBlocks`, `loadSteps` deleted, `detachOrphanedComments` down to one statement, list-query subqueries switched to `BlockCount` and a nullable risk derived from `risk` blocks, `seed.go` rewritten flat. Delete the database. **Demo:** `lightmap serve` boots on an empty volume, `lightmap seed` writes four step-free plans, and `sqlite3 .schema` shows no `plan_steps` and no `step_id` anywhere.

**3. Application, HTTP and web types.** Use-case and DTO changes from §16.4, the `PATCH …/steps/{stepID}` route deleted, `types.ts`/`client.ts`/`queries.ts`/`PlanRow.tsx` updated, `StepMarkerView` and the editor's step node deleted. **Demo:** the plan list renders block counts and a `—` risk where none is stated; `GET /api/plans/{id}` returns a flat document; `PUT /api/plans/{id}/document` round-trips and a second write with a stale revision 409s.

**4. MCP and the skill.** `create_plan`'s new shape, `update_plan_step` deleted, `renderPlan` flattened, every string naming the deleted tool rewritten, `SKILL.md` rewritten. **Demo:** an agent following the skill creates a plan with headings, publishes it, reads it back with `get_plan`, receives feedback and revises it with `update_plan_blocks` — end to end over `/mcp`, with the change list showing the right rows.

**5. Derived structure and the documents.** The section derivation from headings in the domain, `planSections.ts` inverted to it, and the paste of this record into idea.md alongside the edits it forces on §7, §8, §9, §10 and §15, plus the four CLAUDE.md closed decisions and the stale block-identity comment. **Demo:** the plan view shows an agent-named outline, and no instruction anywhere in the repository still mentions a step.

**This is closed.** Re-open only if the owner asks.

---

*Decisions made and closed: single Go binary · SQLite (`modernc.org/sqlite`) · precision over breadth (SSA/VTA, Go-only v1, SCIP as the multi-language path) · typed JSON blocks, not MDX · GitHub App, not OAuth App · MCP over Streamable HTTP · chi for routing · React + Vite + Tailwind embedded UI · source model (github / local_mount / local_push) · hook-based enforcement with threshold · project name and codebase entirely in English.*