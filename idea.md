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
- Precise call graph for Go (interfaces resolved) over one or more code sources.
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

- **`lightmap serve`** — the server: embedded web UI (`embed.FS`), MCP API over Streamable HTTP, internal REST API for the UI, webhook receiver, and the indexer for remote sources. Runs in Docker.
- **`lightmap index` / `lightmap watch`** — CLI mode: indexes a local folder on the developer's machine and pushes the resulting graph to the server over authenticated HTTP.

```
   You (browser) ─────────────┐
   Claude Code (MCP HTTP) ────┤──▶  [ Docker container: lightmap serve ]
   GitHub (OAuth + webhooks) ─┘        Web UI · MCP API · Indexer · SQLite (/data)
   Your PC (lightmap watch) ── graph push ──▶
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
| GitHub | `google/go-github` + `golang-jwt` for App auth | The standard for GitHub Apps in Go |
| Local watch | `fsnotify` with debounce | The standard, full stop |
| Frontend | React + Vite + Tailwind, built and embedded in the binary | The stack agents write with the fewest mistakes; pragmatism over purity |
| Graph layout | `dagre` for the plan DAG; ELK (`elkjs`) for the hierarchical package map | Deterministic layouts; pure force-directed looks pretty and reads terribly |

## 5. Code sources

The system does not connect "repos": it connects **sources**. A source is any indexable origin of code.

| Type | Mechanism | Refresh |
|---|---|---|
| `github` | GitHub App clones with an installation token | Push webhook (fallback: configurable polling) |
| `local_mount` | Folder bind-mounted into the container (`-v ~/code/x:/sources/x:ro`) | fsnotify watcher with debounce |
| `local_push` | `lightmap watch <dir> --server URL --token T` on the dev machine | Incremental on save/commit |

**Distinct roles, both needed:**
- The `github` source is the **team's shared truth**: it reflects main, feeds the map, dead-code reports and weekly drift.
- The `local_*` source is **your live session**: it reflects the dirty working tree, which is what the agent needs while planning and implementing. The plan loop operates against this one.

**`local_push` privacy:** by default it uploads structure only — symbols, edges, signatures and positions — not code bodies. Optional `--include-source` flag if code browsing in the UI is wanted for that source.

## 6. Indexer

- **Loading and types:** `golang.org/x/tools/go/packages` with `LoadAllSyntax` (full type-checking, not just parsing).
- **Call graph:** SSA construction + **VTA** analysis (`go/callgraph/vta`), which resolves calls through interfaces — critical in idiomatic Go. This is the decisive advantage over generic tree-sitter-based indexers.
- **Entry points:** detection of `main`, HTTP handlers (net/http, chi, gin, echo), gRPC services and Kafka consumers, via configurable patterns in `lightmap.yaml` per source. Flows are defined as paths from entry points.
- **Dead code:** reachability from entry points (same approach as `x/tools/cmd/deadcode`), nearly free from the same pipeline.
- **Incremental:** per-package hash; on change, only affected packages and their reverse dependents are re-indexed.
- **Conventions:** each source may have a `CONVENTIONS.md`; the `get_conventions` tool serves it verbatim to the agent.
- **Future languages:** the extension path is consuming **SCIP** indexes (Sourcegraph's format, with existing indexers for TypeScript, Python, Java) behind an indexer interface — not writing one analyzer per language. The Go/SSA indexer is simply the first plugin.

## 7. Data model (SQLite)

```sql
sources(id, kind, name, location, default_branch, last_indexed_at, index_status)
files(id, source_id, path, hash)
symbols(id, source_id, file_id, kind, name, package, signature,
        pos_start, pos_end, exported)          -- kind: func | method | type | iface | var
edges(id, source_id, from_symbol, to_symbol, kind)   -- kind: call | implements | references
entry_points(symbol_id, kind, route)           -- kind: main | http | grpc | kafka

plans(id, source_id, title, status, created_by, agent_session, created_at, updated_at)
  -- status: draft | in_review | changes_requested | approved | done | rejected
plan_steps(id, plan_id, parent_ids, title, rationale, risk, status, position)
plan_blocks(id, plan_id, step_id, type, payload, position)  -- payload: schema-validated JSON
step_refs(step_id, symbol_id, file_id)         -- anchors steps to graph nodes

comments(id, plan_id, step_id, block_id, author_id, body, resolved, created_at)
users(id, github_login, name, avatar_url)
tokens(id, user_id, token_hash, scope, expires_at)   -- scope: mcp | cli | ui
```

`step_refs` is the table that joins both worlds: it lets the UI render the plan *on top of* the map (which areas each step touches) and lets the agent reason about real impact.

## 8. MCP API

Transport: **Streamable HTTP** at `/mcp`, with `Authorization: Bearer <token>` (per-developer token, issued after GitHub login). Living in a container rules out stdio.

**Graph family** (context for the agent):

| Tool | Input | Output |
|---|---|---|
| `trace_flow` | `entry` (symbol or http/grpc/kafka route), `depth` | Summarized call tree from the entry point |
| `get_callers` / `get_callees` | `symbol`, `depth=1` | Symbols with signature and position |
| `impact_of` | `symbol` | Transitive callers + affected entry points |
| `find_dead_code` | `source`, `package?` | Symbols unreachable from any entry point |
| `search_symbols` | `query`, `kind?` | Matches with signature and location |
| `get_conventions` | `source` | The source's CONVENTIONS.md |

**Plan family** (feedback loop):

| Tool | Input | Output |
|---|---|---|
| `create_plan` | `source_id`, `title`, `steps[]`, `blocks[]` | `plan_id` + URL for the human |
| `get_plan_status` | `plan_id` | Current status |
| `get_plan_feedback` | `plan_id`, `since?` | Unresolved comments, anchored to step/block |
| `update_plan_step` | `plan_id`, `step_id`, `patch` | Updated step |
| `resolve_comment` | `comment_id`, `reply` | Comment marked resolved with a reply |

Tool design rules:
- `create_plan` validates against JSON Schema; a malformed plan is rejected at the edge and never reaches the UI.
- All outputs are compact text designed for LLM context, with per-response token limits and pagination (`depth`, `limit`). The graph exists precisely to spend *less* context, not more.
- Every response includes index freshness ("indexed 4 min ago") so the agent knows whether it is reasoning over stale data.

## 9. Plan schema

A plan is a **DAG of steps** + **typed blocks**. No MDX and no executable content: the agent produces validated JSON, and the UI renders it with its own fixed components. Same visual benefit as visual-plan, zero execution of generated content.

Block types (v1):

- `step` — DAG node: title, one-line rationale, risk (low/med/high), refs to symbols/files.
- `open_question` — a decision the plan needs from the human. First-class, not a lost paragraph.
- `flow_ref` — reference to a graph trace ("this step modifies the flow POST /payments → ProcessPayment → Ledger.Commit"). The UI paints it on the map.
- `api_contract` — affected endpoint/message: method, route, request/response.
- `file_map` — files to create/modify/delete, grouped.
- `risk` / `note` — targeted callouts.

Minimal example:

```json
{
  "title": "Add idempotency to POST /payments",
  "steps": [
    {"id": "s1", "title": "idempotency_keys table", "risk": "low",
     "refs": ["internal/storage/schema.go"]},
    {"id": "s2", "parents": ["s1"], "title": "Idempotency middleware",
     "risk": "med", "refs": ["internal/http/middleware.go"]}
  ],
  "blocks": [
    {"type": "open_question", "step": "s2",
     "payload": {"q": "Key TTL: 24h or configurable per client?"}},
    {"type": "flow_ref", "step": "s2",
     "payload": {"entry": "POST /payments", "depth": 3}}
  ]
}
```

Status lifecycle: the agent creates in `draft` and publishes to `in_review`; the human comments (→ `changes_requested`) or approves (→ `approved`); the hook only allows writing code with `approved`; on merge, `done`.

## 10. Web UI

Three views, in build order:

1. **Plans** — list and detail: step DAG, rendered blocks, comments anchored per step/block, approve / request-changes button. The view that replaces the wall of text.
2. **Map** — packages → flows from entry points → functions. Symbol search, impact view ("if I touch this, what is affected?"). Active plans overlay as layers.
3. **Reports** — dead code per source, and weekly drift (diff between index snapshots: what appeared, what died, what became orphaned).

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

- **GitHub App** (not a plain OAuth App): `contents:read` + `metadata:read` permissions, `push` webhook. Short-lived installation tokens for cloning. Configurable base URL → supports GitHub Enterprise Server with the same code.
- **User login** via the same App's user-to-server flow. Every action (comment, approval) is tied to a real GitHub identity — traceability of who approved what.
- The server issues its **own tokens** (hashed in DB, expirable) with scopes: `mcp` (each dev's Claude Code), `cli` (`lightmap watch`), `ui` (web session).

## 12. Claude Code integration

Project `.mcp.json`:

```json
{
  "mcpServers": {
    "lightmap": {
      "type": "http",
      "url": "http://lightmap.internal:8080/mcp",
      "headers": {"Authorization": "Bearer ${LIGHTMAP_TOKEN}"}
    }
  }
}
```

`CLAUDE.md` (rules for the agent): query `trace_flow`/`impact_of` before touching code; read `get_conventions`; for non-trivial changes, `create_plan` and wait for approval; on `changes_requested`, read `get_plan_feedback`, fix, and `resolve_comment`.

**Enforcement hook** — the piece that turns convention into guarantee. `PreToolUse` on `Edit|Write|MultiEdit`: a script asks the server whether the session has an `approved` plan; if not, it blocks with a message explaining how to create one. **Configurable threshold**: small changes (≤ N lines, or whitelisted paths such as docs/tests) pass without a plan — without this, process fatigue kills the tool in two weeks.

## 13. Deployment

- **Multi-stage Dockerfile**: build stage compiles `lightmap`; the final image is based on `golang:1.x-alpine` because the indexer needs the toolchain (`go/packages` type-checks, it does not just parse) — it cannot be `FROM scratch`.
- **`/data` volume**: SQLite, clones of github sources, `GOMODCACHE`.
- **Env vars**: `GITHUB_APP_ID`, `GITHUB_APP_PRIVATE_KEY`, `GITHUB_WEBHOOK_SECRET`, `GITHUB_BASE_URL` (GHES), `GOPRIVATE`, `LIGHTMAP_BASE_URL`, `LIGHTMAP_PORT`.
- Single-service `docker compose` with a healthcheck. Nothing multi-platform to maintain: the platform is Docker.

## 14. Roadmap

Each phase delivers standalone value:

- **P0 (1 day)** — Run `deadcode` and `go-callvis` by hand on the monorepo. Dead-code baseline and team-appetite validation. Zero code written.
- **P1 (1–2 weeks)** — Indexer + graph tool family over MCP + Docker. No UI. Immediate value: Claude Code queries structure instead of grepping, over-writes less code.
- **P2 (2–3 weeks)** — Plans: block schema, tool family, minimal plan UI with comments, GitHub login.
- **P3 (1 week)** — Enforcement hook with thresholds. Only here does the gate become mandatory.
- **P4** — Navigable map, drift reports, `local_mount`/`local_push` sources with watch.

## 15. Risks and mitigations

| Risk | Mitigation |
|---|---|
| Stale index (the historical killer of these tools) | Per-package incremental + watch + freshness visible in the UI and in every MCP response |
| Process fatigue: every change requires a plan | Hook threshold, path whitelist, single-step plans allowed |
| VTA slow on a large monorepo | Per-module/service indexing, SSA cache, measure in P1 before committing |
| Team adoption | Start read-only (map + dead code deliver value asking nothing); the gate arrives in P3, not day one |
| Webhooks cannot reach the internal network (github.com) | Configurable polling per source |

---

*Decisions made and closed: single Go binary · SQLite (`modernc.org/sqlite`) · precision over breadth (SSA/VTA, Go-only v1, SCIP as the multi-language path) · typed JSON blocks, not MDX · GitHub App, not OAuth App · MCP over Streamable HTTP · chi for routing · React + Vite + Tailwind embedded UI · source model (github / local_mount / local_push) · hook-based enforcement with threshold · project name and codebase entirely in English.*