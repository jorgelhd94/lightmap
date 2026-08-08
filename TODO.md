# TODO

Known gaps, in rough priority order. Each entry says where the work lands and what already
exists, so picking one up does not mean re-deriving the context.

Rewritten Aug 2026 against the code as it stands. The previous version still described the plan
view as deleted and asked for comment threads that [CLAUDE.md](CLAUDE.md) has since closed
against; if you are looking for that history it is in the git log, not here.

---

## 1. Enforcement hook — the next real milestone

Design doc §12, roadmap P3. `PreToolUse` on `Edit|Write|MultiEdit` asking the server whether the
session has an approved plan. This is what turns LightMap from a tool you use when you remember
into one you cannot skip, and everything it needs on the server already exists.

- Needs an endpoint answering *does agent session X have an approved plan?* —
  `plans.agent_session` is stored for exactly this, and `Status.UnlocksImplementation()` is
  already the rule.
- Ship the **threshold with it, not after**: small diffs and whitelisted paths pass without a
  plan. Without that, process fatigue kills the tool (§15).

## 2. The code map — the other half of the product

Everything in idea.md §6 and the graph MCP tool family. This is the deliberate v2:

- Indexer: `go/packages` + SSA + `callgraph/vta`, per-package incremental.
- Tools: `trace_flow`, `get_callers` / `get_callees`, `impact_of`, `find_dead_code`,
  `search_symbols`, `get_conventions`.
- Attaching real code to a project: `github` (clone + push webhook), `local_mount` (fsnotify),
  `local_push` (`lightmap watch`). Today a project stores the repository that names it and
  nothing is cloned; the indexer hangs off the project rather than replacing it (§5.1).
- Blocks carry no refs field. `block_refs` is derived from block payloads — the paths in a
  `file_tree`, the route in an `api_contract` — and that table is what lets the UI paint a plan
  onto the map (§16.2).
- When the indexer lands, the final Docker stage must move from `alpine` back to
  `golang:1.x-alpine`: `go/packages` type-checks and needs the toolchain at runtime. There is a
  comment marking the spot in the [Dockerfile](Dockerfile).

## 3. A quoted anchor for a comment

`Comment.Outdated()` already tells the reviewer *the block moved under this remark*, derived from
`plan_changes` on every read. What it cannot say is **what the remark was written against**: the
block now holds the new text, so a stale thread reads as an answer to something that is no longer
on screen.

Storing the block's text alongside `block_id` at comment time would let the card show the quote,
and would let a comment survive its block being removed. It is additive — a column, a field on
the response, a `<blockquote>` in the card — and does not touch the outdated rule.

Worth doing together with a **markdown line anchor** if that ever comes up: `Plan.Markdown()`
already gives the text a line number would count, but the anchor has to survive re-serialisation,
which argues for block id + quote and computing the line at render time rather than storing it.

## 4. Diagrams: editable and exportable

The full-screen view exists ([DiagramView.tsx](web/src/editor/blocks/DiagramView.tsx)). Export is
deliberately not wanted.

**Editing the drawing by hand** collides with a closed decision. The problem is not rendering, it
is that the stored format has to stay something the agent can read back: a `diagram` block only
accepts `kind: mermaid`, and that is what makes a hand-drawn look cost nothing in trust. Three
ways out, none free:

- Keep mermaid as the source and treat a hand-edited scene as a **second, human-only**
  representation, marked as such so the agent knows it cannot read it.
- Store the scene and generate mermaid back from it. Sound in principle, and the hard part in
  practice.
- Accept scene JSON as the source and give up agent readability for that block.

**Precedent worth copying, from the Obsidian Excalidraw plugin:** its `.excalidraw.md` is a normal
markdown file holding frontmatter, the user's prose, a fenced ```` ```compressed-json ```` block
with the scene, and a *Text Elements* section mirroring the drawing's text so search can find it.
That last part is the interesting idea here: the drawing carries a plain-text shadow of itself,
which is exactly what an agent would need to read.

## 5. An identity per person — closed, on the owner's decision

**Not a task.** There is no authentication anywhere and there is one user: a `Guest` with a fixed
id, created on first request. No sign-in, no session, no token, no avatar. The server binds to
`127.0.0.1` on the owner's own machine, which is the whole reason it can be this way.

The consequence to know: the agent and the reviewer are the same row, so a plan reads Guest as
both author and decider. `plans.agent_session` is what still records which run wrote it.

Keep the port on loopback. The sketch for the day this is shared with a team — GitHub App,
user-to-server flow, server-issued scoped tokens — is parked in design doc §11 and is not to be
implemented unasked.

---

## Considered and deliberately not done

- **Comment threads.** `comments.reply` is one answer set at resolve time, and resolving freezes
  both halves. A replies table would make it a chain, and the shape is the point: a comment is one
  message and one answer. Closed in CLAUDE.md.

- **Exporting a diagram** as PNG/SVG or copy-as-image. Asked for, then dropped as unnecessary.

- **An MCP tool to change a plan's language.** The tag is set at `create_plan` from the language
  the user is speaking; nobody has needed to switch one afterwards.

- **Checklist block.** The reference tool has interactive checkboxes for implementation steps. Its
  stated reason for refusal died with steps (§16.8), and it now stands on a different one: a plan
  is a document a human approves, not a tracker. State that changes after approval belongs to
  whatever executes the plan, not to the record of what was agreed.

- **Wireframe / canvas surface.** Their canvas holds artboards of product screens for UI-heavy
  plans. Their own `exemplar.md` says backend-architecture plans get **no canvas**, which is the
  shape LightMap handles. Worth building only when LightMap starts reviewing UI work.

- **Agent-authored HTML/SVG in diagrams.** The reference tool accepts raw HTML + CSS in its
  diagram block. idea.md rules this out ("no MDX and no executable content"), and
  `ValidateBlockPayload` rejects any diagram `kind` other than `mermaid`.

- **An MCP tool to archive, restore or delete a plan.** Those are the reviewer's controls. An
  agent that could delete the plan you rejected would just delete it and start over, which is the
  review loop gone. `list_plans` hides archived plans and `get_plan` warns about them; that is all
  the agent needs.

- **Archiving as a seventh status.** It would collide with the lifecycle in §15 — an approved plan
  that gets archived must still read as approved, because the plan *is* the record of the decision
  that unlocked writing code. `plans.archived_at` is orthogonal on purpose.

- **Lint rules for register.** Verbless punchlines, padded three-part lists and the grand
  *X is the Y* equation are what make a plan read as machine-written, and none of them can be
  matched without false positives. They live in the skill; the lint counts only what a counter can
  count.

- **Adapting BuilderIO/agent-native.** Investigated: the repo has **no LICENSE file** and
  `templates/plan` is `private: true`, so the plan app is source-available, not reusable.
  Separately, it is a React Router 7 SSR app on Node with Drizzle + libsql, TipTap and their
  `@agent-native/*` framework — adopting it would replace LightMap's architecture. The npm
  packages `@agent-native/core` / `toolkit` / `skills` are MIT but are an app framework, not plan
  components. No need to re-investigate this.

---

## Smaller things

- `web/` tests cover the document round trip, inline markdown, the brief, the comment margin and
  the navigation links — the pure logic that has actually broken. Nothing renders a component yet;
  Testing Library is installed for when something earns it. Views are still verified by Playwright
  scripts kept outside the repo.
- Nothing purges archived plans on a schedule. If the archive ever grows past being useful, a
  retention sweep would go in the use-case layer next to `DeletePlan`, reusing the same gate.
- The main JS chunk is past Vite's 500 kB warning. mermaid is already lazy; the rest is React plus
  Radix. Worth a `manualChunks` pass only if first paint suffers.
- `plan_changes` is append-only and nothing prunes it. `Comment.Outdated()` reads a plan's whole
  history on every plan read, which is one indexed query and fine at this size.
