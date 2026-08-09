# The flow view: documenting one process visually

**Date:** 2026-08-09
**Status:** exploration, being enriched. A direction has been taken — the model traces, no indexer
— but nothing is written into `idea.md` and no code exists.

## What the owner actually asked for

Not a map of the codebase. **One process, drawn.** The questions that opened this, in their own
shape:

1. How does a bank payout work end to end, right now — what does it actually do?
2. From one endpoint, the whole path until it answers the user.
3. Rather than a general map, seeing what a single process does.
4. What happens *asynchronously* when a payin arrives — how many possible paths are there, how
   many other async functions get involved?
5. How many endpoints are exposed today, how many are guarded, and with which kind of auth?

The complaint about everything already on the market: **too generic, and too much text.**

## Why the generic tools read that way

They draw every function. A bank payout in `revo` passes through a couple of hundred, so the
output is either a plate of spaghetti or an LLM compressing it into paragraphs. Both failure modes
follow from the same choice.

n8n fits eight nodes on a screen and is legible instantly. The whole design question is therefore:
**how do you get from two hundred functions to eight nodes without a model deciding which eight?**

## The proposal: a node is a boundary crossing

Not one node per function. One node each time the flow **crosses something a human cares about**.
Everything between two boundaries collapses into the edge.

Those boundaries are concrete and detectable without ambiguity. For `revo`:

| Node kind | What detects it |
|---|---|
| HTTP entry | `r.Post("/…", handler)` in the chi router tree |
| Guard | `r.Use(…Authenticate)`, `RequirePermission`, `IdempotencyKey`, `RequireVerifiedKycOrKyb` |
| Handler | the method the route points at |
| Decision | the branch that separates success from error, or synchronous from enqueued |
| DB write | the call into the store, carrying the table |
| **Async enqueue** | `asynq` enqueue of a `task.Type…` |
| External call | the provider's HTTP client |
| Webhook return | the route the provider calls back |
| Exit | the response to the user |

Nine kinds, one icon each — the same vocabulary size as n8n. A flow through two hundred functions
draws as roughly a dozen nodes.

## The five questions, classified

Four are one graph with different starting points. The fifth is not a graph at all.

| Question | Shape |
|---|---|
| Bank payout end to end | trace from its route |
| An endpoint until it answers | trace from its route |
| What a process does, visually | the same, and it is the default view |
| What happens async on a payin | trace **across the queue hop** |
| Endpoint inventory and auth | **a table** |

Question 5 wants a list, not a canvas. Drawing it would be worse than printing it.

## The async hop, where every generic tool breaks

Question 4 is the valuable one and nothing off the shelf answers it. `revo` uses **asynq**: one
place enqueues `task.TypeX`, and a handler registered somewhere else picks it up. Between those
two functions **there is no call**. A call graph stops dead at that line.

Answering *how many paths a payin can take* means modelling the enqueue/handle pair as an edge of
its own. That is a short rule for someone who knows `revo`, and it is unguessable for a tool that
does not know what asynq is. It is also the clearest reason a bought tool will not cover this.

Visually the async segment should **hang** off the flow rather than continue the main line — the
same treatment n8n gives the sub-nodes dangling under its agent node.

---

## Who does the tracing: the model, not an indexer

**Decided in conversation, 2026-08-09.** The trace is written by a model following a skill, not
computed by an SSA/VTA indexer. What the skill stores is not the answer but the **method**: start
at the chi route, follow the middleware chain, find the store calls, find the `asynq` enqueues,
cross to the handler registered for that task type.

This skips the indexer entirely — no SSA, no VTA, no per-package incremental re-indexing, no
toolchain in the runtime image. It also generalises to any codebase without one analyser per
language, which is the same argument §6 makes for consuming SCIP rather than writing analysers.

The cost is that a model can invent a node, or quietly skip one. Two rules close that gap, and
both are requirements rather than style:

> **No node without `file:line`.** A node that cannot be cited is not drawn.

That does not make the trace deterministic. It makes it **checkable**, which is the difference
between *the model says a task is enqueued here* and *a task is enqueued at `worker.go:571`, go
and look*. It is also what keeps this out of the CodeBoarding/DeepWiki category, where the output
is a plausible narrative with nothing to verify it against.

> **The document states what it did not follow.** Branches not chased, error paths skipped, a
> `switch` with eight cases where three were read.

A trace that admits its gaps is useful. One that looks complete and is not is worse than nothing,
and it is exactly the failure the owner rejected on sight in the existing tools.

### What the model cannot do

Count. Question 5 is exhaustiveness over 630 endpoints, and a model reading four route files will
miss some without anyone noticing. That one stays code: walk the chi router tree and each route's
middleware chain. It is also the cheapest thing in this document — days, no graph, no layout.

**The split: questions 1–4 to the skill, question 5 to code.**

---

## A flow is an entity, not a plan block

A traced flow is not a document the agent writes once into a plan. It is a thing that lives, gets
re-read, and goes out of date. That makes it a sibling of `plan`, not a part of one — the same
shape the Excalidraw note argued for designs.

What a flow carries:

- a **name** a human gave it (*bank payout*), because "the flow from `POST /v1/payouts/bank`" is
  not what anyone calls it;
- the **entry point** it starts from;
- the **commit** it was traced at;
- its **nodes**, each with a kind, a label, a citation and the symbol it sits in;
- its **edges**, including the async hops;
- what the trace **did not follow**.

It belongs to a project. Anchoring a *plan* onto a flow — *this change touches these three flows* —
is the `block_refs` thesis arriving from the other direction, and is not P1 work.

---

## Refresh: a flow knows when its code moved

**Requested by the owner, 2026-08-09.** A flow document is a claim about the code at an instant.
§15 names stale indexes as the historical killer of tools in this category, and a generated
document with no link back to the code is the worst version of that problem — it is confidently
wrong and nothing says so.

The product already solved this shape once. `Comment.Outdated()` marks a comment when the block
underneath it changed, derived on every read and never stored, and it deliberately claims only
that something moved rather than that the answer is now wrong. A flow node should behave the same
way against code instead of against blocks.

### The signal

The flow stores the commit it was traced at. On a refresh check:

```
git diff --name-only <traced_at>..HEAD
```

Any node whose cited file appears in that list is **suspect**. No indexer, no watcher, no hashing
scheme — git already records exactly what changed, and it is already on the machine where the code
lives.

### Anchoring, so the citation survives an edit

A raw `file:line` drifts the moment anything above it grows. The lesson is already written down in
TODO item 3 for comments: anchor on something stable and compute the display value at render time.

Here that means a node stores **`file` + the enclosing symbol** as its anchor, and `line` only as
what it shows the human. A hunk-level `git diff` then answers whether the change actually touched
that symbol's range, which is materially more precise than file granularity and still needs no
analysis of our own.

File granularity over-reports: a change anywhere in `accountstore.go` marks every node citing it.
Over-reporting is the safe direction. It says *look here* and never says *this is fine* when it is
not.

### The re-trace

Only suspect segments are re-traced. Everything untouched is **copied forward verbatim, never
regenerated.**

That rule is not an optimisation, it is what makes the whole idea work. A model re-tracing a whole
flow will phrase things differently on every run for reasons that have nothing to do with the
code, and a change list full of that noise is a change list nobody reads. Freezing the untouched
segments means every row in the diff corresponds to something that actually moved.

---

## Flow drift, which is the part nobody has

Once a flow can be re-traced against a later commit, diffing the two traces produces something
better than documentation: **a diff of behaviour.**

Rows that list well:

| Change | Why it matters |
|---|---|
| A guard was added or removed | `IdempotencyKey` disappearing from a payout route is an incident waiting |
| A sync DB write became an async enqueue | the failure semantics of the whole flow changed |
| A new branch appeared | one more path nobody documented |
| A branch disappeared | dead handling, or a silently dropped case |
| An external call was added | a new dependency in the critical path |
| A node's citation moved only | cosmetic, and should be foldable out of the list |

*"The bank payout flow lost its idempotency guard three commits ago"* is not documentation. §14
already reserves the words **drift reports** for P4, and this gives them a concrete meaning that
does not depend on the indexer existing.

It also closes a loop with the plan half. A plan says what should change; a flow diff says what
did. Comparing the two is the review loop reaching the code, and it is the first thing in this
document that no tool on the market does at all.

---

## What this is deliberately not

- **Not a general architecture map.** See the next section.
- **Not LLM-written prose.** CodeBoarding and DeepWiki generate a plausible narrative; the
  citation rule makes this generate a checkable claim instead.
- **Not a replacement for the plan.** A flow describes what the code does today. A plan describes
  what it should do next.

## The whole-codebase map: argued against

Asked directly and answered no, for four reasons.

1. **It is the thing that was already rejected.** *Too generic, too much text* describes a map of
   everything. Restyling it does not change what it draws.
2. **The graveyard.** Sourcetrail was open sourced and archived; CodeSee was funded and shut down.
   Both were exactly this. The pattern to suspect: the map gets opened during onboarding and never
   again.
3. **It is not legible at the size of `revo`.** 630 endpoints. There is no zoom level at which the
   drawing is both complete and useful.
4. **None of the five questions is global.** Every one starts somewhere specific.

Where a global view does earn its place, and neither is a canvas:

- **As a table** — the endpoint inventory, dead code, which flows exist. Read, sorted, filtered.
- **As a picker** — not a map you read, but how you choose where to start a trace. A search box
  and a list.

Later, with anchoring, a plan painted over the flows it touches. That is a highlighted subset, not
the map.

---

## UI references, and what each contributes

Supplied by the owner. The applications are unrelated to LightMap; only the visual grammar is
being borrowed.

- **n8n** — left-to-right layout, one icon per node kind, branches with labelled outputs
  (`true` / `false`), and attached or asynchronous work hanging below the main line.
- **The small node card** (Anthropic tool → Postgres query) — the anatomy of a single node:
  provider on top, **kind** in colour, name underneath. Three lines, never a paragraph.
- **Railway** — grouping segments into titled boxes on a canvas, with state legible without
  opening anything. Useful for separating what happens synchronously from what happens after, and
  for showing which segments are stale.

## Where it sits against idea.md

§6 already says *flows are paths from entry points* and §10 already reserves a map view, so this
does not contradict the design. Two things change:

- The headline artefact becomes **one traced flow**, with any whole-codebase view demoted to a way
  of picking a starting point.
- **Flows arrive without the indexer.** §14 sequences the map behind P1; a model-traced flow with
  citations does not need it, which moves most of this value far earlier than the roadmap assumes.

The endpoint inventory and flow drift have no home in `idea.md` today.

## Suggested order, given the design is settled and the build is not

Going all in on the design does not mean shipping it in one piece. Four steps, each demoable:

1. ~~**The endpoint table.**~~ **Built, 2026-08-09**, as `lightmap routes` on the `flow-view`
   branch. `go/parser` alone — no call graph, no SSA, no VTA, no layout engine, and no toolchain
   in the runtime image. Measured against `revo`: **630 endpoints**, 600 authenticated, **30
   open**, 403 with a permission check, 7 behind a condition.
2. ~~**The tracing skill.**~~ **Built, 2026-08-09**, as `skills/lightmap-flow`, along with a second
   scanner it leans on: `lightmap tasks` joins the two halves of a queue, which is the hop no call
   graph crosses. Running the skill against `revo` found its own first gap — see below.
3. ~~**The flow as an entity.**~~ **Built, 2026-08-09.** `create_flow` over MCP, stored with its
   nodes, edges, citations and commit, and drawn on its own canvas — nine kinds, one icon each,
   the queue hop dashed and detached, and the branch that stops set back from the spine.
4. **Refresh and drift.** Half built: `lightmap flow check` reports which nodes cite code that
   moved since the trace. Writing that back so the canvas shows it is the remaining piece.

## What running the skill against revo taught it

The trace of the bank payout was started by following the skill exactly, which is the only way to
find out where it is wrong.

**Step 1 held.** One command gave the entry, the five guards — `Authenticate`, `UserAccCtx`,
`RequireVerifiedKycOrKyb`, `RequireActiveAccount`, idempotency — and the handler expression, all
cited, with nothing read. The route is registered as `r.With(idempotent).Post(…)`, which a grep
would not have found at all.

**Step 2 had a hole.** The citation a route carries is where it is *registered*, not where the
handler is written, and the name it gives is an expression: `deps.PayoutHandler.CreateBankPayout`.
Grepping that method name in `revo` returns five functions — on the handler, the service, the
provider client, the portal handler and a DTO — and picking the wrong one sends the whole trace
down a parallel path that reads perfectly well. The skill now says so and gives the two-step
resolution: the deps struct names the type, the method lives on that type.

**Fixed in the tool, 2026-08-09.** The resolution is syntactic — the deps struct maps the field to
its type and the method is declared on that type — so `lightmap routes` now carries `HandlerAt`
beside the registration line. It resolves **629 of revo's 630 endpoints**, and step 2 stopped being
a search.

## What the first refresh check taught it

`lightmap flow check` runs on the dev machine, because that is where the repository is: the server
holds the flow and no code at all. It reads the flow over HTTP, asks git what moved since the
commit the trace carries, and prints the nodes that cite it.

**File granularity is not enough, and the first run proved it.** Against a trace stamped forty
commits back, every one of the seventeen nodes came back suspect — an answer that says re-trace
everything, which is no answer.

The fix was already in the model. Each node stores the symbol it sits in, and git names the
enclosing function in every hunk header, so a file that changed somewhere else leaves the node
alone. The same check then reports **9 of 17**. No parsing of our own, and it survives the line
numbers shifting, which the raw line never would.

## Open questions

- **Which branches become nodes?** A real handler holds dozens of `if`s. The proposal is that only
  branches changing the *class* of outcome qualify — success versus error, synchronous versus
  enqueued, provider A versus B — but that needs a rule precise enough for a skill to follow
  repeatably.
- **How is a suspect segment bounded?** Re-tracing "only what changed" requires knowing where a
  segment starts and ends. Node granularity is the obvious answer and may be too fine.
- **What happens when the entry point itself moves or is deleted?**
- **One canvas or several when a flow fans out** into many async paths.
- **Where does it render?** The cheap version is a Mermaid `diagram` block. The n8n look needs an
  interactive canvas, most likely React Flow with dagre or elk. These are very different amounts
  of work for related outcomes.
- **Does a flow need review?** It describes code rather than proposing a change, so the
  publish/approve lifecycle probably does not apply — but comments on a node might, and that is
  the same rail already built.
- **Who triggers a refresh?** A human opening a stale flow, a hook on commit, or a scheduled
  sweep. §15's freshness rule argues for the age being visible either way.
- **Does the endpoint table also drift?** Guards appearing and disappearing is the highest-value
  drift row in the list above, and it comes from the cheapest artefact.

## Appendix: what was measured, not assumed

- The real surface, scanned: 630 endpoints — 294 `GET`, 222 `POST`, 54 `DELETE`, 50 `PUT`,
  10 `PATCH` — of which 399 sit under `/api/v1/portal`, 107 under `/api/v1/admin` and 91 under
  `/api/v1/account`.
- **A grep undercounts it by nearly two thirds.** Searching for `r.Get(` and friends finds 234,
  because 392 routes are attached through `r.With(mw).Post(…)` and never appear that way. The
  argument for the tool, stated as a measurement rather than an opinion.
- The 107 admin routes carry no prefix in the file declaring them: `/api/v1/admin` exists only in
  an `app.Mount` in another function in another file, so resolving it is the difference between a
  correct inventory and one wrong about a sixth of the surface.
- The 30 open endpoints are login, nine provider callbacks, the reference tables, status, swagger
  and seven mock KYC routes behind a flag. Exactly one of the callbacks verifies a signature.
- Guard vocabulary in use includes `AuthMdw.Authenticate`, `IAMAuthMdw.Authenticate`,
  `AuthorizerMdw.RequirePermission`, `KycAuthorizer.RequireVerifiedKycOrKyb` and
  `IdempotencyMdw.IdempotencyKey`, alongside a family of `*Ctx` parameter middlewares.
- Async registration takes the form `mux.HandleFunc(task.TypeX, processor.HandleX)`, with the
  handler on a processor type; the enqueue side is elsewhere and unlinked by any call edge.
- Stores are reached through fields (`h.store`, `p.aStore`), so resolving which concrete type runs
  is an interface question wherever those fields are typed as interfaces.
