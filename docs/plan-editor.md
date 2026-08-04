<!-- Design record for TODO item 1. Written Aug 2026, before slice 0. -->

> **Historical.** Written while a plan was still a DAG of steps. The library choice (§1) and the
> OKLCH calibration (§5b) stand and are why the editor is Tiptap; everything that anchors a block
> to a step is superseded by idea.md §16. This record is not maintained — read it for the
> reasoning, not for the current shape.

# LightMap plan document — Notion-style block editor architecture

## 1. Editor library

**Tiptap v3, headless, pinned at 3.29.2.** The deciding constraint is the document model, not the feature list: ProseMirror node attributes hold arbitrary JSON, so a whole `PlanBlock.payload` lives in one attr unchanged and the discriminated union in `web/src/api/types.ts` maps 1:1 with no encoding step. BlockNote caps block props at `boolean | number | string` (`PropSpec<PType extends boolean|number|string>`), which would turn every `ApiContractPayload` / `DataModelPayload` into a JSON string blob and kill compiler-checked dispatch exactly where it matters; Plate's drag handle is peer-bound to `react-dnd@16.0.1` (last publish ~4 years ago, peers `react >= 16.14`, open React 19 ref-typing issues) which is unacceptable under strict + no-`any`. Tiptap declares React 19 in every peer, ships MIT for all four hard requirements (node views, slash primitive, drag handle, read-only from the same components), and forces **zero CSS** on us — no stylesheet, no class prefix, no `--bn-*` layer to reconcile against the OKLCH ramp. The Notion chrome being our code is what `CLAUDE.md`'s "componentize from the start" wanted anyway.

```bash
pnpm add @tiptap/react@3.29.2 @tiptap/core@3.29.2 @tiptap/pm@3.29.2 \
         @tiptap/starter-kit@3.29.2 @tiptap/extensions@3.29.2 \
         @tiptap/suggestion@3.29.2 \
         @tiptap/extension-drag-handle@3.29.2 \
         @tiptap/extension-drag-handle-react@3.29.2 \
         @tiptap/extension-node-range@3.29.2 \
         @tiptap/extension-collaboration@3.29.2 @tiptap/y-tiptap yjs y-protocols \
         prosemirror-markdown zod
```

Notes that are not optional:
- Pin every `@tiptap/*` to the **exact** version (no carets). Their peers are exact pins; one drifting package breaks `pnpm install`.
- `@tiptap/extension-collaboration`, `@tiptap/y-tiptap`, `yjs`, `y-protocols` are installed **only** because `extension-drag-handle`'s `dist/index.js` statically imports `isChangeOrigin` and `ySyncPluginKey` and declares no `peerDependenciesMeta`. Never register the `Collaboration` extension. If the ~100 KB matters later, vendor the extension and stub those two call sites — do not do it now.
- `Placeholder` moved into `@tiptap/extensions` in v3; verify the export name at install and adjust the import, not the plan.
- `prosemirror-markdown` (MIT, by the ProseMirror author) is the prose ↔ `note.text` bridge. Do **not** hand-roll a markdown serializer.
- `zod` guards `node.attrs` (`Record<string, any>` in prosemirror-model). One schema per block kind, parsed on the way into a node view and again on the way out to the wire. This is the "type the API boundary explicitly" rule, and it is real budgeted work, not a shim.

---

## 2. Document model

### The shape

The plan becomes **one flat ordered list of top-level nodes**. Ownership is a function of position, exactly like `markdown_parse.go`'s existing cursor (`p.stepID` set by `readStep`, consumed by every following `readBlock`). Nothing nests. That is what makes drag-and-drop trivial and what removes the second layer of cards.

ProseMirror top-level schema:

```
doc  ::=  planTitle planSummary (blockNode | stepNode)*
```

| Node | Kind | Attrs | Content |
|---|---|---|---|
| `planTitle` | singleton, not draggable, not deletable | — | `text*` (no marks) |
| `planSummary` | singleton, not draggable, not deletable | — | `inline*` |
| `stepNode` | draggable | `stepId: string`, `risk: 'low'\|'med'\|'high'`, `refs: string[]`, `parents: string[]` | `inline*` (the title) |
| `lmNote` `lmHeading` `lmCallout` `lmRisk` | draggable, text-bearing | `blockId: string \| null` (+ `level`, `tone`) | `inline*` |
| `lmBulletList` `lmOrderedList` `lmBlockquote` | draggable, text-bearing | `blockId: string \| null` | native list/quote content |
| `lmOpenQuestion` `lmDiagram` `lmCode` `lmDiff` `lmDataModel` `lmApiContract` `lmFileTree` `lmFileMap` `lmFlowRef` | draggable, `atom: true` | `blockId: string \| null`, `payload: unknown` | none |

**A block belongs to the step heading above it.** No step heading above it ⇒ it is plan-level (`StepID == ""`). Dragging a block into a step is a reorder and nothing else. Dragging a step heading carries nothing with it by default — you drag the blocks too, or `NodeRange` selection moves the run; slice 2 uses `@tiptap/extension-node-range` so selecting a step heading + its blocks and dragging moves the run as one.

### Where identity lives

- **Step identity** — `stepNode.attrs.stepId`. Author-given, unique inside the plan (`PRIMARY KEY (plan_id, id)` in `schema.sql:42-52` is unchanged). The client mints the next free `s<n>` when a step heading is created. **Pressing Enter at the end of a step heading creates a paragraph, never a second step; splitting a step heading mints a fresh id for the new one and leaves the original id on the first half.** This is the single rule that keeps `step_refs` alive — a step id must never silently migrate to different content.
- **Step dependencies** — `stepNode.attrs.parents: string[]`, edited by a compact "Depends on" popover under the heading that lists only steps *above* this one in the document. The DAG is real data, not derived from order; the order must merely be consistent with it (below).
- **Block identity** — `blockId` attr. Round-tripped verbatim. New nodes carry `blockId: null`; the server mints via the existing `IDMinter` and the PUT response returns `blockIds` in document order, which the client patches back into the null slots with `tr.setMeta('addToHistory', false)` so the undo stack and the cursor survive.
- **Comment anchors** — unchanged. `comments.step_id` / `comments.block_id` point at the same ids, and `detachOrphanedComments` (`sqlite/plans.go:92-105`) still catches genuine deletions. Because retyping now preserves the id (§4), turning a note into a callout no longer orphans its thread — a real bug fix falling out of the model.

### Order and the DAG

Today `Step.Position` is overwritten by `TopologicalOrder` on every write (`validate.go:174-211`, `plan.go:85-88`, `254-266`, `markdown_parse.go:332-339`), so dragging a step is unrepresentable. **Delete `TopologicalOrder` and `sortStepsByPosition`.** Replace with:

> **Document order is the order. It must be a linear extension of `parents`: every parent must appear at a lower index than its child.**

A cycle can never be a linear extension, so this subsumes cycle detection (keep `ErrCycle` as the error value, drop the separate pass). The editor prevents the violation at the drop site (the drag handle refuses a drop above a parent and shows *"blocked by step 2"*); the server validates as the last line of defence with a field error naming both steps. This applies to `NewPlan` too — `create_plan`'s `steps` array is already an order, and the MCP description gains "…and must come before".

### Wire format

`PUT /api/plans/{planID}/document`

```jsonc
{
  "revision": 7,
  "title": "Rework the plan document",
  "summary": "…",                              // still capped at 500
  "nodes": [
    { "kind": "block", "id": "blk_1", "type": "note",    "payload": { "text": "Prose in **markdown**." } },
    { "kind": "block", "id": null,    "type": "heading", "payload": { "level": 2, "text": "Architecture" } },
    { "kind": "block", "id": "blk_9", "type": "diagram", "payload": { "kind": "mermaid", "source": "…" } },
    { "kind": "step",  "id": "s1", "title": "…", "rationale": "…", "risk": "med",
      "refs": ["internal/app/plans.go"], "parents": [] },
    { "kind": "block", "id": "blk_3", "type": "code",    "payload": { … } }   // belongs to s1 by position
  ]
}
```

The server derives `StepID` and `Position` from the walk — it never trusts a client-supplied `stepId` on a block, so the two can't disagree. This is the same `plan.Document` the markdown parser already produces, so **there is exactly one whole-document write path in the domain** (`(*Plan).ApplyDocument`), reached from two adapters (JSON, markdown).

`plan.Document` gains a node list and loses its parallel slices:

```go
type Document struct {
    PlanID, Title, Summary, Language string
    Nodes []DocumentNode
}
type DocumentNode struct {   // exactly one non-nil
    Step  *StepDraft
    Block *BlockDraft
}
// Flatten derives StepID and Position from position in the document.
func (d *Document) Flatten() (steps []StepDraft, blocks []BlockDraft, err error)
```

`ParseMarkdown` is retargeted to emit `Nodes`; `ApplyDocument` calls `Flatten` first and is otherwise unchanged.

---

## 3. The block kinds

Twelve exist (`blocks.go:50-55`). **One is added: `heading`.** Nothing else. Paragraphs, lists and blockquotes fold into `note`.

| Kind | Editor treatment |
|---|---|
| `note` | **Native.** This *is* the paragraph. `payload.text` is markdown; the node is `content: 'inline*'` and round-trips through `prosemirror-markdown`. A bullet list, an ordered list or a blockquote is **one** `note` whose text is the markdown list/quote — the node is `lmBulletList` etc. but it serializes to `note`. The 900-char budget stays in the domain and becomes a **live counter that turns `danger` at 900** in the editor, so a reviewer hits Enter (a second note) instead of a save error. The closed decision survives verbatim; only its failure mode moves from rejection to affordance. |
| `heading` **(new)** | **Native.** `{ level: 2|3, text }`, `text` capped at `MaxTitleLen` (200) — structure, not prose, so no 900 budget. `content: 'inline*'`, `## `/`### ` input rules, feeds the outline. Level 1 is the plan title; steps are their own node, not a heading level. |
| `callout` | **Native.** `content: 'inline*'` for `text`, `tone` an attr driven by the drag-handle menu, optional `title` as an inline field. Already the only block that escapes `BlockShell` today — it was right. |
| `risk` | **Native.** `content: 'inline*'` for `text`, `level` an attr with a three-way toggle in the gutter menu. |
| `code` | **Custom, editable in place.** Atom node; `CodeBlock.tsx` renders read mode; clicking swaps in a plain `<textarea>` bound to `payload.content` with a language `<Select>` and filename `<Input>` in the strip. Annotations are edit-only via a small row list. |
| `diff` | **Custom, editable in place.** Same pattern, `payload.patch` in a textarea, `filename` in the strip. |
| `diagram` | **Custom, editable in place.** `DiagramBlock` read mode; click reveals a mermaid source textarea with live re-render on debounce. The sketch/crisp toggle stays. |
| `open_question` | **Custom, form behind a click.** Read mode = today's option buttons + Answer flow (the reviewer must be able to answer in **read** mode — this is the review loop). Editing question/options opens the inline form. |
| `file_map`, `file_tree`, `flow_ref` | **Custom, form behind a click.** Simple enough for inline row editors (add/remove/reorder path rows), not a modal. |
| `data_model` | **Custom, form behind a click.** Keeps `DataModelBlock` read-only; the form is a real field-table editor. **Deferrable to slice 3** — this is one of the "genuinely rich payloads" the brief allows. |
| `api_contract` | **Custom, form behind a click.** Same. Keeps `ApiContractBlock` read-only; dedicated form panel. **Deferrable to slice 3.** |

**No new Go kind for paragraph, list or blockquote.** They are `note`. The cost is stated and accepted: you cannot drag a single bullet out of a list in slice 1. A generic `table` kind and a `divider` kind are the obvious next two — not now (`data_model` and `api_contract` are the tables that matter).

Registration is generated from one table, `web/src/editor/extensions/blockNodes.ts`, keyed on the `BlockType` union, and a test asserts every union member has a node, a renderer, a zod schema, a seed payload and an outline entry. ProseMirror silently drops unknown nodes on paste; that test is what stops a Go-side kind from vanishing without a message.

Every kind gets `seedPayload(type)` in `web/src/editor/document/seeds.ts` returning a payload that is **valid by construction** (`code` → `{language:'text', content:'…'}`, `data_model` → one field `id: uuid`, `file_map` → one placeholder path). Inserting from the slash menu never produces a document the server will reject — which is the answer to `decodePayload` rejecting empty payloads (`blocks.go:493-497`) and to the fact that every block write revalidates the whole plan.

---

## 4. Go changes, layer by layer

### Domain — `internal/domain/plan`

**`blocks.go`**
- Add `BlockHeading BlockType = "heading"`, `headingPayload{Level int; Text string}`, its case in `ValidateBlockPayload` (level ∈ {2,3}, text non-empty and ≤ `MaxTitleLen`), and the entry in `AllBlockTypes()`.

**`document.go` (new)** — `Document`, `DocumentNode`, `Flatten()`. Move `Document` out of `markdown_parse.go`.

**`order.go` (new)**
- `assertLinearExtension(steps []StepDraft) error` — one pass, index map, field error `steps[i].parents: step %q must come before %q in the document`.
- `lcsKeep(before, after []string) map[string]bool` — longest common subsequence over id sequences. Used by the differ, ~25 lines, no dependency.

**`validate.go`** — `Draft.Validate` calls `assertLinearExtension` instead of `TopologicalOrder`. Keep `len(Steps) == 0` → error: **a plan still needs at least one step**, and the editor refuses to delete the last step heading. Keep every other ceiling.

**`plan.go`**
- `Step.Position` is the document index; delete `TopologicalOrder` and `sortStepsByPosition`.
- Add `Revision int` to `Plan`.
- `UpdateStep`: when `patch.Blocks` is supplied, match incoming blocks to the step's existing blocks **by index, reusing the id when the type matches** (today it mints fresh ids for all of them, `plan.go:270-278`). Splice the step's blocks back at the position of its first block instead of appending to the end of the global list. These two lines are what let the differ drop its positional fallback entirely.
- `ReplaceBlockPayload` unchanged (still cannot retype — retyping goes through the document write, which already carries `Type` per node).

**`changes.go` — rewritten differ.** Four new kinds:

```go
ChangeStepReordered  ChangeKind = "step_reordered"
ChangeBlockMoved     ChangeKind = "block_moved"      // owner changed
ChangeBlockReordered ChangeKind = "block_reordered"  // position changed, same owner
ChangeBlockRetyped   ChangeKind = "block_retyped"
```

Algorithm, replacing `blocksOf` / `blocksByPosition` / `sharesBlockIDs` (all deleted):

1. Build **global** id→block maps for before and after (no per-owner bucketing for identity).
2. id in both: `Type` differs → `block_retyped` (`Before`/`After` = the type names); else payload differs → `block_edited`; `StepID` differs → `block_moved` (`Before`/`After` = the owner step titles, or `"the plan body"`).
3. id only in after → `block_added`. id only in before → `block_removed`.
4. Per owner, over the ids that survived **and kept that owner**, run `lcsKeep`; emit `block_reordered` for each id outside the LCS.
5. Steps: same shape — `step_added` / `step_removed` / field-wise `step_edited` (unchanged) + `step_reordered` from `lcsKeep` over step ids.

**Why this stops reading as noise.** The LCS complement is the *minimal* set of things that moved: dragging one block to the bottom of a 40-block document produces exactly one `block_reordered` row, not 39. Deleting a block produces exactly one `block_removed` and no cascade, because identity is by id everywhere and the positional fallback — the source of the phantom-edit cascade — no longer exists. A cross-owner drag says "moved out of *Wire the handler* into *Validate the payload*" instead of a removal plus an addition on two different steps.

**Second noise source: autosave.** With a 1.5 s debounce, editing one paragraph three times writes three `block_edited` rows. Fix in the repository, not the domain: `ChangeRepository.Append` becomes `Append(ctx, planID string, since *time.Time, changes []plan.Change)`; for each change it first attempts

```sql
UPDATE plan_changes SET next_value = ?, created_at = ?
WHERE plan_id = ? AND kind = ? AND step_id = ? AND block_id = ? AND field = ?
  AND created_at > ?          -- plans.decided_at, or '' when never decided
```

and inserts only when zero rows are affected. The earliest `prev_value` is kept, the latest `next_value` wins. *What changed since your review* becomes one row per thing that changed, which is what it always claimed to be.

**`sections.go` — deleted**, along with `PlanSections()`, `SectionOf` and `markdown.go`'s `## Label` emission. This deviates from the closed decision *"Plan-level blocks are the document's sections"*, deliberately: that rule existed because a reviewer-authored heading had nowhere to be stored. It now does. Author order plus real headings replace the seven derived groups, and `Block.Position` — which already preserved author order and was thrown away by the grouping — finally means something.

**`markdown.go` / `markdown_parse.go`** — retargeted onto `Document.Nodes`. Add heading serialization (`<!-- lightmap block=… type=heading -->` + `## Text`). An **unanchored** `##`/`###` becomes a new `heading` block instead of the current hard parse error (`markdown_parse.go:104-107`), which removes the format's nastiest failure mode. Markdown stays **export + paste-in**; the editor never writes through it.

### Application — `internal/app`

```go
func (s *PlanService) UpdateDocument(ctx context.Context, planID string, doc *plan.Document, revision int) (*plan.Plan, error)
```

Load → compare `revision` (mismatch ⇒ `ErrStaleRevision`) → `before := p.Clone()` → `p.ApplyDocument(doc, s.ids.NewID, s.clock.Now())` → `saveWithChanges`. `UpdatePlanFromMarkdown` becomes `ParseMarkdown` + `UpdateDocument`. `saveWithChanges` keeps its shape; it gains the `p.DecidedAt` argument for the dedup above. No new port, no new interface. `AnswerQuestion` deliberately stays outside `saveWithChanges`: it is the reviewer's own action, and showing it back in *What changed* would be noise.

`PlanRepository.Save` gains optimistic concurrency — `UPDATE plans SET …, revision = revision + 1 WHERE id = ? AND revision = ?`, zero rows ⇒ `plan.ErrStaleRevision`. The interface stays declared in `internal/app`; `internal/infra/sqlite` implements it. `schema.sql` gains `revision INTEGER NOT NULL DEFAULT 0` on `plans`.

### Delivery

**`internal/delivery/httpapi`**
- `PUT /api/plans/{planID}/document` → `updatePlanDocument`. Request DTO decodes the wire format above into `plan.Document`; `409 Conflict` with `{error:"stale", revision:<current>}` on `ErrStaleRevision`. Response is the full `planResponse` plus `blockIds` in document order.
- `planResponse` gains `revision int`.
- Keep `PATCH /{planID}`, `PATCH /{planID}/steps/{stepID}`, `PATCH /{planID}/blocks/{blockID}`, `PUT /{planID}/markdown` and the answer route. None are used by the editor; they are the MCP-shaped surface and the plan list's title edit. Do not delete working endpoints in this change.

**`internal/delivery/mcpapi`** — `blockInput.Type` enum gains `heading`, and its payload doc gains `heading{level,text}`. No new tool, no tool removed. `update_plan_step`'s block replacement now preserves ids by index (domain change), which quietly fixes the change list for agent revisions too.

---

## 5b. Calibration against Notion (owner's screenshots, Aug 2026)

Six dark-mode screenshots were measured. Where they disagree with §5 below, **the screenshots
win** — the owner asked for a copy, and §5 was written before seeing them.

| Element | What Notion actually does | Correction to §5 |
|---|---|---|
| Callout | **Full tinted background**, ~6px radius, emoji icon left, ~12px/16px padding, no rail | §5 says 2px left rail + tint. **Wrong.** Full tint, no rail. |
| Quote | Left rail only (~3px), **no background**, ~14px padding-left | The rail treatment belongs here, not on the callout. |
| Code | Filled surface one step lighter than the page, ~8px radius, generous padding, **no border at all** | §5 keeps a border. Drop it — the fill is the boundary. |
| Body prose | Near-white, high contrast | Confirms `ink`, not `ink-2`. |
| H2 rhythm | Large gap above, small gap below | Confirms `mt-10 mb-1`. |
| Bullets | `•` at top level, `◦` nested, ~2rem indent, tight between items | As specced. |
| Gutter | `+` **then** `⠿`, both left of the text, very low contrast until hover, aligned to the block's first line | §5 had no order. `+` is the outer one. |
| Selection | A **ring** hugging the block at its own radius | Confirms outline-not-border. |
| Slash menu | Grouped under muted section labels, each row = icon + title + **right-aligned shortcut hint**, a footer row with `esc` | §5 did not specify. Copy this shape. |
| Empty line | Placeholder text on the focused empty block only | Confirms. |
| Table | Thin borders on every cell, header row tinted and bolder | Confirms the `data_model` / `api_contract` treatment. |

## 5. Visual specification — reading view

All values are tokens from `web/src/index.css` or the two added below. No raw hex, no Tailwind default palette, no arbitrary `text-[10px]`.

### New tokens (`index.css`, inside `@theme inline`)

```css
--container-doc: 46rem;          /* max-w-doc */
--text-doc: 1rem;
--text-doc--line-height: 1.75;   /* text-doc */
```

Everything else already exists.

### Layout

- Page background `bg-canvas`. **No card anywhere in the document.** The only surviving `border-b` above the body is `PlanHeader.tsx:59`, which is chrome.
- Column: `mx-auto max-w-doc px-6 pb-32`, a single column at every width. Wide content scrolls horizontally **inside itself** (`overflow-x-auto`); the page body never scrolls sideways.
- Left gutter: the column wrapper carries `pl-9` (2.25 rem) and every node's hover controls are absolutely positioned at `left-[-2.25rem]`, so the text measure never shifts when the handle appears.
- Right rail (`hidden xl:block`, `w-48`, `sticky top-20`): the outline only. No spine, no dots, no count pills — right-aligned links at `text-2xs text-ink-3`, active one `text-ink`. The dagre step DAG (`StepOverview`) leaves the document body and lives behind a **Map** popover in `PlanHeader`.

### Type scale and rhythm

| Element | Spec |
|---|---|
| Plan title | `text-[1.875rem] font-semibold leading-[1.2] tracking-[-0.021em] text-ink` |
| Summary (lede) | `mt-3 text-[1.0625rem] leading-[1.7] text-ink-2` |
| Brief line | `mt-4 text-sm text-ink-3` |
| Heading L2 | `mt-10 mb-1 text-[1.1875rem] font-semibold tracking-[-0.01em] text-ink` |
| Heading L3 | `mt-6 mb-0.5 text-base font-semibold text-ink` |
| Step heading | wrapper `mt-14 border-t border-line pt-6`; ordinal `text-ink-3 tabular mr-2`; title `text-[1.375rem] font-semibold text-ink` |
| Step meta line | `mt-1.5 text-2xs uppercase tracking-wide text-ink-3`, `·`-separated; risk shown **only** at `med`/`high`, in `RISK_META`'s accent |
| Body paragraph | `mt-2 text-doc text-ink` |
| List | `mt-2 pl-5 marker:text-ink-3`; `li + li { margin-top: 0.25rem }` |
| Structured block | `mt-5` |
| Caption | `mt-2 text-sm text-ink-3` |

`ink` for body prose (the token comment is explicit that `ink-2` reads washed out over a paragraph), `ink-2` for rationale and summary, `ink-3` for meta, captions and chrome labels.

### Borders — the actual complaint

**Delete `PlanSection.tsx` and `BlockShell.tsx`.** 178 lines produce the double-card nesting. With them go every block header bar, every accent icon chip in the flow, and — most importantly — **every block-type label**. "Note", "Diagram", "Endpoint" appear only in the slash menu and the drag-handle menu, never in the document.

**Keeps a border** — content that is not prose and must read as a distinct medium:
- `code`, `diff`: `rounded-lg border border-line bg-sunken`, exactly one border. Filename strip only when `filename` is set: `border-b border-line/70 px-3 py-1.5 text-2xs text-ink-3`. Remove the `-m-3` at `CodeBlock.tsx:14` and `DiffBlock.tsx:16` — the padding they were cancelling is gone.
- `data_model` field table and `api_contract` parameter/response tables: `rounded-lg border border-line overflow-hidden bg-sunken`, header row `bg-raised/40`. The `api_contract` summary line itself is borderless prose.

**Rail, not a box** — 2 px left rule + tinted surface + `rounded-r-md px-4 py-2.5`, no full border:
- `callout`: `border-l-2` + `bg-*-soft/40` from `calloutTone.ts`
- `risk`: `border-l-2 border-danger bg-danger-soft/30`, level as an inline `text-2xs uppercase text-danger` label
- `open_question`: `border-l-2 border-question bg-question-soft/35`; options become plain radio rows, not bordered buttons; the Recommended marker is a `text-2xs text-success` word, not a chip; the answered state is one line of `text-success` text, not a strip.

**Loses every border:**
`note`, `heading`, `flow_ref`, `file_map`, `file_tree`, `diagram` (drop the `bg-sunken/50 p-3` plate, centre the SVG, caption below), the step "card", the changes panel, the review brief, the comment cards, the TOC frame, and the `OpenQuestionsSection` panels.

### The derived overview, without the grid

`ReviewBrief` keeps its derivation (`blastRadius.ts`, `RISK_RANK`, unanswered/unresolved counts) — closed decision, and it is the derivation that is protected, not `ReviewBrief.tsx:50`'s 3-cell bordered panel. It becomes **one line under the title**:

> `12 files · 6 steps · highest risk med · 2 open questions · 1 unresolved comment`

`text-sm text-ink-3`, `·` separators, every segment a jump link, the risk word in `RISK_META`'s accent, the two "waiting on you" counts in `text-question` / `text-brand-hi`. *Overview first* is preserved; the box is not.

`ChangesPanel` loses `rounded-xl border border-brand/30 bg-brand-soft/30 p-4` and becomes a borderless list under the brief line, each row `text-sm text-ink-2` with a `border-l-2 border-brand pl-3` rule on the group.

### Comments

The card at `CommentItem.tsx:26` goes. A thread renders **after** its node, inside the node view wrapper but outside `NodeViewContent`, with `contentEditable={false}` (the standard ProseMirror pattern):

- thread: `mt-2 border-l border-line pl-3 space-y-2`; unresolved: `border-l-brand/50`
- avatar `size-5`, author `text-sm font-medium text-ink-2`, body `text-sm text-ink-2`, meta `text-2xs text-ink-3`
- resolution reply: `text-sm text-success` prefixed by a check icon, no `bg-success-soft` strip
- a comment count chip sits in the **right** gutter at `-right-8`, revealed on node hover

### Hover, selection, changed

```css
.lm-node                       { position: relative }
.lm-gutter                     { position:absolute; left:-2.25rem; top:.15rem;
                                 display:flex; gap:.125rem; opacity:0; transition:opacity .12s }
.lm-node:hover .lm-gutter,
.lm-node:focus-within .lm-gutter { opacity:1 }
.ProseMirror-selectednode      { outline:2px solid var(--brand); outline-offset:2px; border-radius:6px }
.lm-node[data-changed]         { box-shadow: inset 2px 0 0 var(--brand);
                                 padding-left:.75rem; margin-left:-.75rem }
```

An **outline**, never a border, for selection — it must not shift layout. The `Changed` marker in the body is that inset brand rail plus a tooltip; `ChangedBadge.tsx` survives only inside the changes list. `CopyButton` and `DiagramStyleToggle` currently depend on `group-hover/block:opacity-100` from `BlockShell`; they move to the `.lm-node` / `.lm-gutter` pair — retarget those three call sites (`CopyButton.tsx:32`, `DiagramStyleToggle.tsx:39`) or they become permanently invisible.

Placeholder on the empty focused paragraph: `text-ink-3`, *"Write, or press / for blocks"*.

### Reading vs editing

One Tiptap instance, `editable` toggled from the header (`Read` / `Edit`), **the same node views in both**. Read mode drops the drag handle, the slash menu and the placeholders — recreate the editor on the flip (`useEditor` keyed on mode; the document is small and this avoids fighting extensions that ignore `editable`). Default: Read when `status === 'in_review'`, Edit for `draft`. `actions.canEditBlocks` (`dto.go:264`) gates the toggle's existence; approved/done/rejected/archived are read-only, as they already are in the domain.

---

## 6. File plan

### Delete

```
web/src/components/plan/PlanSection.tsx
web/src/components/plan/BlockWithComments.tsx
web/src/components/plan/CommentThread.tsx
web/src/components/plan/PlanTOC.tsx
web/src/components/plan/edit/EditableProse.tsx
web/src/components/blocks/BlockShell.tsx
web/src/components/blocks/NoteBlock.tsx
web/src/components/blocks/editor/            (all 7 files)
web/src/lib/planSections.ts
internal/domain/plan/sections.go             (+ its test)
```
`web/src/components/plan/PlanMarkdownEditor.tsx` is already deleted and stays deleted; `useSavePlanMarkdown` / `savePlanMarkdown` are repointed at the document endpoint.

### Create

```
web/src/editor/usePlanEditor.ts
web/src/editor/extensions/index.ts                 buildExtensions({ editable })
web/src/editor/extensions/PlanTitle.ts
web/src/editor/extensions/PlanSummary.ts
web/src/editor/extensions/StepNode.ts
web/src/editor/extensions/blockNode.ts             createBlockNode() factory
web/src/editor/extensions/blockNodes.ts            the one table, keyed on BlockType
web/src/editor/extensions/SlashMenu.ts             @tiptap/suggestion config
web/src/editor/nodeviews/StepNodeView.tsx
web/src/editor/nodeviews/ProseBlockNodeView.tsx    note / heading / callout / risk
web/src/editor/nodeviews/AtomBlockNodeView.tsx     read renderer + edit affordance
web/src/editor/nodeviews/NodeGutter.tsx            drag handle, +, comment count
web/src/editor/document/fromPlan.ts                Plan -> ProseMirror JSON
web/src/editor/document/toDocument.ts              ProseMirror JSON -> wire
web/src/editor/document/prose.ts                   prosemirror-markdown bridge
web/src/editor/document/payloadSchemas.ts          zod, one per kind
web/src/editor/document/seeds.ts                   seedPayload(type)
web/src/editor/menu/SlashMenuList.tsx              cmdk
web/src/editor/menu/BlockMenu.tsx                  turn into / duplicate / delete / copy
web/src/components/plan/PlanOutline.tsx
web/src/components/plan/StepMeta.tsx
web/src/components/plan/StepDependsOn.tsx
web/src/components/plan/CommentRail.tsx
web/src/components/blocks/forms/*.tsx              one per structured kind
web/src/styles/document.css                        .lm-doc rhythm + ProseMirror rules

internal/domain/plan/document.go       + document_test.go
internal/domain/plan/order.go          + order_test.go        (linear extension, LCS)
internal/delivery/httpapi/document.go
```

### Rewrite

`PlanDetailPage.tsx`, `PlanDocument.tsx`, `ReviewBrief.tsx`, `ChangesPanel.tsx`, `OpenQuestionsSection.tsx`, `CommentItem.tsx`, `CommentDialog.tsx`, `Markdown.tsx` (read-mode prose only, borderless), `StepSection.tsx` → `StepNodeView.tsx`, `edit/PlanEditingProvider.tsx` (now carries the editor + save state), `BlockRenderer.tsx` (becomes the atom node-view dispatch, keeps `assertNever`), `CalloutBlock/RiskBlock/OpenQuestionBlock/FlowRefBlock` (rail treatment), `blocks.go`, `plan.go`, `validate.go`, `changes.go`, `markdown*.go`, `app/plans.go`, `httpapi/{dto,handlers,router}.go`, `sqlite/{plans,changes}.go`, `schema.sql`, `mcpapi/tools.go`, `web/src/api/{types,client,queries}.ts`, `web/src/lib/changes.ts` (four new kinds), `web/src/hooks/useActiveSection.ts` (heading/step ids).

### Build order — each slice ends demoable

**Slice 0 — Go: the document write path.** `heading` kind, `document.go`, `order.go`, linear-extension validation, `Revision`, the rewritten differ, `UpdateDocument`, `PUT /document`, the `Append` dedup. No UI. **Demo:** `curl` a reordered document, `GET` it back with the change list showing exactly one `block_reordered`. `go test ./...` green — this slice is TDD (domain + use case, no infra needed).

**Slice 1 — the reading view.** Tiptap mounted `editable: false` with every node view, the full visual spec, comments in the rail, the brief line, the outline. `PlanSection` / `BlockShell` / `planSections.ts` deleted. **Demo: this is the slice that answers the owner's complaint** — the existing plan, no boxes, one column.

**Slice 2 — editing prose, headings and steps.** `editable` toggle, slash menu, drag handle, `+` button, block menu (turn into / duplicate / delete), step create/delete/reorder, Depends-on popover, autosave with revision conflict handling, live prose counter. Structured blocks are still read-only in this slice. **Demo:** write a document by hand, reorder it, see *What changed*.

**Slice 3 — structured blocks editable.** Inline editors for `code`, `diff`, `diagram`, `open_question`, `file_map`, `file_tree`, `flow_ref`; dedicated form panels for `api_contract` and `data_model`. **Demo:** author a full plan from an empty document without touching MCP.

**Slice 4 — polish.** Map popover, markdown paste-in through the document endpoint, keyboard shortcuts, undo/redo across saves.

---

## 7. Deliberately not in the first slice

- **Collaborative editing.** yjs is installed only to satisfy the drag-handle's static imports. `Collaboration` is never registered. Concurrency is optimistic revisions and a 409, not CRDTs.
- **Per-bullet blocks.** A list is one `note`. You cannot drag a single bullet out.
- **Tables in prose.** `prosemirror-markdown` has no GFM tables. Tables are `data_model` and `api_contract`; anything else is a `code` block. A generic `table` kind is the obvious next kind and it is not this change.
- **A `divider` kind.** The step heading's top rule is the only divider the document has.
- **Inline comments on a text selection.** Comments stay anchored to a block or a step, as they are today. Range anchoring is the Tiptap paid Comments extension or real work on our own threads — later, and on our own threads.
- **Markdown as the editing surface.** `PUT /markdown` survives as paste-in and export; the editor writes typed JSON. Building the editor on the markdown round-trip would inherit every parser gap as data loss.
- **Retyping across shape families in the UI.** The domain supports any retype through the document write; the *Turn into* menu offers only prose↔prose (note / heading / callout / risk / list / quote) in slice 2, because turning a `code` block into an `api_contract` has no meaningful payload mapping.
- **Moving blocks between plans**, plan templates, block-level history, and anything touching `step_refs` resolution against the graph (that is P4).
- **`plan_changes` authorship.** Rows still do not record who made the edit. Human and agent edits look alike in *What changed*; adding an `author` column is a separate, easy change once the editor is real.
