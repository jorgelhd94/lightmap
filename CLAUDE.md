# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project status

Pre-implementation. The repository contains **only** [idea.md](idea.md) — the v0.2 design document — and no code, no Go module, no git repository.

[idea.md](idea.md) is the source of truth for scope and architecture. Read it before starting any implementation task. Its closing paragraph (§15) lists decisions that are **closed**: do not re-litigate them, re-open them only if the user asks.

## What LightMap is

An internal, fully self-hosted tool built on one thesis: **one graph, two consumers**. A deterministic index of Go code feeds simultaneously (a) a visual UI for humans and (b) MCP tools for agents. Plans written by an agent are anchored to nodes of that same graph.

Two problems are solved together, and neither half works alone:
- Agent-written plans are unreadable and have no feedback loop → structured, commentable, approvable plans.
- Nobody can follow the codebase's flows → precise call graph with interface resolution.

The table that joins both worlds is `step_refs` (§7): it anchors plan steps to graph symbols, which is what lets the UI paint a plan on top of the map and lets the agent reason about real impact. Changes that touch plans or the graph should preserve that link.

## Closed decisions (do not deviate without being asked)

- Single Go binary named `lightmap` with two modes: `lightmap serve` (server: web UI + MCP + indexer + webhooks, runs in Docker) and `lightmap index` / `lightmap watch` (CLI on the dev machine, pushes graph to the server over authenticated HTTP).
- SQLite via `modernc.org/sqlite` — pure Go, no CGO, so cross-compilation and Docker stay trivial. Do not introduce a CGO-dependent driver.
- Precision over breadth: `go/packages` + SSA + `callgraph/vta`. VTA resolves calls through interfaces; that is the whole point versus tree-sitter indexers. Go-only in v1; SCIP consumption is the multi-language path, behind an indexer interface.
- Plans are **typed JSON blocks validated against a schema**, never MDX and never executable content. The UI renders them with its own fixed components. *Under review:* the owner has asked for a markdown/MDX editing surface — [TODO](TODO.md) item 1 states what the blocks are paying for and how to add the document without losing it. Until that is decided, this rule holds.
- GitHub **App** (not OAuth App), with a configurable base URL so GitHub Enterprise Server works with the same code.
- MCP over **Streamable HTTP** at `/mcp` with `Authorization: Bearer <token>` — the server lives in a container, so stdio is not an option.
- `go-chi/chi` for routing; React + Vite + Tailwind for the UI, embedded in the binary. **TypeScript** throughout the frontend, and **pnpm** as the package manager — never npm or yarn; commit `pnpm-lock.yaml`.
- The system connects **sources**, not repos: `github`, `local_mount`, `local_push`. The `github` source is the team's shared truth (main branch); `local_*` is the dirty working tree that the plan loop actually operates against.
- Hook-based enforcement **with a configurable threshold**. The threshold is not optional polish — without it, process fatigue kills the tool.
- **Prose is budgeted, structure is not.** `summary` 500, step `title` 80, `rationale` 280, and the text of `note`/`risk`/`callout`/`open_question` 900 — enforced in the domain as field errors, not suggested in a prompt, because models follow length instructions unreliably. `diagram`, `data_model`, `api_contract`, `code`, `diff` and `file_tree` carry no such cap: the asymmetry is what pushes an agent from paragraphs into a form a reviewer can scan. Tighten a budget by changing the constant, never by adding a second limit next to it.
- **The plan opens with an overview it did not write.** [ReviewBrief](web/src/components/plan/ReviewBrief.tsx) answers blast radius, where the risk is, and what is waiting on the reviewer — all derived from the plan's structure, so no amount of prose can inflate it. Shneiderman's *overview first, zoom and filter, details on demand*; the sections and the collapsible steps are the other two.
- **A revision is read as a change list, not by re-reading the plan.** Every write that revises a plan goes through `saveWithChanges`, which diffs against the state it was loaded in and appends to `plan_changes`; the plan detail response carries the ones made after `plans.decided_at`, and the UI shows them as *What changed* plus a marker on each touched step and block. The agent never writes that list — it is derived from `plan.Diff`, so it cannot drift from what actually happened. A new mutation that skips `saveWithChanges` is invisible to the reviewer, which is the bug, not the feature.
- **Blocks belong to exactly one owner, and one tool each.** `update_plan_step` owns a step's blocks; `update_plan_blocks` owns the plan-level ones and refuses a step block by name. `plan.Diff` matches blocks by id when the owner kept any, and falls back to position only when it kept none — which is what a step rewrite looks like, since it mints fresh ids. Matching by position alone turns one removal into a cascade of phantom edits.
- **Plan-level blocks are the document's sections, step blocks are the work.** The UI groups plan-level blocks into named sections (Decisions, Context, Architecture, Data model, API, Files, Reference) via [web/src/lib/planSections.ts](web/src/lib/planSections.ts). A new block type gets an entry there too, or it silently falls into Context.
- **Archiving is orthogonal to the review lifecycle**, not a seventh status: `plans.archived_at` is a nullable timestamp, and an archived plan keeps whatever status it had. Deleting is the only destructive operation and the use case refuses it unless the plan was archived first — two deliberate steps, not one confirmation click. There is no MCP tool for any of the three: an agent that could delete the plan you rejected would leave no review loop.
- **A review comment is editable until it is resolved, and frozen after.** `Comment.CanEdit()` is the single rule behind the edit and delete controls, the `canEdit` field on the API and the guard in the use case, because a reply answers the exact words it was written against — rewriting them afterwards would make the record lie. Editing stamps `comments.edited_at` and the UI marks it, so a changed comment never looks original. Like archive and delete, none of it is exposed over MCP.
- Project name and codebase entirely in English (code, comments, commits, docs), regardless of the language of the conversation.

## Build order

The roadmap (§14) is sequenced so each phase ships standalone value; build in this order rather than vertically slicing everything at once.

P0 manual baseline (`deadcode`, `go-callvis` by hand, zero code) → P1 indexer + graph MCP tools + Docker, **no UI** → P2 plans (schema, tool family, minimal UI, GitHub login) → P3 enforcement hook → P4 map view, drift reports, `local_mount`/`local_push` watch.

The gate that blocks writing code arrives in P3, deliberately not on day one — read-only value first, mandatory process later.

## Architecture notes that span multiple sections

- **The graph exists to spend less context, not more.** Every MCP tool output is compact text with token limits and pagination (`depth`, `limit`). Adding a tool that dumps large payloads defeats the purpose.
- **Freshness is part of every response.** Stale indexes are the historical killer of tools in this category. Every MCP response and every UI view carries an index-age indicator, and re-indexing is incremental per package hash (changed packages + their reverse dependents).
- **`create_plan` validates at the edge.** A malformed plan is rejected by JSON Schema before it ever reaches the UI.
- **The Docker image cannot be `FROM scratch`.** The indexer type-checks with `go/packages`, so it needs the Go toolchain at runtime; the final stage is based on `golang:1.x-alpine`. `/data` holds SQLite, github clones, and `GOMODCACHE`.
- **`local_push` uploads structure only by default** — symbols, edges, signatures, positions — never code bodies, unless `--include-source` is passed. Zero code egress is a hard requirement of the project.
- **Entry points drive everything.** Flows are paths from entry points, and dead code is unreachability from entry points — the same reachability pass produces both. Entry point detection (`main`, HTTP handlers, gRPC, Kafka) is configurable per source in `lightmap.yaml`.

## Go architecture: onion + dependency injection

The Go side is built as an **onion architecture**. Dependencies point inward, always; nothing in an inner layer imports an outer one.

- **Domain (center)** — the model of the problem: symbols, edges, entry points, flows, plans, steps, typed blocks, status lifecycle. Pure Go, no SQL, no HTTP, no MCP, no `go/packages`. It must be testable with zero infrastructure.
- **Application / use cases** — the operations the product offers: index a source, trace a flow, compute impact, find dead code, create a plan, apply feedback, approve. This layer orchestrates the domain and speaks only to **interfaces** it declares itself (`SymbolRepository`, `SourceIndexer`, `CodeHost`, `Clock`, …).
- **Infrastructure (outer)** — the implementations: SQLite via `modernc.org/sqlite`, the SSA/VTA indexer, the GitHub App client, fsnotify watching, file system access.
- **Delivery (outer)** — chi HTTP handlers, the MCP tool surface, webhook receiver, the CLI commands, the embedded UI. These are adapters; they translate transport into use-case calls and carry no business rules.

Consequences worth stating because they are easy to violate here:
- The interface belongs to the **consumer**, not the implementation — `SymbolRepository` is defined in the use-case package, and the SQLite package implements it. Never define repository interfaces next to the SQLite code.
- SSA/VTA and `go/packages` are an infrastructure detail behind an indexer port. The design doc already anticipates SCIP as a second implementation of that same port (§6) — if swapping the indexer requires touching the domain, the layering is wrong.
- MCP and REST are two delivery adapters over the *same* use cases. A tool handler and an HTTP handler must not each contain their own copy of the logic.

**Dependency injection by constructor.** Every component receives its dependencies as interfaces through its constructor; no package-level singletons, no `init()` wiring, no globals for the DB handle, config, clock or logger. All concrete types are chosen and wired in one composition root (`main` / a `cmd` wiring function), which is the only place that knows which implementation is used. This is what makes the use cases testable with fakes and what keeps `lightmap serve` and `lightmap index` sharing the same core with different wiring.

## Testing: TDD on the core, demo first overall

Two rules that work together — read both before deciding how much testing a task deserves.

**Demo before coverage.** The priority is a working, demoable path end to end; relevant tests come after. Do not spend the bulk of a task writing tests, do not chase coverage numbers, and do not test trivia (getters, plain struct mapping, thin adapters that only translate a call). A phase is "done" when it can be shown working, with tests on the parts that actually earn them.

**TDD where it pays.** For the core logic that carries real risk, write the failing test first, make it pass, then refactor:
- The domain and use-case layers, where the onion makes tests cheap — no database, no HTTP, no Go toolchain needed.
- Interface resolution in the indexer, which is the reason VTA was chosen at all: small fixture modules under `testdata/` asserting expected symbols, edges and the unreachable set.
- The plan schema validation and status lifecycle, where a malformed plan must be rejected at the edge.

Everything else gets a test when it breaks or when the behaviour is non-obvious, not by default. Drive infrastructure through its port with fakes; reserve the few integration tests for what only the real thing proves (actual SQLite behaviour, real VTA on a fixture module, real MCP transport). Keep `go test ./...` green — a task is not done while it is red.

## Prefer proven libraries over writing it yourself

§4 already states the criterion — *boring, proven technology; this is an internal tool, not a playground* — and it is a standing rule, not just a rationale for the initial stack picks.

Before implementing anything non-trivial, look for an established library with real mileage (mature, maintained, widely adopted) and use it. Write custom code only for what is genuinely specific to LightMap: the SSA/VTA indexing pipeline, the plan schema and its semantics, the MCP tool surface, the graph↔plan anchoring. Everything around that — routing, DAG layout, JSON Schema validation, GitHub App auth, file watching, SQLite access, UI primitives — is solved-problem territory; take the known-good dependency.

When a choice is not already fixed by §4, prefer the option the ecosystem has converged on over the newer or cleverer one, and say which library you picked and why. Do not hand-roll a partial reimplementation of something that exists.

## Frontend conventions

- **TypeScript, not JavaScript.** The whole frontend is `.ts` / `.tsx` under `strict` mode. No plain `.js`/`.jsx` source files, no `any` as a shortcut, no `@ts-ignore` to silence a real problem. Type the API boundary explicitly: the plan JSON schema (§9) and the graph responses are the contract between Go and the UI, so the block types (`open_question`, `flow_ref`, `api_contract`, `file_map`, `risk`, `note`) are a discriminated union on `type`, which makes the block dispatch exhaustive and compiler-checked. Keep those types generated from or kept in lockstep with the server-side schema rather than hand-copied twice.
- **pnpm only.** Use `pnpm install` / `pnpm add` / `pnpm run <script>`. Do not run npm or yarn in this repo, and do not generate `package-lock.json` — a second lockfile is a bug, delete it if one appears.
- **Componentize from the start.** Never begin a React view as one large file to be split later. Break the UI into small, single-responsibility components on the first pass, then compose the view from them. This applies to the three views in §10 (Plans, Map, Reports): the plan DAG, a step node, a typed block renderer, a comment thread, and the approve/request-changes control are separate components from the beginning, not a refactor pending.
- Typed blocks (§9) map one-to-one onto components — one renderer per block type (`open_question`, `flow_ref`, `api_contract`, `file_map`, `risk`, `note`), dispatched from a single switch. Adding a block type must mean adding a component, never extending a monolith.

### Design tokens

The theme lives entirely in [web/src/index.css](web/src/index.css) and is **dark only, on purpose**. Style against the tokens, never against raw hex or Tailwind's default palette (`bg-slate-800` and friends are a bug here).

- Surfaces, darkest to lightest: `canvas` → `sunken` → `surface` → `raised` → `overlay`. Borders are `line` and `line-strong`. Text is `ink` / `ink-2` / `ink-3`.
- Accents are `brand` (plus `brand-hi` for text on dark), `question`, `danger`, `success`, `flow`, `contract`. Each has a `-soft` tinted surface derived with `color-mix` from the accent itself — adding a colour never means hand-mixing a second hex value.
- shadcn's semantic tokens (`--background`, `--primary`, `--muted`, …) are mapped onto these, so its components and the hand-written ones stay in step. Editing a shadcn file under `components/ui/` to fit the palette is fine; those files are ours.
- The ramp is OKLCH so the steps stay perceptually even. Anything that needs a plain `#rrggbb` — a library doing its own colour maths, mermaid via khroma — must go through `tokenHex()` in [web/src/lib/color.ts](web/src/lib/color.ts) rather than duplicating a hex value.
- `text-2xs` (11px) is the smallest step; do not reach for arbitrary `text-[10px]`. Fonts are self-hosted through `@fontsource-variable` — never add a CDN `<link>`, the server runs on a private network.
- Per-status and per-risk presentation is centralised in [web/src/lib/status.ts](web/src/lib/status.ts), per-block-type in [web/src/lib/blockMeta.ts](web/src/lib/blockMeta.ts). A new status or block type gets an entry there, not a colour decision scattered through components.

## Code style

Write self-explanatory code instead of explaining code. Comments are the exception, not the habit.

**A comment is one line.** Multi-line explanatory paragraphs are banned — nobody reads them, and the rationale they carry belongs in the commit message or in this file. If you are about to write three lines of prose above a function, write none and put it in the commit instead.

- No comments that restate what the line already says, no section-divider banners, no narration of obvious steps. If a comment is needed to make a block understandable, the usual fix is a better name or an extracted function.
- Do comment the one thing the code genuinely cannot say: a constraint from a library or protocol, a deliberate deviation, a gotcha someone would otherwise "fix" back. One line, stating the constraint — not arguing for it.
- Keep idiomatic Go doc comments on exported identifiers — that is documentation, not commentary — and keep them to one line.

## Commands

No build tooling exists yet — there is no `go.mod`, no `package.json`, and no `Makefile`. Nothing below runs until the corresponding scaffolding is created; create it as part of the first implementation task rather than assuming it is there.

Local toolchain available: Go 1.26.3, Node 24.15.0, npm 11.12.1, pnpm 10.33.4, Docker 29.4.2, git 2.54.0.

Once the Go module and the UI package exist, the standard commands apply:

```powershell
go build ./...
go test ./...
go test ./internal/indexer -run TestVTAResolvesInterface -v   # single test
go vet ./...

pnpm install                 # in the UI directory
pnpm run dev                 # Vite dev server against the Go API
pnpm run build               # must run before `go build` (embed.FS)
pnpm exec tsc --noEmit       # type check
pnpm test -- <pattern>       # single test
```

**Build ordering gotcha:** the UI is served from `embed.FS`, so the Vite build must produce its output directory *before* `go build` runs — a Go build against a missing or empty embed directory fails at compile time. Any Makefile or CI step must run the frontend build first.

## Language: English only, everywhere

**No Spanish anywhere in the repository.** This is absolute and covers every artifact, not just source files: identifiers, function and variable names, package names, file and directory names, comments, doc comments, error messages, log lines, commit messages, PR descriptions, test names and fixtures, config keys, JSON schema fields, MCP tool names and descriptions, UI copy, and Markdown docs.

The conversation happens in Spanish and what gets written stays in English — never let a term slip through from the chat into a name or a string. Reply to the user in the language they write in.

### The one exception: plan content is the reviewer's language

A plan is **user data**, not a repository artifact. Its prose is written in whatever language the reviewer reads, stored on `plans.language` as a BCP 47 tag, and the agent infers it from the language the user is speaking to it in — the user can also ask for another explicitly. `create_plan` says so, and `NormalizeLanguage` in the domain validates the tag so it is safe to put in an HTML `lang` attribute.

The line runs between **prose** and **identifiers**:

- Follows the reviewer: plan title and summary, step titles and rationales, and the text inside blocks (`note`, `risk`, `callout`, `open_question`, captions, notes).
- Stays as it is in the codebase, always: file paths, symbol names, step ids, HTTP methods and routes, `data_model` field names, `api_contract` parameter names, and the contents of `code` and `diff` blocks.

The UI chrome around a plan stays English regardless — the `LanguageBadge` exists to mark that the prose below it is not.

Nothing about this loosens the rule above. Seed fixtures may contain Spanish plan *content* because they are demo data of exactly this feature; the Go around them, including their comments, stays English.
