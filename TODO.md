# TODO

Known gaps, in rough priority order. Each entry says where the work lands and what
already exists, so picking one up does not mean re-deriving the context.

---

## 1. The plan as a Notion-style block document

**The design is closed and written down: [docs/plan-editor.md](docs/plan-editor.md).** Read it
before picking up any slice below — it holds the document model, the per-kind treatment, the Go
changes layer by layer, and the visual spec down to the token. This entry is only the sequence.

### Why the previous attempt was thrown away

The owner rejected it in these words: *everything is separated into little boxes, and Notion,
Obsidian and Confluence do not work like that.* He was right, and the cause was structural, not
cosmetic: `PlanSection` boxed each section, `BlockShell` boxed each block with a header naming
its type, and `StepSection` boxed each step — three levels of nested card. A separate markdown
editor dialog was also tried and called *unusable*: the ask is in-place editing **in the
document**, with `/` to insert and drag handles to reorder, the way Visual Plan does it.

### Decided, do not re-litigate

- **Tiptap 3, pinned at 3.29.2, every `@tiptap/*` on the exact same version** (their peers are
  exact pins; one drifting package breaks `pnpm install`). MIT. Headless, so it forces **zero
  CSS** on us and the OKLCH tokens stay the only colour system.
  - Not **BlockNote**: block props are capped at `boolean | number | string`, which turns every
    `ApiContractPayload` into a JSON string blob and kills the compiler-checked dispatch.
  - Not **Plate**: its drag handle is peer-bound to `react-dnd@16`, unmaintained, with open
    React 19 ref-typing issues — unacceptable under `strict` with no `any`.
  - Not **BlockSuite** (AFFiNE's editor): Lit 3 web components, not React. AFFiNE itself — a
    React app — maintains a private ~11 KB fork of `@lit/react` plus a portal to render React
    back *inside* Lit blocks, and its shadow DOM is a wall Tailwind classes do not cross. npm
    is ~13 months behind the monorepo; `@blocksuite/react` has been dead three years.
- **Docmost is the reference implementation, and it is AGPL-3.0-only.** Read it, take its
  dependency list and its patterns, copy **zero lines**. Copying a file makes LightMap AGPL as a
  whole, permanently, and §13 fires on internal self-hosting (it keys on *modifying* plus users
  over a network, not on distributing). `apps/*/src/ee` and `packages/ee` are proprietary with
  no compliance path at all — stay out entirely. Its `extensions/drag-handle.ts` is a trap: an
  unattributed fork of an MIT package we can just install.
- **Patterns taken from docmost** (ideas, not code): the schema/view split, where a `Node` takes
  its React component as an option and mounts it via `ReactNodeViewRenderer`; the four-file
  slash menu over `@tiptap/suggestion` + `@floating-ui/dom`, with the item list *derived* from
  `blockMeta.ts` so a new kind gets its command for free; `allow()` refusing the menu inside
  code blocks; reading mode as a distinct component with a trimmed extension list.
- **No Yjs, no collaboration.** It is the bulk of docmost's editor complexity and solves a
  problem one author and one reviewer do not have. Worse, a CRDT has no *state it was loaded
  in*, which is exactly what `saveWithChanges` diffs against. Concurrency is an optimistic
  `revision` and a 409. (`yjs` still gets installed: `extension-drag-handle` statically imports
  `isChangeOrigin` and `ySyncPluginKey` and declares no `peerDependenciesMeta`. Never register
  the `Collaboration` extension.)
- **Typed JSON stays the stored form — the "never MDX" rule in idea.md §15 survives intact.**
  Markdown remains export and paste-in (`GET`/`PUT /markdown`); the editor writes typed JSON.
  Building the editor on the markdown round-trip would inherit every parser gap as data loss.

### Closed decisions this *does* break, deliberately

- **"Plan-level blocks are the document's sections."** `planSections.ts` and `sections.go` are
  deleted along with the seven derived groups. The rule existed because a reviewer-authored
  heading had nowhere to be stored; a `heading` block kind now gives it one. Author order plus
  real headings replace the grouping, and `Block.Position` — which already preserved author
  order and was thrown away by it — finally means something.
- **`TopologicalOrder` overwrites `Step.Position` on every write**, which makes dragging a step
  unrepresentable. It goes, replaced by *document order is the order, and it must be a linear
  extension of `parents`*. A cycle can never be a linear extension, so this subsumes cycle
  detection; keep `ErrCycle` as the error value.

Update CLAUDE.md's closed-decision list as each of these actually lands, not before.

### Slice 0 — Go: the whole-document write path

No UI. `heading` block kind; `document.go` (`Document` gains an ordered `Nodes` list and loses
its parallel slices, so ownership is position, exactly like the markdown parser's cursor
already works); `order.go` (linear-extension check + LCS); `Revision` on `plans` with optimistic
concurrency; **the rewritten differ**; `UpdateDocument`; `PUT /api/plans/{id}/document`.

This is the TDD slice — domain plus use case, no infrastructure needed. It also fixes the
*Smaller things* entry below on its own: identity becomes id-based everywhere, the positional
fallback that turned one removal into a cascade is deleted, and `block_moved` /
`block_reordered` / `block_retyped` join the change kinds. Reordering one block in a 40-block
document must produce exactly **one** row.

**Done.** `go test ./...` green. `document.go` (`Document.Nodes` + `Flatten`), `order.go`
(`assertLinearExtension` + `movedIDs` over an LCS), `blocks.go` gained `heading`, the differ is
rewritten onto global id maps, `UpdateStep` reuses block ids via `spliceStepBlocks`, `Revision`
is persisted and migrated, and `PUT /api/plans/{id}/document` is live. `sections.go` and the
`## Label` emission are gone; an unanchored `##`/`###` now parses into a `heading` block instead
of being a hard error. Four use-case tests cover it: a no-op save records nothing and keeps every
id, one drag is one `block_reordered`, a cross-owner drag is one `block_moved` naming both
owners, and a stale revision is refused.

Two things deliberately left for later, both noted so they are not lost:

- **Autosave dedup.** With a debounce, editing one paragraph three times writes three rows.
  `ChangeRepository.Append` should become an upsert keyed on
  `(plan_id, kind, step_id, block_id, field)` bounded by `plans.decided_at` — earliest
  `prev_value` kept, latest `next_value` wins. **Moved to slice 2**, where autosave exists and
  it can actually be demonstrated.
- **The revision check lives in the use case, not in SQL.** `UpdateDocument` compares against the
  loaded revision and returns `ErrStaleRevision` → 409, which is what the editor needs. A
  `WHERE id = ? AND revision = ?` compare-and-swap in `Save` would close the TOCTOU window, but
  every other write path (approve, comment, archive) shares that statement without touching
  `Revision`, so it is not a one-line change. Worth doing if a second writer ever exists.

### Slice 1 — the reading view

Tiptap mounted `editable: false` with every node view, the full visual spec in
[docs/plan-editor.md](docs/plan-editor.md) §5, comments as a rail rather than cards, the brief
as one derived line under the title, the outline on the right. `PlanSection.tsx`,
`BlockShell.tsx` and `planSections.ts` deleted — with them go every block header bar and every
block-type label; "Note", "Diagram", "Endpoint" appear only in the slash menu.

Borders survive **only** where content is a different medium (`code`, `diff`, and the tables
inside `data_model` / `api_contract`); `callout`, `risk` and `open_question` become a 2 px left
rail on a tinted surface; everything else loses its border entirely.

**This is the slice that answers the complaint** — the same plan, one column, no boxes.

### Slice 2 — structural editing

**Partly done.** What landed: the left gutter (`+` then `⠿`, Notion's order), the block picker
(grouped, icon left, hint right — derived from `blockMeta.ts` so a new type gets its command
free), insertion with a `seedPayload` that is **valid by construction**, autosave on a 1.2 s
debounce through `PUT /document`, a 409 that stops and says so rather than overwriting, and the
save indicator. `Dropcursor`/`Gapcursor`/`UndoRedo` register **only** in edit mode.

Verified against the running server: inserting a Callout from the picker produced 18 blocks from
17, **0 lost ids**, one `block_added callout`; swapping two blocks produced exactly one
`block_reordered` naming the block and its step; restoring gave back the identical order.

`@tiptap/extension-drag-handle` and the whole yjs peer set were **removed**: node views get
dragging from `draggable: true` + `data-drag-handle`, which is built in. The design's warning
about the static yjs import stands if that package is ever reintroduced.

The block menu landed too: **Turn into / Duplicate / Delete**, in the gutter next to the handle.
Turn into offers prose→prose only (`note`, `heading`, `callout`, `risk`) because turning a code
block into an endpoint has no meaningful payload mapping, and the menu does not pretend it does.
A pending edit rides on the node's `draft` attribute until the save answers, which is what lets a
retype keep the block's id — and therefore its comment thread.

Verified through the UI against the container: Duplicate 17→18 with an identical payload, Delete
18→17 with every original intact, Turn into `callout`→`risk` keeping the id and recording exactly
one `block_retyped`.

**The autosave dedup is done** (`ChangeRepository.Append` now folds on
`(plan_id, kind, step_id, block_id, field)` bounded by `plans.decided_at`, earliest `prev_value`
kept, latest `next_value` wins). The fake in `fakes_test.go` folds the same way, or the tests
would prove something the product does not do.

### Slice 2b — the editor feels like an editor (DONE, with one cost to pay off)

**The owner's words, Aug 2026:** *it works, but the editor doesn't have the freedom other editors
have — it isn't easy to edit something or add something new, or press Enter for a new line, or
add a text or a component with `/`.*

**The cause is one decision, taken deliberately in slice 1 and now due:** every block is an
`atom`. Prose does not live in the ProseMirror document, it lives in React components behind a
click-to-edit textarea. So there is no text to type into, Enter has nothing to split, and `/`
has nowhere to be typed — the picker only opens from the `+` button.

**The fix, and it does not need a new architecture — the schema already differs by mode**
(`editable ? [...] : planNodes`), so read and edit can carry different node specs for the same
plan:

- Read mode keeps `planBlock` as an atom rendering markdown, exactly as today.
- Edit mode splits the prose kinds out into text-bearing nodes — `content: 'inline*'`, seeded
  from `payload.text` as **raw markdown shown as plain text**, which is what Obsidian's source
  mode does and what avoids building a markdown↔ProseMirror bridge for a first pass.
- `documentOf(plan, editable)` emits text content only in edit mode; `toDocument` reads
  `node.textContent` back for those kinds. Structured kinds (`code`, `diff`, `diagram`,
  `data_model`, `api_contract`, `file_tree`, `file_map`, `flow_ref`, `open_question`) stay atoms
  in both modes and keep the click-to-edit form — that part of the design is unchanged.
- Enter then splits a paragraph for free, because that is what ProseMirror does with a text
  block, and `@tiptap/suggestion` gets somewhere to watch for `/`.

Do this before step CRUD or the depends-on popover. It is the difference between a document with
editable fields and an editor.

**Built exactly as described.** [ProseBlockNode](web/src/editor/schema.ts) carries
`content: 'inline*'` with `blockId: { keepOnSplit: false }` — the half Enter creates is a new
block, and copying the id would make two nodes claim to be the same one; `toDocument` also drops
a duplicate claim, belt and braces. [ProseBlockView](web/src/editor/nodeviews/ProseBlockView.tsx)
keeps the reading view's chrome (callout tint, risk rail, heading scale) around a
`NodeViewContent`. What the payload carries besides text rides on a `meta` attribute so a save
can rebuild it. Verified through the UI: 11 prose nodes mount in edit mode, typing into one saves
its text, and Enter split a block 17 → 18 with the new half correctly owned by its step.

**The cost, and it is real:** edit mode shows the **markdown source** — `**bold**` reads as
asterisks. That is Obsidian's source mode and it is what avoided building a markdown↔ProseMirror
bridge in the first pass, but it is the wrong thing to *read*. So editing is now a deliberate
state: [ModeToggle](web/src/components/plan/ModeToggle.tsx) defaults to **Read**, and the editor
is keyed on the mode so each gets a clean instance with its own schema. Verified: read mounts 0
prose nodes and is not editable, edit mounts 11 and is, switching either way is clean.

**Paid off.** [markdown.ts](web/src/editor/markdown.ts) uses **`@tiptap/markdown`** — first party,
already at 3.29.2, and it replaces the `marked` + `turndown` pair docmost needs for its clipboard.
`new MarkdownManager({ extensions: inlineMarks })` with **only the marks** registered; `parse()`
gives back one paragraph whose inline content is what an `inline*` node wants, and `renderNodes`
plus `decodeHtmlEntities` gives the markdown back. Marks: bold, italic, code, strike, link.

**The trap worth knowing, because it would have poisoned the change list:** serialising escapes
`_ * [ ] ~`, so re-writing an untouched block changes its bytes and invents a diff.
`proseText()` in [toDocument.ts](web/src/editor/toDocument.ts) compares the parsed inline run
against the stored text and returns the **stored string verbatim** when they match.

Verified against the real plan: edit mode renders 18 `<strong>` and 70 `<code>` with **zero**
literal `**`, and entering edit mode left the revision untouched with **0 blocks drifted**.

`@tiptap/html`, `marked`, `turndown`, `turndown-plugin-gfm` and the standalone document/paragraph
/text extensions were installed on a first attempt and then removed — none of them is needed.

[keymap.ts](web/src/editor/keymap.ts) still handles the *atom* blocks, which have no text to
type into: select one with the drag handle, then **Enter** appends a note below and **`/`** opens
the picker by clicking the gutter's own `+`, so the menu anchors where the reviewer is looking.

Still open in this slice:

- **Drag-to-reorder is unverified.** The DOM is right — `draggable="true"` on every `planBlock`
  wrapper, the handle present, ProseMirror editable, dropcursor registered — and it matches
  Tiptap's documented node-view pattern. But Playwright would not synthesize HTML5 drag-and-drop
  repeatably, so it has only been proven through the API, never through an actual drag. **Try it
  by hand before trusting it.**
- Step create, delete and reorder; the Depends-on popover.
- The prose budget as a **live counter that turns `danger` at 900**, so the reviewer hits Enter
  instead of a save error. The budgets stay in the domain; only the failure mode moves.

### Slice 3 — structured blocks editable

Inline editors for `code`, `diff`, `diagram`, `open_question`, `file_map`, `file_tree`,
`flow_ref`; dedicated form panels for `api_contract` and `data_model` — the two "genuinely rich
payloads" the owner said could wait. This absorbs item 6 below.

**Demo:** author a whole plan from an empty document without touching MCP.

### Slice 4 — polish

The step DAG behind a **Map** popover in the header, markdown paste-in through the document
endpoint, keyboard shortcuts, undo/redo across saves.

## 2. Diagrams: full screen, editable, exportable

Asked for alongside the editor, but independent of it and shippable first.

- **Full-screen view.** A diagram block opens into its own route or overlay. Nothing structural
  is missing; it is a view.
- **Export as PNG / SVG, copy as image.** Nearly free today —
  [SketchDiagram.tsx](web/src/components/blocks/SketchDiagram.tsx) already calls `exportToSvg`
  and the package also exports `exportToBlob`; copy-as-image is a `ClipboardItem` with
  `image/png`. Worth doing regardless of everything else here.
- **Editing the drawing by hand** is the part that collides with a closed decision, listed below
  under *Considered and deliberately not done* and now reopened. The problem is not rendering,
  it is that the stored format has to stay something the agent can read back: today a `diagram`
  block only accepts `kind: mermaid`, and that is what makes a hand-drawn look cost nothing in
  trust. Options, none free:
  - Keep mermaid as the source and treat a hand-edited scene as a **second, human-only**
    representation, marked as such so the agent knows it cannot read it.
  - Store the scene and generate mermaid back from it. Sound in principle, and the hard part in
    practice.
  - Accept scene JSON as the source and give up agent readability for that block.

**Precedent worth copying, from the Obsidian Excalidraw plugin:** its `.excalidraw.md` is a
normal markdown file holding YAML frontmatter, the user's prose, a fenced ```` ```compressed-json ````
block with the scene (LZ-String, split into 256-character chunks so git and sync diff it
sanely), and a *Text Elements* section that mirrors the drawing's text so search can find it.
That last part is the interesting idea for LightMap: the drawing carries a plain-text shadow of
itself, which is exactly what an agent would need to read.

## 3. A comments rail

All comments on the plan in a right-hand sidebar — anchor, state, jump to the target — so they
can be worked through without hunting for them in the document.

Half of it exists: [OpenQuestionsSection.tsx](web/src/components/plan/OpenQuestionsSection.tsx)
already collects unresolved feedback in one place, and the plan detail response carries every
comment with its anchor. What is missing is the persistent rail and the resolved ones. The
right-hand column is currently the TOC ([PlanTOC.tsx](web/src/components/plan/PlanTOC.tsx)), so
this is a tab or a second panel there, not a new layout.

The owner's note that *"if it were a markdown file it would be easier to see the line number"*
is the real dependency: line numbers need a text projection of the plan, which is item 1.
Anchors (`plan` / `step:<id>` / `block:<id>`) are what exist until then, and `Markdown()` now
gives the text those line numbers would count.

### The model to copy: a code review, not a comment box

**Requested by the owner (Aug 2026).** Word and GitHub both anchor a comment to a *span of the
document*, keep a thread under it, and — the part that matters most here — mark it **outdated**
when the anchored text changes underneath. That is exactly the check the reviewer wants: *did
the agent change what I asked, and did it change it correctly?* Three things are missing today:

- **A quoted anchor, not just an id.** Store the text the comment was made against alongside
  `step_id` / `block_id`. The rail then shows what was said about *what*, and the plan detail
  can render the quote even after the block moved.
- **Outdated.** A comment whose anchored text no longer matches is stale: the agent touched it.
  This is derivable — `plan_changes` already records every edit with the block id — so the
  state is computed, not stored, and cannot drift. Three states then: open, resolved, outdated.
  Outdated is the strongest signal in the loop: it says *look here, something moved*, without
  claiming the fix is right.
- **Threads, not one reply.** `comments.reply` is a single string set at resolve time. A real
  exchange needs replies as rows with an author, so the reviewer can push back on an answer and
  the agent can respond again. That is a `comment_replies` table, or a `parent_id` on
  `comments`; resolving stays a property of the thread, not of a message.

Worth deciding together with item 1: if a comment can anchor to a line range of the markdown
projection, the anchor has to survive re-serialization — which argues for anchoring to the
block id *plus* a quote, and computing the line from the projection at render time rather than
storing it.

## 4. The code map — the other half of the product

Everything in idea.md §6 and the graph MCP tool family. This is the deliberate v2:

- Indexer: `go/packages` + SSA + `callgraph/vta`, per-package incremental
- Tools: `trace_flow`, `get_callers` / `get_callees`, `impact_of`, `find_dead_code`,
  `search_symbols`, `get_conventions`
- Real sources: `github` (App clone + push webhook), `local_mount` (fsnotify),
  `local_push` (`lightmap watch`). Today `sources` only holds placeholder rows.
- `plan_steps.refs` currently stores plain path strings. It becomes the `step_refs` join onto
  indexed symbols — that table is what lets the UI paint a plan onto the map.
- `flow_ref` blocks already store and render the intent; they light up when this exists.
- When the indexer lands, the final Docker stage must move from `alpine` back to
  `golang:1.x-alpine`: `go/packages` type-checks and needs the toolchain at runtime.
  There is a comment marking the spot in the [Dockerfile](Dockerfile).

## 5. Enforcement hook

Design doc §12, roadmap P3. `PreToolUse` on `Edit|Write|MultiEdit` asking the server whether
the session has an approved plan.

Needs a server endpoint that answers "does agent session X have an approved plan?" —
`plans.agent_session` is already stored for exactly this.

Ship the **threshold** with it, not after: small diffs and whitelisted paths pass without a
plan. Without that, process fatigue kills the tool (§15).

## 6. Per-type forms for the remaining block types

**Absorbed into item 1, slice 3.** The old modal (`components/blocks/editor/`) is deleted with
the redesign; the forms come back as in-place editors inside their node views, so this is no
longer a separate task. Kept as an entry only so the ordering is not lost: `api_contract` and
`data_model` are the two worth doing first, being the fiddliest to hand-edit as JSON.

## 7. GitHub App login

The MCP API is properly authenticated (hashed bearer tokens, scope checked, 401 without one).
The **web UI is not**: it attributes every action to `LIGHTMAP_LOCAL_USER`.

Until this lands, do not expose the UI beyond a trusted network. Setting `--local-user ""`
forces token auth on the UI too, which is a stopgap, not a login.

Design doc §11: GitHub App (not OAuth App), user-to-server flow, configurable base URL so
GitHub Enterprise works with the same code.

The UI is already shaped for it: [UserMenu.tsx](web/src/components/layout/UserMenu.tsx) renders
the avatar and says out loud that the identity is local, and `CurrentUser.avatarUrl` is already
on the wire and rendered through `AvatarImage`.


---

## Considered and deliberately not done

- **Checklist block.** The reference tool has interactive checkboxes for implementation steps.
  LightMap's `steps` already are the ordered work; a second checklist would duplicate them.
  Revisit only if steps turn out to be too coarse.

- **Wireframe / canvas surface.** Their canvas holds artboards of product screens for UI-heavy
  plans. Their own `exemplar.md` says backend-architecture plans get **no canvas**, which is
  the shape LightMap handles. Worth building only when LightMap starts reviewing UI work.

- **Agent-authored HTML/SVG in diagrams.** The reference tool accepts raw HTML + CSS in its
  diagram block. idea.md rules this out ("no MDX and no executable content"), and
  `ValidateBlockPayload` rejects any diagram `kind` other than `mermaid`. Excalidraw renders
  the *same validated Mermaid source*, so the sketch look costs nothing in trust — keep it
  that way.

- ~~**Excalidraw as an authoring surface.**~~ **Reopened by the owner, Aug 2026 — see item 2.**
  The original reasoning still describes the cost, so it is kept here rather than deleted:
  letting a reviewer redraw a diagram by hand means storing Excalidraw scene JSON, which is the
  executable-content door the rule above closes, and it leaves the agent unable to read back
  what changed. What changed is the priority, not the trade-off; item 2 lists the three ways
  out and none of them is free.

- **An MCP tool to archive, restore or delete a plan.** Those are the reviewer's controls. An
  agent that could delete the plan you rejected would just delete it and start over, which is
  the review loop gone. `list_plans` hides archived plans and `get_plan` warns about them; that
  is all the agent needs.

- **Archiving as a seventh status.** It would collide with the lifecycle in §15 — an approved
  plan that gets archived must still read as approved, because the plan *is* the record of the
  decision that unlocked writing code. `plans.archived_at` is orthogonal on purpose.

- **Adapting BuilderIO/agent-native.** Investigated: the repo has **no LICENSE file** and
  `templates/plan` is `private: true`, so the plan app is source-available, not reusable.
  Separately, it is a React Router 7 SSR app on Node with Drizzle + libsql, TipTap and their
  `@agent-native/*` framework — adopting it would replace LightMap's architecture (single Go
  binary, embedded SPA, modernc SQLite, no Node at runtime). The npm packages
  `@agent-native/core` / `toolkit` / `skills` are MIT but are an app framework, not plan
  components. No need to re-investigate this.

---

## Smaller things

- ~~**The change list is noise when a step's blocks are rewritten.**~~ **Scheduled: item 1,
  slice 0.** A real revision reported *15 changes*: `Removed Code`, `Added Callout`,
  `Removed Callout`, `Added Code`… because `update_plan_step` mints a fresh id for every block
  of the step, so `plan.Diff` falls back to position matching and any insertion or removal
  shifts everything after it. The fix is in the design: `UpdateStep` reuses the existing id when
  the incoming block matches by index and type, and the differ drops positional matching
  altogether in favour of global id maps plus an LCS for the reorder rows.

- `plan_steps` has no `status` column, though `plan_steps.status` appears in idea.md §7.
  Steps are currently derived-state only. Decide whether per-step progress is worth it.
- Nothing purges archived plans on a schedule. If the archive ever grows past being useful, a
  retention sweep would go in the use-case layer next to `DeletePlan`, reusing the same gate.
- No pagination in the UI plan list — the API takes `limit` / `offset`, the UI ignores them.
- `web/` has no test setup. Domain and use cases are covered in Go; the UI is verified by
  hand and by Playwright scripts kept outside the repo.
- `update_plan_step` cannot change a plan's `language`, so switching a plan to another language
  after the fact means the agent rewrites the prose but the tag stays. Add it to the step tool,
  or a small `set_plan_language`, when someone actually asks.
- The main JS chunk is past Vite's 500 kB warning. mermaid and Excalidraw are both already
  lazy; the rest is React plus Radix. Worth a `manualChunks` pass only if first paint suffers.
- Excalidraw logs `Failed to use workers for subsetting` on the console and falls back to the
  main thread. It is the library's own message, harmless, and would need a COEP/COOP header
  pair to silence — not worth the CSP surface today.
