# Excalidraw as a design surface attached to a plan

**Date:** 2026-08-05
**Status:** exploration. No decision taken, nothing written into `idea.md`, no code.

## The proposal

Let an agent author free-form visual designs — diagrams, mockups, wireframes — over MCP, and
associate them with a plan. Several designs per plan. Each design is its own document on its own
screen; the plan links to it rather than embedding it.

The gap this targets: `diagram` blocks are Mermaid, which covers flows, sequence, ER and
architecture but cannot express a UI wireframe. Nothing in the block set can.

## Verdict

Viable, and the separate-document framing is what makes it viable. It is not P2 work — see
[Timing](#timing).

One requirement decides whether it is a feature or decoration: **a design has to participate in
the review loop.** Everything else below is detail.

## How the four initial objections resolved

Four were raised against the idea. Three were withdrawn.

### 1. "Several designs per plan" contradicts blocks-are-the-only-structure — withdrawn

The objection assumed designs would be a second container living inside the plan, which is what
§16 removed when it deleted steps. That is not the proposal: a design is a **sibling entity**,
associated with a plan, not a part of its document.

That is already a shape the product uses — comments are not blocks either, and `archived_at` is
not a status. The link from the plan into a design can be a block carrying nothing but a design
id, which is trivial to validate and invites no hand-authored content.

### 2. Excalidraw JSON is too verbose for an LLM to author — withdrawn, the claim was wrong

The objection assumed the agent would emit raw `.excalidraw` element records (~30 fields each:
`seed`, `versionNonce`, `groupIds`, `boundElements`, `roundness`, …). Checking the Excalidraw MCP
`read_me` showed a deliberately simplified dialect:

- Six required fields per element: `type`, `id`, `x`, `y`, `width`, `height`.
- Defaults are omitted, not restated.
- `label` nests inside a shape, so a labelled box is one element instead of two.
- `restoreCheckpoint` continues an existing scene without resending it.

That is cheap enough to author. The token-cost argument does not survive.

A related claim was also wrong: that Excalidraw's own AI path proves models cannot write its
format, because `@excalidraw/mermaid-to-excalidraw` exists. The MCP has models writing elements
directly, and it works.

### 3. It breaks `block_refs` derivation — narrowed, not fatal

A free-form canvas has nothing derivable: it is geometry with loose text, so no symbol or file
ref can be extracted from it. But since the design is not a block, it does not *break* the
derivation — it simply does not contribute to it.

That is an acceptable trade as long as it is explicit: **a design is a picture for a human
reviewer, not a node the agent reasons about.** The thesis (one graph, two consumers) does not
run through it.

### 4. Frontend weight and theming — withdrawn on weight, narrowed to palette

Weight is not an argument. Mermaid is already lazy-loaded on first use; a design screen is the
same pattern with its own chunk, and a couple of extra MB in the Go binary is nothing.

What remains is the palette — see [Palette](#palette-baked-into-the-payload).

## What actually matters: the review loop

Comments anchor to a block id, and `plan.Diff` only sees blocks. A design on a separate screen,
built naively, is therefore invisible to both:

- The reviewer cannot say *"this button does not belong here"*.
- When the agent redraws after feedback, nothing lands in *What changed*, so the reviewer has to
  re-read the whole canvas to find what moved.

That second one is the product's founding problem — unreviewable agent output — reproduced in
pixels instead of paragraphs. Building the feature without solving it is a legitimate choice, but
it has to be a choice, not an omission.

Both are solvable, and Excalidraw does not need to solve either.

### Comments

Excalidraw's open-source package has **no comment system** — commenting is an Excalidraw Plus
feature. There is nothing to reuse.

There is also nothing to reuse *from*: every element in a scene carries a stable `id`. A comment
thread hangs off an element id exactly the way it hangs off a block id today. Same mechanism,
different anchor.

**Known failure mode:** if the reviewer deletes a shape and redraws it, the replacement gets a new
id and the thread orphans. This is the same problem as removing and re-adding a block — the
reason `move` exists in `update_plan_blocks` — but here it cannot be prevented, because the human
is drawing freely.

### History and the change list

Excalidraw's open-source package has **no persisted version history** either; undo/redo is
in-session only, and version history is Plus.

It does not need to. A scene is an array of elements keyed by `id`, each carrying its own
`version`, so two scenes **diff by id**: added, removed, moved, restyled, text changed. That feeds
`plan_changes` the same way `plan.Diff` feeds the change list today.

The requirement is not "Excalidraw should keep history". It is "store the previous scene", which
is what the product already does for every entity it revises.

### Sending the model a PNG

Mechanically fine. `exportToBlob` / `exportToSvg` ship with the package, and MCP supports image
content in a tool result, so a `get_plan_design` tool can hand back a render.

But a PNG is a **complement, not a substitute**:

- An image tells the model the *state*, not the *change*. Recovering what a reviewer edited would
  mean comparing two pictures by eye, which is the weakest thing to ask of a model.
- The id-level diff yields *"deleted the filter panel, moved the approve button 200px right"*
  precisely and for free.

**Use both, for different jobs:** the diff in the prompt to say what changed, the PNG as context
to show how it looks.

## Practical constraints

### PNG rendering must happen in the browser

Excalidraw's export path runs in the DOM. Rendering server-side would mean headless Chrome inside
the container, which collides directly with the single-Go-binary, no-CGO, pure-Go constraint.

**Resolution:** the browser generates the PNG on save and the server stores the bytes. No headless
Chrome anywhere.

### Palette baked into the payload

The element format carries literal hex (`#a5d8ff`, `#b2f2bb`, …) and assumes a white canvas; its
dark mode is a full-bleed background rectangle plus a second hardcoded palette. Colours therefore
live *inside what the agent wrote*, so unlike Mermaid — where the theme is injected at render time
from the OKLCH tokens — changing a token does not repaint existing designs.

**Recommendation: accept it.** A design is a sketch, the hand-drawn look is half the reason to use
Excalidraw at all, and fighting its aesthetic discards the reason for choosing it. The design
screen becomes the one surface that deliberately does not obey the tokens.

## Where Excalidraw earns its place, and where it does not

The format is absolute coordinates, and much of its own reference is warnings about overlapping
elements and estimating text width by hand (`estimatedWidth ≈ text.length × fontSize × 0.5`). The
model does its own layout.

- **Use it for:** wireframes, mockups, spatial sketches — the things with no textual grammar.
- **Do not use it for:** flows, sequence, ER. Mermaid already does those, solves layout by itself,
  and is already themed from the tokens. Routing those through Excalidraw is a downgrade.

If designs end up full of flowcharts, the feature has failed.

## Open decisions

1. **Do designs participate in the review loop?** Comment threads on element ids, and design
   changes in `plan_changes`. Yes → real feature; no → decoration. Nothing else in this note
   matters as much.
2. **What does the link from the plan look like?** A dedicated block type carrying only a design
   id, versus plan-level metadata listing attached designs. The block keeps it visible in
   `Outline()` and in document order; the metadata keeps the block set smaller.
3. **Is the canvas editable by the reviewer, or read-only?** A reviewer sketching *"move this
   here"* is excellent feedback and argues for editable — but it puts a human on the structure
   side of the prose/structure line, and it means agent and human edits interleave in one scene.
4. **Palette:** accept Excalidraw's own look (recommended), or constrain the agent to a
   token-derived hex palette in the tool description.

## Timing

After the editor rebuild closes and P1 exists. Not for technical risk — because today half the
thesis (the indexer) is not built, and `open_question`, the block that closes the review loop, is
the one still in progress.

## Sources

- Excalidraw MCP `read_me` — element format, defaults, `label`, `restoreCheckpoint`, dark mode.
- <https://plus.excalidraw.com/blog/year-three> — commenting as a Plus feature.
- <https://www.opensourcealternatives.to/item/excalidraw> — open-source version stores locally,
  exports `.excalidraw` / PNG / SVG, no cloud history.
- <https://costbench.com/software/diagramming/excalidraw/> — version history listed under Plus.
