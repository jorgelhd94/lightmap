# TODO

Known gaps, in rough priority order. Each entry says where the work lands and what
already exists, so picking one up does not mean re-deriving the context.

---

## 1. GitHub App login

The MCP API is properly authenticated (hashed bearer tokens, scope checked, 401 without one).
The **web UI is not**: it attributes every action to `LIGHTMAP_LOCAL_USER`.

Until this lands, do not expose the UI beyond a trusted network. Setting `--local-user ""`
forces token auth on the UI too, which is a stopgap, not a login.

Design doc §11: GitHub App (not OAuth App), user-to-server flow, configurable base URL so
GitHub Enterprise works with the same code.

The UI is already shaped for it: [UserMenu.tsx](web/src/components/layout/UserMenu.tsx) renders
the avatar and says out loud that the identity is local, and `CurrentUser.avatarUrl` is already
on the wire and rendered through `AvatarImage`.

## 2. The code map — the other half of the product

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

## 3. Enforcement hook

Design doc §12, roadmap P3. `PreToolUse` on `Edit|Write|MultiEdit` asking the server whether
the session has an approved plan.

Needs a server endpoint that answers "does agent session X have an approved plan?" —
`plans.agent_session` is already stored for exactly this.

Ship the **threshold** with it, not after: small diffs and whitelisted paths pass without a
plan. Without that, process fatigue kills the tool (§15).

## 4. Per-type forms for the remaining block types

The block editor works for every type, but only four have a hand-written form
(`note`, `risk`, `callout`, `open_question`); the rest fall back to the JSON tab.

Adding one is a single file plus one arm in the switch in
[BlockEditorDialog.tsx](web/src/components/blocks/editor/BlockEditorDialog.tsx) — the switch is
what keeps each form typed to its own payload without a cast. Worth doing for `api_contract`
and `data_model` first, which are the fiddliest to hand-edit as JSON.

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

- **Excalidraw as an authoring surface.** Letting a reviewer redraw a diagram by hand would
  mean storing Excalidraw scene JSON, which is exactly the executable-content door the rule
  above closes, and it would leave the agent unable to read back what changed. Mermaid stays
  the stored format.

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

- `plan_steps` has no `status` column, though `plan_steps.status` appears in idea.md §7.
  Steps are currently derived-state only. Decide whether per-step progress is worth it.
- Comment editing and deletion do not exist; comments can only be added and resolved.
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
