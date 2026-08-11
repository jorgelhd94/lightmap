---
name: lightmap-plan
description: Write an implementation plan into LightMap and get it reviewed by a human before writing any code. Use before starting anything non-trivial — a feature, a refactor, a migration, a schema change, anything touching more than a couple of files or carrying real risk. Also use when a plan comes back with feedback, when checking whether a plan was approved, or when the user asks to "plan this first", "send this for review", "check the plan", or mentions lightmap.
---

# LightMap: plans a human actually reviews

You write the plan into LightMap over MCP. A human reads it as a document, comments on
the exact block that is wrong, and approves. **Only an approved plan unlocks writing
code.**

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
resolve_project  →  create_plan(publish: true)  →  hand over the URL and stop
                                                        │
                        ┌───────────────────────────────┘
                        ▼
              get_plan_status  ──── approved ────►  now write the code
                        │
                  changes_requested
                        │
                        ▼
              get_plan_feedback  →  update_plan_blocks  →  resolve_comment  →  publish_plan
```

### 1. Identify the project, and ask when you cannot

Plans are filed under a project. Work out which one from the checkout rather than from
whatever happens to exist:

```bash
git remote get-url origin      # the repository; this is what makes a match certain
git rev-parse --show-toplevel  # the fallback, and its last segment is the name
```

```
resolve_project(repo: "git@github.com:acme/payments.git", name: "payments")
```

It answers in one of three ways, and only the first lets you carry on alone:

- **certain** — the repository matched. The URL spelling, the protocol and the `.git` suffix
  do not matter; the same checkout always resolves to the same id. Use it for `create_plan`.
- **uncertain** — only the name matched, and two checkouts can share a folder name.
- **no match** — LightMap has never seen this repository.

For the last two, **stop and ask the user**. Show them the candidates it returned and ask
which project this is, or whether to make a new one. Then use the id they pick, or call
`create_project` once they have said to. Never create one on your own initiative: a plan
filed under a project nobody chose is worse than a question, and duplicates are tedious to
merge back.

Two things to get right, because a wrong project is invisible until the sidebar fills with
plans filed under it:

- **Use the repository you are planning changes for**, not the one you happen to be reading.
- **A monorepo is one project.** Do not invent a project per package.

### 2. Explore before you write

A plan full of invented file names is worse than no plan. Read the code first: find the
real files, the real symbols, the real data shapes. Every `file_tree` entry,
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
| `title` | One line naming the change | 200 characters |
| `summary` | 2–3 sentences: the problem, then the outcome | 500 characters |
| `heading` text | A label, not a sentence | 80 characters |
| `note`, `quote`, `list_item` text | A short paragraph at most | 900 characters |
| `callout` text | **One line.** Not a highlighted paragraph | 280 characters |
| `open_question` `q` | The decision itself; its context is in the blocks above | 200 characters |

Do not write to the limit. The limit is where `create_plan` starts refusing you, not a target —
a plan that hits every ceiling is exactly the wall of text nobody reads.

**The server also answers with what it did not refuse.** `create_plan` and `update_plan_blocks`
return a `readability` list beside the saved plan. The plan is saved either way — these are not
errors and must not be retried as if they were — but fix them with `update_plan_blocks` before
you hand the URL over. They are the difference between a plan that gets read and one that gets
skimmed.

| Rule | Fires on |
|---|---|
| `long_sentence` | a sentence over 30 words |
| `dense_paragraph` | a `note` or `quote` over six sentences — that is a section, not a paragraph |
| `compound_item` | a `list_item` with more than one sentence |
| `danger_inflation` | more than two `danger` callouts |
| `emphasis_inflation` | two bold runs in one block, or bold in more than half the prose blocks |
| `prose_run` | more than three prose blocks in a row |

Two more the server cannot check for you:

- **`danger` is for what loses money, auth or data.** Scope you cut is `warning`; the direction
  you committed to is `decision`. Past two dangers the reader stops seeing any of them.
- **A precise number needs evidence beside it.** "the 16 call sites are unaffected" cannot be
  checked from the plan and invites the question it meant to close — either list them in a block
  or drop the count. A number you measured, like "1019 errors before and 1019 after", is the
  opposite and deserves its own line.

Three rules that do most of the compressing:

1. **If you are explaining a mechanism, you wanted a block.** A `diagram`, a `data_model`, a
   `code` snippet or a `diff` says it faster and is what gets looked at first.
2. **Never restate a block in prose.** A `note` says *why*; the block beside it shows *what*.
   Saying both doubles the length and halves the trust.
3. **Cut every sentence that would survive being deleted.** No "note that", no hedging, no
   recap of what the reader just read.

#### How it sounds

**Write it the way you would say it to a colleague standing next to you.** If you would not say
the sentence out loud, do not write it. This one rule corrects more than every count above,
because what gives an agent-written plan away is not its length — it is the register.

The tics, each with the repair:

| | |
|---|---|
| ✗ | *Freezing moves the money. No new predicate. No flags.* |
| ✓ | *Freezing moves the money, so nothing else needs a new predicate or a flag.* |

A verbless fragment reads as a punchline, and a plan that lands a punchline every third sentence
sounds like it is performing rather than reporting.

| | |
|---|---|
| ✗ | *No `AvailableBalance()`, no new predicate and no flags.* |
| ✓ | *No `AvailableBalance()` and no new predicate.* |

Three is the length a list falls into when it is padded to sound complete. If the third item
carries nothing, it is there for rhythm.

| | |
|---|---|
| ✗ | *Both permissions go only to `compliance_system`, so the permission is the feature flag.* |
| ✓ | *Both permissions go only to `compliance_system`, so until someone holds that role the endpoints are unreachable.* |

The grand equation — *X **is** the Y* — restates the sentence it closes in a more quotable shape.
It reads as a conclusion while adding nothing, and the reviewer has to re-read to find out.

Two more, without examples because they are obvious once named: metadiscourse (*it is worth
noting that*, *in other words*, *importantly*) is always deletable, and the contrast frame
(*not X, but Y*) is worth using once in a document and never twice.

**A plan is one document, and the order you send the blocks in is the order it is read in.**
There is no step list and no graph — the sequence *is* the structure, so put the work in the
order it happens.

**Headings are how you name its parts.** Open each part with a `heading` block: level 2 for a
section, level 3 for a subsection under it. Everything between one heading and the next belongs
to that heading, which is what lets a reviewer jump to the piece they care about. A long plan
with no headings is one long column nobody can navigate.

A workable shape, not a template to fill in mechanically:

```
summary  →  heading "Context"     + the diagram and the decisions
            heading "Data model"  + the data_model and the api_contract
            heading "The change"  + heading per piece of work, each with its diff/code/risk
            heading "Open questions" + the open_question blocks
```

Block ids (`b7f2…`) are your handle for `update_plan_blocks` and for comment anchors, and
`get_plan` prints every one of them in square brackets. **The reviewer never sees them**, so
never write one into prose — name the heading instead.

**Blocks carry the substance.** Prose is the fallback, not the default:

| Reach for | When |
|---|---|
| `heading` | The name of a part of the document. Level 2 for a section, 3 under it. |
| `open_question` | **A set of decisions**, not one: put everything the reviewer must settle about a part of the plan in a single block. Each question gives `options` and marks the one you `recommend`; `multi` lets them pick more than one. They answer by picking (`chosen`), by writing (`answer`), or both. |
| `callout` | One line they must not miss, and how a risk is stated. `danger` for what could lose money, auth or data; `warning` for scope you cut; `decision` for the direction you committed to. The plan's loudest one shows in the review queue. |
| `diagram` | Mermaid. Architecture, sequence, data flow. Renders hand-drawn. |
| `data_model` | A schema. Real column names, `pk`/`fk`, `relations`. |
| `api_contract` | An endpoint. Method, route, `parameters`, `responses`, `auth`. |
| `code` | A snippet of what you will write, in a real `language`, with `filename` its path. `annotations` label the lines that matter in a few words. A mock of a screen, a table or a run of explanations is not code however it is laid out — that is a run of `list_item`, one per row, which the reviewer can edit and comment on one at a time. |
| `diff` | A unified diff when the change is small and precise. |
| `file_tree` | Where it lands. One entry per file with `change` set to add, modify or delete; the folders are derived from the paths. |
| `list_item` | Points that only make sense as a series. One block per item — send them consecutively and the list is drawn around them. `marker` is `bullet`, `ordered` or `todo`, `indent` nests up to 5. Never number an ordered item yourself. |
| `quote` | Words that are not yours: an excerpt from an issue, a spec, the user. |
| `divider` | A rule where the document turns to something else. A heading usually says it better. |
| `note` | Everything that did not fit the above. The fallback, not the default. |

**Commit to a direction.** Do not hand over a menu. Pick one, say why in a `note` next to the
block that shows it, and put the genuinely open decisions in `open_question` blocks where they
get answered instead of lost.

**Surface the irreversible bets early.** Wire formats, public ids, data-model shape, auth
boundaries. These are the ones that are expensive to change after the fact, so they belong
near the top, not buried at the bottom.

**Say what you reuse before what you add.** A reviewer wants to know you looked.

**It has to read standalone.** No "as we discussed", no "this revision changes X". The
person reading it may not have seen the conversation.

### 4. Language

Write the prose in **the language the user is speaking to you in**, and set `language` to
the matching BCP 47 tag (`es`, `pt-BR`, …). Honour an explicit request for another.

The line runs between prose and identifiers:

- **Follows the reviewer:** title, summary, heading text, and the text inside `note`, `quote`,
  `list_item`, `callout`, `open_question`, captions.
- **Never translated:** file paths, symbol names, block ids, HTTP methods and routes,
  `data_model` field names, `api_contract` parameter names, and the contents of `code`
  and `diff` blocks.

### 5. Hand it over and stop

Give the user the plan URL and **stop**. Do not start implementing. Do not ask the review
questions again in chat — they are in the plan, which is the whole point.

### 6. When feedback arrives

`get_plan_status` tells you where it stands. On `changes_requested`:

1. `get_plan_feedback` — every comment, anchored to the block it is about.
2. Fix the plan with `update_plan_blocks`. It owns every block in the document; only what
   you send changes.
3. `resolve_comment` on each one, with a reply saying **what you changed**. Do this after
   fixing, not before.
4. `publish_plan` to send it back.

**A comment marked *its block changed after this was written* is one you may already have
answered** — a previous revision touched that block. Re-read the block as it stands now before
replying: the remark was written against text that is no longer there, so the answer is either
"already done, here is what changed" or a fix the earlier edit missed. Never resolve one without
re-reading; that is how a plan comes back looking reviewed with the original complaint intact.

**A rename is never only in one block.** If the reviewer makes you change a field name, a
route or a table, the `data_model`, the `api_contract`, the `diagram` and the `file_tree` are
all still on the old name. `get_plan` prints every block id in square brackets; pass them to
`update_plan_blocks` with `edit`, and use `add` / `remove` when the revision needs a section
that was not there or drops one that no longer applies. A plan that contradicts itself is
worse than one that was never revised.

**Put it where it belongs.** `add` and `move` both take `after`: the id of the block the new
one follows, `""` for the top of the document, omitted for the end. A section that answers a
comment about the migration goes next to the migration, not at the bottom. And when a block is
merely in the wrong place, `move` it — removing and re-adding loses its comments and reads as
two changes instead of one.

Answer the comment that was made. If you disagree, say so in the reply and leave it
unresolved for them — do not silently do it your way.

**Edit, do not rewrite.** Every revision is recorded and the reviewer opens the plan on a
*What changed* list: field-by-field before → after, plus a Changed mark on each block you
touched. That list is how they avoid re-reading the plan, so it is only worth anything if it
is small. Send the blocks that actually change — a heading you reword for style costs them a
line of attention they wanted to spend on the fix they asked for.

### 7. Once approved

Now implement it. Follow the plan; if reality forces a change of shape, go back and revise
the plan rather than quietly diverging — the approved plan is the record of what was
agreed.

An approved plan is **frozen**: `update_plan_blocks` will refuse it. That is deliberate.

## Things that will bite you

- **Archived plans are dead.** They are hidden from `list_plans`, and `get_plan` says so.
  A human archived it on purpose; do not plan against it or try to revive it.
- **`create_plan` validates at the edge.** A malformed or over-budget block comes back as a
  field error and never reaches the UI. Read the error, fix that field — and when it tells you
  to move detail into a block, move it rather than trimming adjectives until it fits.
- **Budgets count characters, not bytes.** An accent costs the same as a letter, so a budget is
  the same budget in every language the plan may be written in.
- **Diagrams are Mermaid only.** Raw HTML or SVG is rejected, and embedded HTML is dropped.
- **Inline markdown works in five blocks only:** `note`, `heading`, `quote`, `list_item` and
  `callout`. The plan summary and every field of a structured block — an `api_contract` summary,
  a `data_model` note, an `open_question`, a `file_tree` note, a `diagram` caption — are plain
  text, and asterisks or backticks written there reach the reviewer literally. Those blocks
  already set their paths and symbols apart without them.
- **Quote every Mermaid label:** `A["do (x)"] -->|"call()"| B`. A bare `(` in a label is a
  parse error, and writing function names into labels is exactly how you hit it. For a line
  break put a real newline inside the quotes, not `\n` or `<br>`. Leave colours to the
  theme — a `style` or `classDef` line picks light-mode hex on a dark page.
- **Do not create a second plan** because the first got feedback. Revise the one you have.

## When not to use this

A one-line fix, a typo, renaming a variable, or anything the user explicitly said to just
do. The gate exists to catch expensive mistakes, not to tax every edit — a plan for a
two-line change is the kind of friction that gets the whole practice abandoned.
