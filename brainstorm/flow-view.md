# The flow view: documenting one process visually

**Date:** 2026-08-09
**Status:** exploration, being enriched. No decision taken, nothing written into `idea.md`, no code.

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
draws as roughly a dozen nodes. It is derived by analysis, so no prose is generated and nothing
needs to be trusted.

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

## UI references, and what each contributes

Supplied by the owner. The applications are unrelated to LightMap; only the visual grammar is
being borrowed.

- **n8n** — left-to-right layout, one icon per node kind, branches with labelled outputs
  (`true` / `false`), and attached or asynchronous work hanging below the main line.
- **The small node card** (Anthropic tool → Postgres query) — the anatomy of a single node:
  provider on top, **kind** in colour, name underneath. Three lines, never a paragraph.
- **Railway** — grouping segments into titled boxes on a canvas, with state legible without
  opening anything. Useful for separating what happens synchronously from what happens after.

## What this is deliberately not

- **Not a general architecture map.** The unit is one flow, chosen by the reader.
- **Not LLM-written prose.** CodeBoarding and DeepWiki generate a plausible narrative; this
  generates a claim that can be checked. Prose is what the owner rejected, and non-determinism is
  what `idea.md` §1 rejected.
- **Not a replacement for the plan.** A flow describes what the code does today. A plan describes
  what it should do next.

## Where it sits against idea.md

§6 already says *flows are paths from entry points* and §10 already reserves a map view, so this
does not contradict the design. What it changes is the emphasis: the map was framed as a
navigable graph of the whole codebase, and this reframes the headline artefact as **one traced
flow**, with the whole-codebase view demoted to a way of picking a starting point.

The endpoint inventory has no home in `idea.md` at all today.

## What is cheapest, and it is not the graph

Measured on `revo` while this was being discussed: **234 endpoints** across four route files, with
a guard vocabulary of at least `AuthMdw.Authenticate`, `IAMAuthMdw.Authenticate`,
`AuthorizerMdw.RequirePermission`, `KycAuthorizer.RequireVerifiedKycOrKyb` and
`IdempotencyMdw.IdempotencyKey`, plus a family of `*Ctx` parameter middlewares.

Question 5 is answered by walking the chi router tree and each route's middleware chain. No call
graph, no SSA, no VTA, no layout engine. Days rather than weeks, and the resulting table is likely
to be uncomfortable in a useful way.

The flow view comes after, and carries the real work: boundaries, branches and the async hop.

## Open questions

- **Does this need the full indexer at all?** Four of the five questions may fall out of a narrow
  analysis — router tree, asynq registry, store calls — without SSA or VTA. If so, the flow view
  ships far earlier than P1, and VTA stays reserved for impact and dead code. This is the question
  with the most leverage and it is unanswered.
- **Which branches become nodes?** A real handler holds dozens of `if`s. The proposal is that only
  branches changing the *class* of outcome qualify — success versus error, synchronous versus
  enqueued, provider A versus B — but that needs a rule precise enough to implement.
- **Is a flow derived or named?** Deriving it on every read follows the standing rule. A *named*
  flow ("bank payout") with a human label is stored configuration, closer to the entry-point
  patterns already planned for `lightmap.yaml`.
- **One canvas or several when a flow fans out** into many async paths.
- **Where does it render?** The cheap version emits a Mermaid `diagram` block into a plan and
  costs almost nothing. The expensive version is an interactive canvas in the UI, which is where
  the n8n look actually lives. These are very different amounts of work for related outcomes.
- **Which library**, if it is a canvas. React Flow is the obvious candidate for this look, with
  dagre or elk for layout.
- **How is staleness shown?** A drawn flow is a claim about the code at an instant, and §15 names
  stale indexes as the historical killer of tools in this category.
- **Does a flow belong to a project, to a plan, or to neither?** Anchoring a plan onto a flow is
  the `block_refs` thesis arriving from the other direction.

## Appendix: what was measured, not assumed

- Route verbs in `infrastructure/server/routes/`: 112 `Get`, 86 `Post`, 18 `Put`, 16 `Delete`,
  2 `Patch` — 234 total, in `account.go`, `admin.go`, `portal.go` and `public.go`.
- Async registration takes the form `mux.HandleFunc(task.TypeX, processor.HandleX)`, with the
  handler on a processor type; the enqueue side is elsewhere and unlinked by any call edge.
- Stores are reached through fields (`h.store`, `p.aStore`), so resolving which concrete type runs
  is an interface question wherever those fields are typed as interfaces.
