# TODO

Known gaps, in rough priority order. Each entry says where the work lands and what
already exists, so picking one up does not mean re-deriving the context.

> **Stale links below item 1.** The plan view was deleted, so entries 2, 3 and 6 still describe
> work that is wanted but link to files that no longer exist. Read them for the intent, and find
> the code they name in commit `9b2116d`. They get rewritten as the editor is rebuilt.

---

## 1. The plan document — deleted, to be rebuilt step by step

**The plan view was removed from the frontend (Aug 2026).** The last working state is commit
`9b2116d`, whose message says plainly what was worth keeping and what was wrong. Nothing here is
lost; it is parked.

### Why it was deleted rather than repaired

The editing layer grew **three mechanisms that contradict each other**, each correct for the slice
that introduced it:

1. `EditableProse` edited a block through a textarea and a per-block `PATCH`.
2. A keymap drove Enter and `/` from a ProseMirror node selection.
3. Prose blocks became real text nodes — but only in edit mode, so the same document had two
   schemas.

The third removed the reason the second existed without removing the second. On landing, the
reader got a read-only document with no affordances at all. The lesson worth carrying: **when a
slice invalidates an earlier decision, delete the earlier one in that same slice.**

### What was kept

- **The whole Go side.** `Document.Nodes` + `Flatten`, document order as a linear extension,
  `Revision` with a 409, the id-based differ with its LCS reorder rows, change folding, and
  `PUT /api/plans/{id}/document`. Tested and verified against the running server.
- **The design tokens** in [index.css](web/src/index.css), the plan list, the app shell, and the
  shadcn primitives.
- **[docs/plan-editor.md](docs/plan-editor.md)**, including §5b — the OKLCH calibration measured
  against the owner's own Notion screenshots. That survives whatever library is chosen.
- `web/src/api/` — the contract with Go, including `revision` and the document wire format.

### What was removed

`web/src/editor/`, `components/plan/` (bar an empty `PlanDetailPage` as the mounting point),
`components/blocks/`, `components/comments/`, `styles/document.css`, and the helpers only those
used: `blastRadius`, `changes`, `blockMeta`, `diff`, `mermaid`, `stepGraph`, `useActiveSection`,
`usePlanExport`, `Markdown`, `CodeFence`, `CopyButton`, `codeTheme`, `color`, `language`.

With them went every dependency left without an importer: the whole `@tiptap/*` family,
`@excalidraw/*`, `mermaid`, `dagre`, `react-markdown`, `remark-gfm` and `prism-react-renderer` —
plus the Excalidraw font-copying plugin in `vite.config.ts` that existed only to serve them. The
bundle went from ~1.1 MB to **512 kB**.

**The library choice is reopened.** idea.md §10.1 lists the three references to study first —
AppFlowy, AFFiNE and Docmost — and the five questions the comparison has to answer about each.
Nothing gets installed until that is settled.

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
