---
name: lightmap-plan
description: Write an implementation plan into LightMap and get it reviewed by a human before writing any code. Use before starting anything non-trivial — a feature, a refactor, a migration, a schema change, anything touching more than a couple of files or carrying real risk. Also use when a plan comes back with feedback, when checking whether a plan was approved, or when the user asks to "plan this first", "send this for review", "check the plan", or mentions lightmap.
---

# LightMap: plans a human actually reviews

You write the plan into LightMap over MCP. A human reads it as a document, comments on
the exact step or block that is wrong, and approves. **Only an approved plan unlocks
writing code.**

The point is not ceremony. It is that a plan you type into chat gets skimmed, while a
plan anchored to real files, with the open decisions pulled out into their own blocks,
gets an actual answer.

## Before anything else

Check the `lightmap` MCP server is connected. If its tools are missing, stop and tell the
user how to wire it up rather than guessing:

```bash
claude mcp add --scope user --transport http lightmap http://localhost:8080/mcp
```

There are no credentials to configure — LightMap runs on the user's own machine.

## The loop

```
ensure_source  →  create_plan(publish: true)  →  hand over the URL and stop
                                                        │
                        ┌───────────────────────────────┘
                        ▼
              get_plan_status  ──── approved ────►  now write the code
                        │
                  changes_requested
                        │
                        ▼
              get_plan_feedback  →  update_plan_step   →  resolve_comment  →  publish_plan
                                    update_plan_blocks
```

### 1. Identify the project yourself

Plans are grouped by repository, and working out which one is **your job — never ask the
user, and never guess from whatever source happens to exist**. Read it from the checkout:

```bash
git remote get-url origin      # the location; identifies the repository
git rev-parse --show-toplevel  # the fallback location, and its last segment is the name
```

The name is what the reviewer sees in the sidebar, so use the repository name as a person
would say it (`payments`, not `git@github.com:acme/payments.git`). Then:

```
ensure_source(name: "payments", location: "git@github.com:acme/payments.git")
```

It returns the same id every time for the same repository — the URL spelling, the protocol
and the `.git` suffix do not matter — and creates the source the first time. Pass that id to
`create_plan`.

Two things to get right, because a wrong source is invisible until the sidebar fills with
plans filed under the wrong project:

- **Use the repository you are planning changes for**, not the one you happen to be reading.
- **A monorepo is one source.** Do not invent a source per package.

### 2. Explore before you write

A plan full of invented file names is worse than no plan. Read the code first: find the
real files, the real symbols, the real data shapes. Every `refs`, every `file_map` entry,
every `data_model` field name must be something you actually saw.

### 3. Write the plan

Call `create_plan` with `publish: true` so it lands in the human's review queue directly.
The tool's own description carries the field-level schema; what follows is how to make a
plan worth someone's time.

**Write it to be scanned.** A reviewer gives a plan ninety seconds before deciding whether
to trust it. Prose is the most expensive thing on the page and the first thing they skip.

**Prose is capped. Structure is not.** The server rejects prose over budget with a field error;
`diagram`, `data_model`, `api_contract`, `code`, `diff` and `file_tree` have no such limit. That
asymmetry is the whole design: saying more is allowed, saying it as paragraphs is not.

| Field | Budget | Enforced |
|---|---|---|
| `summary` | 2–3 sentences: the problem, then the outcome | 500 characters |
| step `title` | A label, not a sentence | 80 characters |
| step `rationale` | One sentence. Two if the *why* needs it | 280 characters |
| `note`, `risk`, `callout`, `open_question` text | A short paragraph at most | 900 characters |

Do not write to the limit. The limit is where `create_plan` starts refusing you, not a target —
a plan that hits every ceiling is exactly the wall of text nobody reads.

Three rules that do most of the compressing:

1. **If you are explaining a mechanism, you wanted a block.** A `diagram`, a `data_model`, a
   `code` snippet or a `diff` says it faster and is what gets looked at first.
2. **Never restate a block in prose.** The rationale says *why the step exists*; the blocks
   show *what it does*. Saying both doubles the length and halves the trust.
3. **Cut every sentence that would survive being deleted.** No "note that", no hedging, no
   recap of what the reader just read.

Step ids (`s1`, `s2`) are your handle for `update_plan_step` and for comment anchors. **The
reviewer never sees them**, so never write one into prose — name the step instead.

**Two homes for blocks, and the difference is structural.** The UI renders plan-level blocks
as named sections — Decisions, Context, Architecture, Data model, API, Files, Reference —
and step blocks inside the step they belong to. So:

- **Plan level** (omit `step`): the shared reference a reviewer reads once and refers back
  to. The architecture `diagram`, the `data_model`, the `api_contract`, the `file_map`, the
  decisions you need answered.
- **Step level** (set `step`): evidence for *this* step only. The `diff` it produces, the
  `code` it writes, the `risk` it carries.

Putting everything on steps is what turns a plan into one long column. Putting everything at
plan level loses which work does what.

**Steps are the order of the work.** Each is one reviewable decision, not one commit. Use
`parents` to say what blocks what — the UI draws it as a graph, so a step with no parents
reads as "can start now". Set `risk` honestly; `high` on the one step that touches money,
auth or data loss is more useful than `high` on everything.

**Blocks carry the substance.** Prose is the fallback, not the default:

| Reach for | When |
|---|---|
| `open_question` | A decision you need from them. Give `options` and mark the one you `recommend`. |
| `callout` | One line they must not miss. `decision` for the direction you committed to, `warning` for scope you cut. |
| `diagram` | Mermaid. Architecture, sequence, data flow. Renders hand-drawn. |
| `data_model` | A schema. Real column names, `pk`/`fk`, `relations`. |
| `api_contract` | An endpoint. Method, route, `parameters`, `responses`, `auth`. |
| `code` | A snippet of what you will write, with `annotations` on the lines that matter. |
| `diff` | A unified diff when the change is small and precise. |
| `file_tree` / `file_map` | Where it lands: new files, modified, deleted. |
| `risk` | A specific way this goes wrong, not a generic caveat. |

**Commit to a direction.** Do not hand over a menu. Pick one, put the rationale in the
step, and put the genuinely open decisions in `open_question` blocks where they get
answered instead of lost.

**Surface the irreversible bets early.** Wire formats, public ids, data-model shape, auth
boundaries. These are the ones that are expensive to change after the fact, so they belong
in step one, not buried at the bottom.

**Say what you reuse before what you add.** A reviewer wants to know you looked.

**It has to read standalone.** No "as we discussed", no "this revision changes X". The
person reading it may not have seen the conversation.

### 4. Language

Write the prose in **the language the user is speaking to you in**, and set `language` to
the matching BCP 47 tag (`es`, `pt-BR`, …). Honour an explicit request for another.

The line runs between prose and identifiers:

- **Follows the reviewer:** title, summary, step titles and rationales, and the text
  inside `note`, `risk`, `callout`, `open_question`, captions.
- **Never translated:** file paths, symbol names, step ids, HTTP methods and routes,
  `data_model` field names, `api_contract` parameter names, and the contents of `code`
  and `diff` blocks.

### 5. Hand it over and stop

Give the user the plan URL and **stop**. Do not start implementing. Do not ask the review
questions again in chat — they are in the plan, which is the whole point.

### 6. When feedback arrives

`get_plan_status` tells you where it stands. On `changes_requested`:

1. `get_plan_feedback` — every comment, anchored to the step or block it is about.
2. Fix the plan. `update_plan_step` for a step and the blocks inside it; `update_plan_blocks`
   for the plan-level ones. Only what you send changes.
3. `resolve_comment` on each one, with a reply saying **what you changed**. Do this after
   fixing, not before.
4. `publish_plan` to send it back.

**A rename is never only in the steps.** If the reviewer makes you change a field name, a
route or a table, the `data_model`, the `api_contract`, the `diagram` and the `file_map` are
all still on the old name. `get_plan` prints every block id in square brackets; pass them to
`update_plan_blocks` with `edit`, and use `add` / `remove` when the revision needs a section
that was not there or drops one that no longer applies. A plan that contradicts itself is
worse than one that was never revised.

Answer the comment that was made. If you disagree, say so in the reply and leave it
unresolved for them — do not silently do it your way.

**Edit, do not rewrite.** Every revision is recorded and the reviewer opens the
plan on a *What changed* list: field-by-field before → after, plus a Changed mark on each
step and block you touched. That list is how they avoid re-reading the plan, so it is only
worth anything if it is small. Send the fields that actually change — resending `blocks`
unchanged still reads as a rewrite, and a step you retitle for style costs them a line of
attention they wanted to spend on the fix they asked for.

### 7. Once approved

Now implement it. Follow the plan; if reality forces a change of shape, go back and revise
the plan rather than quietly diverging — the approved plan is the record of what was
agreed.

An approved plan is **frozen**: both update tools will refuse it. That is deliberate.

## Things that will bite you

- **Archived plans are dead.** They are hidden from `list_plans`, and `get_plan` says so.
  A human archived it on purpose; do not plan against it or try to revive it.
- **`create_plan` validates at the edge.** A malformed or over-budget block comes back as a
  field error and never reaches the UI. Read the error, fix that field — and when it tells you
  to move detail into a block, move it rather than trimming adjectives until it fits.
- **Diagrams are Mermaid only.** Raw HTML or SVG is rejected. Prose renders as markdown
  and embedded HTML is dropped — use bold, inline `code` and short lists.
- **Quote every Mermaid label:** `A["do (x)"] -->|"call()"| B`. A bare `(` in a label is a
  parse error, and writing function names into labels is exactly how you hit it. For a line
  break put a real newline inside the quotes, not `\n` or `<br>`. Leave colours to the
  theme — a `style` or `classDef` line picks light-mode hex on a dark page.
- **Do not create a second plan** because the first got feedback. Revise the one you have.

## When not to use this

A one-line fix, a typo, renaming a variable, or anything the user explicitly said to just
do. The gate exists to catch expensive mistakes, not to tax every edit — a plan for a
two-line change is the kind of friction that gets the whole practice abandoned.
