# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project status

P2 in progress: the plan loop works end to end. A Go module, a React UI embedded through `embed.FS`, SQLite storage, the MCP tool surface and a Docker image all exist and run. The indexer (P1) does not — a project carries the repository that names it and nothing is indexed yet.

The plan **document editor** is mid-rebuild. The whole frontend plan view was deleted on purpose and is being rewritten from zero under the owner's direction, one block type at a time. **No block is ever lost:** a type with no renderer still rides through the document in a `planBlock` node with its payload untouched, so a save returns it exactly as it arrived. Every one of the thirteen types draws. `open_question` is the one a reviewer answers, and it holds a **set** of questions rather than one: everything to settle about a part of the plan arrives together, and the queue counts questions rather than blocks. Answers go back through the document save like any other edit. The endpoint that used to write them is deleted — it bumped the revision on its own, leaving the open document a revision behind and its next save refused, and it skipped `saveWithChanges`, so an answer never reached the change list. Mermaid is loaded on first use and themed from the OKLCH tokens at runtime ([mermaidTheme.ts](web/src/editor/mermaidTheme.ts)) — khroma only understands hex, so the tokens are painted onto a canvas and read back a pixel at a time. Do not restore what was deleted or add block renderers unasked.

[idea.md](idea.md) is the source of truth for scope and architecture. Read it before starting any implementation task. Its closing paragraph (§15) lists decisions that are **closed**, and **§16 supersedes §7–§10 wherever they disagree** — it is the record of removing steps from the plan model. Do not re-litigate either; re-open only if the user asks.

## What LightMap is

An internal, fully self-hosted tool built on one thesis: **one graph, two consumers**. A deterministic index of Go code feeds simultaneously (a) a visual UI for humans and (b) MCP tools for agents. Plans written by an agent are anchored to nodes of that same graph.

Two problems are solved together, and neither half works alone:
- Agent-written plans are unreadable and have no feedback loop → structured, commentable, approvable plans.
- Nobody can follow the codebase's flows → precise call graph with interface resolution.

What joins both worlds is anchoring plan **blocks** to graph symbols (`block_refs`, §16.2), which is what will let the UI paint a plan on top of the map and lets the agent reason about real impact. It is P4 work and nothing is built yet; what has to stay true today is that refs are **derived from block payloads** — the file paths in a `file_tree`, the route in an `api_contract` — and never a hand-authored field on a block. A block type that invites an agent to type symbol names by hand breaks the derivation before it exists.

## Closed decisions (do not deviate without being asked)

- Single Go binary named `lightmap` with two modes: `lightmap serve` (server: web UI + MCP + indexer + webhooks, runs in Docker) and `lightmap index` / `lightmap watch` (CLI on the dev machine, pushes graph to the server over authenticated HTTP).
- SQLite via `modernc.org/sqlite` — pure Go, no CGO, so cross-compilation and Docker stay trivial. Do not introduce a CGO-dependent driver.
- Precision over breadth: `go/packages` + SSA + `callgraph/vta`. VTA resolves calls through interfaces; that is the whole point versus tree-sitter indexers. Go-only in v1; SCIP consumption is the multi-language path, behind an indexer interface.
- Plans are **typed JSON blocks validated in the domain**, never MDX and never executable content. The reviewer edits them through a block editor (Tiptap, headless ProseMirror) that reads and writes those same blocks — markdown is a projection of the document, never its storage.
- **There is one identity and no authentication.** Every action belongs to a single `Guest` user with a fixed id, created on first request; there is no sign-in, no session, no avatar and no GitHub App. The server binds to `127.0.0.1` on the owner's machine, which is the whole reason. Do not add a login, a token or a second user to any surface unless asked — and note the agent and the reviewer are the same row, so `createdByName` and `decidedByName` both read Guest.
- MCP over **Streamable HTTP** at `/mcp` — the server lives in a container, so stdio is not an option.
- `go-chi/chi` for routing; React + Vite + Tailwind for the UI, embedded in the binary. **TypeScript** throughout the frontend, and **pnpm** as the package manager — never npm or yarn; commit `pnpm-lock.yaml`.
- **Plans are filed under a project, and a project is not a code source.** It carries a name, an optional description and the repository that identifies it — no kind, no branch, no index status; those belong to an indexer, which will hang off the project when it exists rather than replace it. `project.Identity()` collapses every spelling of a clone URL or path to one key, and that is the whole trick: it is how an agent recognises the project it is standing in. Deleting a project that still holds plans is refused, not cascaded. **The app is always looking at exactly one project** — there is no *all projects* scope, because a plan belongs to one and a queue mixing two is a list nobody can act on. [`useCurrentProject`](web/src/hooks/useCurrentProject.ts) resolves it as URL → last one used → the first that exists, and the plan list writes its choice back into the address so a link carries the scope the screen shows. It is also why the list carries no page title and no project chip, and why a row does not repeat the project name: the breadcrumb names the page and the switcher names the project.
- **The agent resolves a project, it never invents one.** `resolve_project` answers *certain* only when the repository itself matched; a name match comes back *uncertain*, because two checkouts can share a folder name, and both that and no-match return the candidates plus an instruction to ask the human. Creating is `create_project`, a separate call to be made only after they answer. Restoring the old create-on-miss scatters plans across duplicates nobody meant to make.
- Hook-based enforcement **with a configurable threshold**. The threshold is not optional polish — without it, process fatigue kills the tool.
- **A plan is one ordered list of blocks, and order is its only structure.** There are no steps, no DAG and no per-step status — §16 removed them. Anything that needs a unit larger than a block derives it from `heading` blocks, never from a stored grouping.
- **One list item is one block.** `list_item` carries `marker` (`bullet` / `ordered` / `todo`), `text`, `checked` and `indent`; the list around it is drawn from the run of consecutive items, exactly as a section is drawn from a heading. That is what lets a reviewer comment on a single bullet, and why an ordered item stores no number — it would be free to disagree with its run. A block holding a whole list is the bug.
- **Inline emphasis is markdown inside the prose field, not a second schema.** Bold, italic, strike, `code` and links live in the same `text` a `note` always had, because the plan's canonical form is already a markdown document and the agent contract already promised it. The editor converts on the way in and out ([markdownInline.ts](web/src/editor/markdownInline.ts)), and escapes only where the raw text would come back different — a save must never invent a change the reviewer did not make.
- **Marks reach five block types and stop there:** `note`, `heading`, `quote`, `list_item` and `callout` — the set the editor builds real ProseMirror nodes for. The plan summary and every field of a structured block (`api_contract` summary and descriptions, `data_model` notes, `open_question` text, `file_tree` and `code` notes, `diagram` caption) are **plain text**, and the MCP tool descriptions say so. The reason is not that markdown could not reach them: those blocks already set paths, symbols and methods apart by position and by font, so a backtick there duplicates what the renderer said. Widening this means a read-only inline renderer and a review of every container that already spends a mark on its own field — `diagram` wraps its caption in `_…_`.
- **Prose is budgeted, structure is not, and the budget is per role.** `title` 200, `summary` 500, `heading` text 80 (`MaxHeadingLen`), `note`/`quote`/`list_item` text 900 (`MaxProseLen`), `callout` text 280 (`MaxCalloutLen`) and an `open_question` `q` 200 (`MaxQuestionLen`). The last two are tight on purpose: a callout is the one line they must not miss, and given a note's budget it becomes a highlighted paragraph; a question's context is in the blocks above it, so the field is the decision itself — enforced in the domain as field errors, not suggested in a prompt, because models follow length instructions unreliably. `diagram`, `data_model`, `api_contract`, `code`, `diff` and `file_tree` carry no such cap: the asymmetry is what pushes an agent from paragraphs into a form a reviewer can scan. Tighten a budget by changing the constant, never by adding a second limit next to it.
- **A plan is linted, not policed.** [`Plan.Lint()`](internal/domain/plan/lint.go) reports what makes a plan hard to review — a sentence over 30 words, a block over six sentences, a `list_item` carrying two, more than two `danger` callouts, bold in more than half the prose blocks, more than three prose blocks in a row — and the MCP tools return it beside the plan they just saved, under `readability`. It never rejects: the budgets refuse what the domain will not carry, and this only advises, because failing a valid plan over style would cost more attention than the style does. Inline code counts as one word, or precise prose naming real symbols would be the thing flagged hardest. `emphasis_inflation` is `danger_inflation` one level down — when most blocks bold a phrase, bold has stopped pointing at anything.
- **The lint counts; it does not judge register.** What makes an agent-written plan read as machine-written is not length but voice: verbless fragments used as punchlines, three-part lists padded to sound complete, the grand *X **is** the Y* equation restating the sentence it closes. None of that can be matched without false positives, and an agent writing for the linter produces exactly the prose the rules were meant to prevent — so it lives in the skill and in the `create_plan` description, never as a rule. The sentence cap stays at 30 for the same reason: ASD-STE100's 20/25 are limits for English procedures, Spanish needs about a fifth more words to say the same thing, and chopping sentences to hit a lower number is what produces the machine-gun register.
- **Every budget counts runes, not bytes.** Plan prose is written in the reviewer's language, so `len(s)` would make each accent cost double and hand a Spanish plan an error saying 560 where the reviewer typed 280.
- **The brief above the document is derived, like the outline.** [`planBrief()`](web/src/lib/brief.ts) compresses the blocks into what the reviewer is approving — the decisions, the loudest alerts, how many questions are waiting, which files, endpoints and tables it touches — because a reviewer reads about a fifth of the words and decides in seconds whether to trust the plan. Storing that summary would let it disagree with the document it summarises, which is the one thing it must never do.
- **A save that changes nothing is not sent.** ProseMirror normalises the document as it parses it, so opening a plan produces an update; `useDocumentSave` compares the wire payload against the blocks it loaded and stays quiet when they match. Without it, reading a plan was a write — it bumped the revision and re-validated blocks nobody touched, so a plan written under an older budget could not even be opened without an error. `toWire` therefore has to omit what Go's `omitempty` drops (`checked`, `indent`, a callout's `title`), or an untouched document looks edited.
- **The shell is shadcn's sidebar primitive, themed onto our ramp.** `components/ui/sidebar.tsx` brings the rail, the icon collapse, ⌘B and the mobile sheet, so none of that is hand-rolled any more; `AppShell` only controls `open` because the state is persisted. The installer writes a stock light HSL palette into `--sidebar-*` — it was mapped onto `sunken`/`raised`/`line`/`brand` and the `.dark` block it appends was deleted, because the theme is dark-only and has no `.dark` class for it to match. Re-running the installer will put both back.
- **Every page wears the same header row.** [PageHeader](web/src/components/layout/PageHeader.tsx) is the sidebar trigger, a breadcrumb and whatever the page can act on. The plan's review controls are that row's actions, which is why there is no separate back link: the breadcrumb is the way back.
- **Structure is derived on every read, never stored.** [`Plan.Outline()`](internal/domain/plan/outline.go) groups blocks under the headings that name them — a heading opens a section that runs until the next heading of the same or a shallower level, and what precedes the first heading is the preamble. Every overview, section grouping and *where is this block* answer comes from that one function, so the document and its structure cannot disagree. A second grouping mechanism, stored or hand-maintained, is the bug. The UI's table of contents follows the same rule one level down: it reads the headings off the open ProseMirror document, not off the API, so it tracks the reviewer's edit as it is typed. The API deliberately carries no outline field.
- **A revision is read as a change list, not by re-reading the plan.** Every write that revises a plan goes through `saveWithChanges`, which diffs against the state it was loaded in and appends to `plan_changes`; the plan detail response carries the ones made after `plans.decided_at`, and the UI shows them as *What changed* above the title plus a bar in the left gutter of each touched block. The agent never writes that list — it is derived from `plan.Diff`, so it cannot drift from what actually happened. A new mutation that skips `saveWithChanges` is invisible to the reviewer, which is the bug, not the feature.
- **Only a decision resets *What changed*, and publishing is not one.** `Decide` carries an actor and stamps `decided_at`; `PublishPlan` calls `Publish(now)` with none, so sending a plan back to review leaves the list standing — which is right, because the reviewer about to read it still has not seen those edits. The marks are ProseMirror decorations pushed in from the page ([changedBlocks.ts](web/src/editor/changedBlocks.ts)), never node attributes: nothing about them belongs to the document, and a save must not carry them back. A change of kind `block_removed` names a block that is gone, so it is listed by type and is the one row that does not jump anywhere.
- **One tool owns every block, and it can say where a block goes.** `update_plan_blocks` takes `edit` / `add` / `move` / `remove`, where `add` and `move` carry an `after` anchor — a block id, `""` for the top, absent for the end. `move` exists because removing and re-adding mints a fresh id and drops the comments anchored to it, turning one reordering into a deletion plus a rewrite in the reviewer's change list. `plan.Diff` matches blocks by id with no positional fallback, which is why `Draft.Validate` refuses a repeated id.
- **A person edits prose; the agent writes structure.** Only `note`, `heading`, `list_item`, `quote`, `divider` and `callout` are editable in the UI, the callout's tone included. Everything else (`code`, `diff`, `file_tree`, `open_question`, `api_contract`, `data_model`, `diagram`) is rendered read-only and authored over MCP, because an endpoint or a Mermaid source is not something a reviewer should be retyping by hand. The carrier node is `selectable: false` on purpose: a selected atom is replaced by whatever is typed next, which silently turned a `code` block into a `note`.
- **Ask for a reference before designing a block.** [idea.md](idea.md) §16 names Builder.io's `visual-plan` as the yardstick for what a block looks like and §10.1 names AppFlowy, AFFiNE and Docmost for the editing model. Read them first; if none covers the block, ask the owner for a reference rather than inventing one.
- **The agent names the document's parts; the product does not.** Sections come from the `heading` blocks the agent wrote, not from a fixed list of names keyed by block type. A new block type therefore needs a renderer, and nothing else.
- **The review controls read `plan.actions`, never the status a second time.** The toolbar above the document offers publish, approve, request changes, mark done and reject by filtering `REVIEW_ACTION_ORDER` against the ten boolean flags the server already computes; the first survivor becomes the primary button and the rest go behind its chevron. Deciding which button to show from `plan.status` in the component is the bug — the transition table lives in [status.go](internal/domain/plan/status.go) and the flags are its projection. `rejected` and `done` are terminal, so reject asks before it fires. A decision deliberately does **not** bump `plans.revision`: it moves no block, so a reviewer with the document open does not go stale. What it does change is `canEditBlocks`, and the open editor has to follow it — `useEditor` never re-reads that option, so `usePlanEditor` calls `setEditable` in an effect.
- **Archiving is orthogonal to the review lifecycle**, not a seventh status: `plans.archived_at` is a nullable timestamp, and an archived plan keeps whatever status it had. Deleting is the only destructive operation and the use case refuses it unless the plan was archived first — two deliberate steps, not one confirmation click. There is no MCP tool for any of the three: an agent that could delete the plan you rejected would leave no review loop.
- **A review comment is editable until it is resolved, and frozen after.** `Comment.CanEdit()` is the single rule behind the edit and delete controls, the `canEdit` field on the API and the guard in the use case, because a reply answers the exact words it was written against — rewriting them afterwards would make the record lie. Editing stamps `comments.edited_at` and the UI marks it, so a changed comment never looks original. Editing and deleting are the UI's alone; `resolve_comment` is over MCP, because closing a thread is the agent saying what it changed.
- **A comment is one message and one answer, not a chain.** Resolving freezes both halves (`CanEdit()` is `!Resolved`), which is why a resolved card collapses to one struck line instead of staying open for more. Do not add a replies table to make it a thread; the shape is the point.
- **A comment goes *outdated* when its block changes under it.** [`Comment.Outdated()`](internal/domain/plan/comment.go) reads the change list, never a stored flag, and answers the question the reviewer actually has: *did the agent touch what I pointed at?* A reorder does not count — the words the remark was written against are still the same words — while an edit, a retype and a removal do. Resolving clears it, because a closed thread is the agent already saying what it changed, and editing a comment re-anchors it: the reviewer reworded it against the text then on screen. The margin tab turns `flow` so the signal is visible without opening anything, and `get_plan_feedback` says so in words. It never claims the fix is right, only that something moved.
- **The answer is owed by the agent, not by the model.** `Comment.Resolve` closes a thread with or without a reply, and the requirement lives in the `resolve_comment` tool where it belongs: an agent that could close feedback silently would make a plan look reviewed with nothing fixed. A reviewer withdrawing their own remark has nothing to report, so the UI offers the box and does not wait for it. Putting the check back in the domain makes the human invent an answer to close their own comment.
- **Comments anchor to a block, and every block can take one.** The tab in the right margin ([CommentRail.tsx](web/src/editor/CommentRail.tsx)) is measured against the editor's own box, so it scrolls with the text rather than being repositioned per frame, and a block with open comments keeps its tab while the rest appear under the pointer. The structured blocks matter most here — an endpoint or a schema is what a reviewer pushes back on, and `get_plan_feedback` returns exactly these comments, so a block the reviewer cannot comment on is feedback the agent never gets. A block minted in the session has no id until the save returns and therefore no tab: a comment needs something to anchor to. **Writing happens beside the block, never in the panel** — a comment is about something and the something has to stay on screen, so the tab opens the thread as a popover anchored to itself and the panel is only for reading the plan's whole conversation. Which block the pointer is on is decided from the rows the rail already measured, not from `posAtCoords`: an atom has no position inside it to resolve, and every block with a node view is one. The rail draws into its own absolutely positioned box over the editor, never a portal into the editor's own container — React tearing down nodes ProseMirror has already removed throws on removeChild and takes the tree with it, and the symptom is a blank screen on the next route.
- Project name and codebase entirely in English (code, comments, commits, docs), regardless of the language of the conversation.

## Build order

The roadmap (§14) is sequenced so each phase ships standalone value; build in this order rather than vertically slicing everything at once.

P0 manual baseline (`deadcode`, `go-callvis` by hand, zero code) → P1 indexer + graph MCP tools + Docker, **no UI** → P2 plans (schema, tool family, minimal UI) → P3 enforcement hook → P4 map view, drift reports, `local_mount`/`local_push` watch.

The gate that blocks writing code arrives in P3, deliberately not on day one — read-only value first, mandatory process later.

## Architecture notes that span multiple sections

- **The graph exists to spend less context, not more.** Every MCP tool output is compact text with token limits and pagination (`depth`, `limit`). Adding a tool that dumps large payloads defeats the purpose.
- **Freshness is part of every response.** Stale indexes are the historical killer of tools in this category. Every MCP response and every UI view carries an index-age indicator, and re-indexing is incremental per package hash (changed packages + their reverse dependents).
- **`create_plan` validates at the edge.** A malformed plan is rejected by JSON Schema before it ever reaches the UI.
- **The Docker image cannot be `FROM scratch`.** The indexer type-checks with `go/packages`, so it needs the Go toolchain at runtime; the final stage is based on `golang:1.x-alpine`. `/data` holds SQLite, github clones, and `GOMODCACHE`.
- **`local_push` uploads structure only by default** — symbols, edges, signatures, positions — never code bodies, unless `--include-source` is passed. Zero code egress is a hard requirement of the project.
- **Entry points drive everything.** Flows are paths from entry points, and dead code is unreachability from entry points — the same reachability pass produces both. Entry point detection (`main`, HTTP handlers, gRPC, Kafka) is configurable per project in `lightmap.yaml`.

## Go architecture: onion + dependency injection

The Go side is built as an **onion architecture**. Dependencies point inward, always; nothing in an inner layer imports an outer one.

- **Domain (center)** — the model of the problem: symbols, edges, entry points, flows, plans, typed blocks, the outline derived from them, status lifecycle. Pure Go, no SQL, no HTTP, no MCP, no `go/packages`. It must be testable with zero infrastructure.
- **Application / use cases** — the operations the product offers: index a project, trace a flow, compute impact, find dead code, create a plan, apply feedback, approve. This layer orchestrates the domain and speaks only to **interfaces** it declares itself (`SymbolRepository`, `SourceIndexer`, `CodeHost`, `Clock`, …).
- **Infrastructure (outer)** — the implementations: SQLite via `modernc.org/sqlite`, the SSA/VTA indexer, fsnotify watching, file system access.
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

Before implementing anything non-trivial, look for an established library with real mileage (mature, maintained, widely adopted) and use it. Write custom code only for what is genuinely specific to LightMap: the SSA/VTA indexing pipeline, the plan schema and its semantics, the MCP tool surface, the graph↔plan anchoring. Everything around that — routing, DAG layout, JSON Schema validation, file watching, SQLite access, UI primitives — is solved-problem territory; take the known-good dependency.

When a choice is not already fixed by §4, prefer the option the ecosystem has converged on over the newer or cleverer one, and say which library you picked and why. Do not hand-roll a partial reimplementation of something that exists.

## Frontend conventions

- **TypeScript, not JavaScript.** The whole frontend is `.ts` / `.tsx` under `strict` mode. No plain `.js`/`.jsx` source files, no `any` as a shortcut, no `@ts-ignore` to silence a real problem. Type the API boundary explicitly: the plan block schema and the graph responses are the contract between Go and the UI, so `PlanBlock` in [web/src/api/types.ts](web/src/api/types.ts) is a discriminated union on `type`, which makes the block dispatch exhaustive and compiler-checked. Keep it in lockstep with the payload structs in `internal/domain/plan/blocks.go` rather than hand-copied twice.
- **pnpm only.** Use `pnpm install` / `pnpm add` / `pnpm run <script>`. Do not run npm or yarn in this repo, and do not generate `package-lock.json` — a second lockfile is a bug, delete it if one appears.
- **Componentize from the start.** Never begin a React view as one large file to be split later. Break the UI into small, single-responsibility components on the first pass, then compose the view from them. This applies to the three views in §10 (Plans, Map, Reports): a block renderer per type, the editor node views, a comment thread, and the approve/request-changes control are separate components from the beginning, not a refactor pending.
- Typed blocks (§9) map one-to-one onto components — one renderer per block type (`open_question`, `api_contract`, `file_tree`, `callout`, `note`), dispatched from a single switch. Adding a block type must mean adding a component, never extending a monolith.
- **Vitest covers the pure logic, and the same rule applies as in Go: only what earns it.** The suite is the document round trip, inline markdown, `planBrief`, the comment margin and the navigation links — every one of them a bug that actually happened. The centrepiece is `toProseMirror → toWire` over one of each block type: it is the executable form of *a save that changes nothing is not sent*, and it is what makes a block type with no renderer provably safe to open. Testing Library is installed for the day a component earns a test; nothing renders one yet, and views stay verified by Playwright outside the repo.
- **A list is a page, and its counts are not derived from that page.** `GET /api/plans` answers `{items, total}` and `usePlans` is an infinite query, so the list appends rather than stopping at fifty and looking complete. Every number outside the list — the sidebar's per-status badges, the archived count, the switcher's per-project counts, the three tiles — comes from `GET /api/plans/counts`, which counts in SQL. Counting a downloaded list is how those numbers came to lie, and it also had the sidebar fetching every plan of every project on every page.

### Design tokens

The theme lives entirely in [web/src/index.css](web/src/index.css) and is **dark only, on purpose**. Style against the tokens, never against raw hex or Tailwind's default palette (`bg-slate-800` and friends are a bug here).

- Surfaces, darkest to lightest: `canvas` → `sunken` → `surface` → `raised` → `overlay`. Borders are `line` and `line-strong`. Text is `ink` / `ink-2` / `ink-3`.
- Accents are `brand` (plus `brand-hi` for text on dark), `question`, `danger`, `success`, `flow`, `contract`. Each has a `-soft` tinted surface derived with `color-mix` from the accent itself — adding a colour never means hand-mixing a second hex value.
- shadcn's semantic tokens (`--background`, `--primary`, `--muted`, …) are mapped onto these, so its components and the hand-written ones stay in step. Editing a shadcn file under `components/ui/` to fit the palette is fine; those files are ours.
- The ramp is OKLCH so the steps stay perceptually even. Anything that needs a plain `#rrggbb` — a library doing its own colour maths, mermaid via khroma — must read it from the token at runtime rather than duplicating a hex value.
- Syntax highlighting is lowlight/highlight.js, which names the tokens but must never bring its palette: the `.hljs-*` rules in [document.css](web/src/styles/document.css) map onto the accents above, so a fence introduces no colour the rest of the document does not already use. Do not add a stock highlight.js theme.
- `text-2xs` (11px) is the smallest step; do not reach for arbitrary `text-[10px]`. Fonts are self-hosted through `@fontsource-variable` — never add a CDN `<link>`, the server runs on a private network.
- Per-status and per-risk presentation is centralised in [web/src/lib/status.ts](web/src/lib/status.ts), and callout tones in [web/src/lib/callout.ts](web/src/lib/callout.ts). A new status, level or tone gets an entry there, never a colour decided inside a component. The accents are spoken for one each: `brand` is the quote's, `contract`/`flow`/`question`/`danger`/`success` are the five callout tones, and risk reuses the last three.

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
pnpm test                    # vitest, once
pnpm test -- brief           # one file
pnpm run test:watch          # vitest, watching
```

**Build ordering gotcha:** the UI is served from `embed.FS`, so the Vite build must produce its output directory *before* `go build` runs — a Go build against a missing or empty embed directory fails at compile time. Any Makefile or CI step must run the frontend build first.

## Language: English only, everywhere

**No Spanish anywhere in the repository.** This is absolute and covers every artifact, not just source files: identifiers, function and variable names, package names, file and directory names, comments, doc comments, error messages, log lines, commit messages, PR descriptions, test names and fixtures, config keys, JSON schema fields, MCP tool names and descriptions, UI copy, and Markdown docs.

The conversation happens in Spanish and what gets written stays in English — never let a term slip through from the chat into a name or a string. Reply to the user in the language they write in.

### The one exception: plan content is the reviewer's language

A plan is **user data**, not a repository artifact. Its prose is written in whatever language the reviewer reads, stored on `plans.language` as a BCP 47 tag, and the agent infers it from the language the user is speaking to it in — the user can also ask for another explicitly. `create_plan` says so, and `NormalizeLanguage` in the domain validates the tag so it is safe to put in an HTML `lang` attribute.

The line runs between **prose** and **identifiers**:

- Follows the reviewer: plan title and summary, `heading` text, and the text inside blocks (`note`, `quote`, `list_item`, `callout`, `open_question`, captions, notes).
- Stays as it is in the codebase, always: file paths, symbol names, block ids, HTTP methods and routes, `data_model` field names, `api_contract` parameter names, and the contents of `code` and `diff` blocks.

The UI chrome around a plan stays English regardless. The document itself carries `lang` so screen readers and hyphenation get it right, but nothing marks it visibly: a reviewer reading their own language does not need to be told which one it is.

Nothing about this loosens the rule above. Seed fixtures may contain Spanish plan *content* because they are demo data of exactly this feature; the Go around them, including their comments, stays English.
