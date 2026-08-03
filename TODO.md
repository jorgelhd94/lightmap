# TODO

Known gaps, in rough priority order. Each entry says where the work lands and what
already exists, so picking one up does not mean re-deriving the context.

---

## 1. The plan as a document you can edit — markdown / MDX

**Requested by the owner (Aug 2026), and it reopens a closed decision.** idea.md §15 says plans
are typed JSON blocks, *never* MDX. Read this whole entry before touching anything: the rule
exists for reasons that are still true, and there is a way to get what was asked without
throwing them away.

### What was asked

1. Edit the plan by hand, and keep a changelog of those edits.
2. Export it and copy it to the clipboard to hand to an agent.
3. Markdown already carries mermaid and excalidraw.
4. See the diagrams full screen, edit them like Excalidraw, export and copy them as an image —
   the way the Obsidian plugin does it (own entry below).
5. Reference for the rendering model: Mintlify writes MDX and shows it rendered.

### What the typed blocks are actually paying for

Everything the UI derives rather than displays dies with free-form prose:

- [ReviewBrief](web/src/components/plan/ReviewBrief.tsx) — blast radius, where the risk is, what
  is waiting on you — is computed from steps and block types. Over a text blob it can only guess.
- The prose budgets (`MaxSummaryLn`, `MaxStepTitleLen`, `MaxRationaleLen`, `MaxProseLen`) are
  enforced per field. A markdown document has no fields to bound, and the asymmetry that pushes
  an agent from paragraphs into scannable structure goes with them.
- *What changed* comes from `plan.Diff` over steps and blocks. Diffing markdown gives a text
  diff, which is what the reviewer was trying to escape.
- [planSections.ts](web/src/lib/planSections.ts) groups plan-level blocks into named sections by
  type.
- `step_refs` (§7) — the join that will anchor plans to graph symbols — hangs off steps.

### The reconciliation worth trying first

**Keep blocks as the stored form; add markdown as a projection.** Give every block type a
canonical markdown serialization and a parser back. Then:

- ~~Export and copy-to-clipboard (2)~~ **done**: `plan.Markdown(sourceName)` renders the
  canonical document, `GET /api/plans/{id}/markdown` serves it, and the plan header copies or
  downloads it. Every block carries a `<!-- lightmap block=… -->` anchor so the parser has ids
  to match on; the format is fixed now, and the parser is what remains.
- ~~The editor edits the projection and parses it back into blocks on save~~ **done**:
  `ParseMarkdown` + `(*Plan).ApplyDocument`, behind `PUT /api/plans/{id}/markdown` and the
  *Edit as markdown* dialog. Blocks keep their id when their anchor survives, so an edit reads
  as an edit; prose typed outside a block becomes one note per paragraph, which is why nothing
  a reviewer writes has to be rejected. The budgets, the brief and the change list all survive.
  What remains is the editing **surface** — today a monospace textarea over the source, and the
  contract underneath it is now proven, so swapping in MDXEditor or BlockNote is UI-only work.
- A reviewer edit becomes a `plan_changes` row like any other, so the changelog in (1) is the
  mechanism that already exists, with an author that is a human instead of the agent.

What it cost, now that it is built: one serializer plus one parser per block type, and two
small losses to know about. A multi-line note inside a markdown table becomes one line, because
that is what a table cell is; and `after step 2` on the visible meta line is read-only — the
dependency lives in the step anchor so editing the prose cannot silently rewire the graph.
Risk and *touches* on that line **are** parsed.

**The fork in the road, to be decided deliberately and not by drift:** if markdown becomes the
source of truth and blocks are parsed out of it, the brief and the budgets become best-effort
heuristics over text. That is a real option — it is roughly what Obsidian does — but it is a
different product, and it should be chosen out loud rather than arrived at.

### On MDX specifically

Mintlify's model is not "arbitrary React in your docs": it is MDX plus a **fixed set of
built-in components** the platform renders itself. That is exactly what LightMap's block
renderers already are. So MDX-with-an-allowlist does not conflict with "no executable content";
MDX-with-arbitrary-JSX does, and must stay closed. If MDX is adopted, the allowlist is the
security boundary and belongs in the domain validation, not in the renderer.

### Libraries (surveyed Aug 2026, not chosen)

ProseMirror is the engine under Tiptap, Milkdown and BlockNote; Lexical is Meta's separate
stack. For markdown-out-of-the-box with MDX support, **MDXEditor** (MIT) is the closest fit;
**BlockNote** is the fastest route to a Notion-style block editor; **Milkdown** trades setup
cost for plugin control. Constraints that narrow this more than the feature lists do: TypeScript
under `strict`, bundled into `embed.FS` with **no CDN**, and styled against the tokens in
[index.css](web/src/index.css).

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

The block editor works for every type, but only four have a hand-written form
(`note`, `risk`, `callout`, `open_question`); the rest fall back to the JSON tab.

Adding one is a single file plus one arm in the switch in
[BlockEditorDialog.tsx](web/src/components/blocks/editor/BlockEditorDialog.tsx) — the switch is
what keeps each form typed to its own payload without a cast. Worth doing for `api_contract`
and `data_model` first, which are the fiddliest to hand-edit as JSON.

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

- **The change list is noise when a step's blocks are rewritten.** A real revision reported
  *15 changes*: `Removed Code`, `Added Callout`, `Removed Callout`, `Added Code`… because
  `update_plan_step` mints a fresh id for every block of the step, so `plan.Diff` falls back to
  position matching and any insertion or removal shifts everything after it. The plan-level path
  no longer has this (it keeps ids), and the step path should stop minting ids for blocks that
  came back unchanged — match the incoming drafts against the existing blocks by type and
  payload before assigning ids, so only what actually moved reads as a change.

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
