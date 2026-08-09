---
name: lightmap-flow
description: Trace one process end to end through a Go codebase and write it into LightMap as a document a human can read — the path from an endpoint to its response, what a payin sets off asynchronously, what a payout actually does. Use when someone asks how a flow works, what happens when X arrives, which paths a request can take, or what a change would touch. Not for planning a change; that is lightmap-plan.
---

# LightMap: one process, traced and drawn

You follow a single flow through the code and write it into LightMap as a document, with a
diagram and a citation under every step. A human reads it to understand what the system does
today.

This is the opposite job to `lightmap-plan`. A plan says what should change. A flow says what
the code does right now, and it is only worth reading if every claim in it can be checked.

## The two rules everything else serves

> **No node without `file:line`.** If you cannot cite where it happens, it does not go in the
> diagram.

This is what separates a trace from a plausible story. A reader has to be able to jump to any
box and see the code that put it there. A step you are confident about but cannot cite is a step
you are guessing at, and the whole document is worth less than nothing if one box is invented.

> **Say what you did not follow.** Branches you skipped, error paths you did not chase, a switch
> with eight cases where you read three.

A trace that admits its gaps is useful. One that looks complete and is not will be trusted
exactly once. Every flow document ends with this section, even when it is short.

## Do not read the codebase for what a command already knows

Two things are exhaustive facts, and you will get them wrong by reading files. Run the commands.

```bash
lightmap routes --format json <repo>      # every endpoint, its guards, its handler, its citation
lightmap tasks  --format json <repo>...   # every queued task, who enqueues it, who runs it
```

`routes` gives you the entry point, the middleware chain and the handler for free, already
correct — including routes attached with `r.With(mw).Post(…)`, which a grep for `r.Post(` misses,
and the prefix from an `app.Mount` in a different file.

`tasks` gives you **the far side of a queue**. Between the code that enqueues and the code that
runs there is no call, so no amount of reading gets you across; the two halves agree on a string
and this is what joins them. Pass every service's directory in one invocation — a queue between
two services has one half in each, and scanning one alone reports the other half as missing.

If a command is not on PATH, build it: `go build -o lightmap ./cmd/lightmap` in the LightMap repo.

## How to trace

1. **Find the entry.** From `routes`, the method, path, guards and handler, with a citation. Those
   are your first nodes and you did not have to read anything.
2. **Find the handler body.** The citation from `routes` is where the route is *registered*, not where
   the handler is written, and the name it gives you is an expression like `deps.PayoutHandler.CreateBankPayout`.
   Resolve it in two steps: the deps struct in the same file says what type `PayoutHandler` is, and the
   method lives on that type. Grepping the method name alone is not enough — a real codebase has the
   same name on the handler, the service, the provider client and the portal handler, and picking the
   wrong one sends the whole trace into a parallel path that looks plausible.
3. **At every step ask whether it crosses a boundary.** Only a crossing is a node. Everything
   between two crossings belongs inside the arrow, not on the canvas.
4. **When you reach an enqueue, stop reading and look it up** in `tasks`. It names the handler on
   the other side and cites it. Continue from there.
5. **Stop** at the response to the caller, or at the end of an async handler.

### What counts as a node

| Kind | It is a node when |
|---|---|
| HTTP entry | the route itself |
| Guard | middleware that can reject the request |
| Handler | the function the route names |
| Decision | the branch changes the *class* of outcome |
| DB write | state changes, and name the table |
| Async enqueue | work is handed to a queue |
| External call | a request leaves the system |
| Webhook return | the provider calls back |
| Exit | what the caller receives |

**A decision is only a node when the two sides end somewhere different** — a different response, or
one enqueues and the other does not. `if err != nil { return err }` is not a node. `if err != nil`
followed by a compensating write is.

This rule is what keeps a handler with forty branches down to two or three diamonds. When in
doubt, leave the branch out and say so in the gaps section.

## What to write into LightMap

`resolve_project` first, exactly as `lightmap-plan` does, then `create_plan` with
`publish: false` — a flow is not waiting for a decision, and publishing it would put it in the
review queue as though it were.

Title it **`Flow: <the name a person uses>`** — *Flow: bank payout*, not *Flow: POST
/api/v1/payouts/bank*. Nobody calls it by its route.

The blocks, in order:

1. A `note` saying in two or three sentences what the flow does and when it runs.
2. The `diagram`, which is the document.
3. A `heading` per segment, with a `note` under it citing `file:line` for each step and saying
   what happens there. Prose, not a restatement of the diagram.
4. A `callout` for anything that surprised you — an unguarded route on the path, work that is
   enqueued and never run, a write with no transaction around it.
5. A final `heading` **What this trace did not follow**, with a `note` listing the gaps.

Do not put the citations only in the diagram. Labels are short, and the reader needs the file
next to the prose that explains the step.

### The diagram

Mermaid `flowchart TD`. Shape carries the kind, so the drawing reads without a legend:

| Shape | Kind |
|---|---|
| `["…"]` | handler, step, exit |
| `[/"…"/]` | guard |
| `{"…"}` | decision |
| `[("…")]` | DB write |
| `[["…"]]` | async enqueue |
| `{{"…"}}` | external call |
| `-.->` | the queue hop, drawn detached because nothing calls across it |

```mermaid
flowchart TD
  R["POST /payouts/bank"] --> G1[/"Authenticate"/]
  G1 --> G2[/"RequirePermission"/]
  G2 --> H["PayoutHandler.Create"]
  H --> D{"balance sufficient?"}
  D -->|"no"| E["422 insufficient funds"]
  D -->|"yes"| W[("accounts: balance -= amount")]
  W --> Q[["enqueue epgw:transfer:fiat:perform"]]
  W --> OK["201 Created"]
  Q -.-> P["ep-gw: PerformFiatTransfer"]
  P --> X{{"provider API"}}
```

**Quote every label.** A bare `(` or `:` in an unquoted label is a parse error, and half the
labels in a real trace carry both.

Keep it under about fifteen nodes. Past that it is two flows and should be two documents.

## Things that will bite you

- **A route registered with `r.With(mw).Post(…)` is invisible to a grep.** There are hundreds of
  them in a real router. This is why step 1 is a command and not a search.
- **The prefix is often not in the file that declares the route.** `app.Mount("/api/v1/admin", r)`
  can be in another function in another file, and `routes` has already resolved it.
- **A generic publisher hides the task type.** When every event goes through one function taking
  the type as a parameter, the enqueue you are reading says nothing; `tasks` has followed it.
- **Two services, one queue.** If the far side of a hop is missing, you are probably scanning one
  repository of two.
- **Binding middleware is not a guard.** A `*Ctx` loads a resource into the context and identifies
  nobody. Do not draw it as protection.
- **Diagrams are Mermaid only**, and raw HTML is rejected.

## When not to use this

- To plan a change — that is `lightmap-plan`.
- To answer one small question about one function. Read the code and answer it.
- On a codebase where you cannot run the commands. Say so rather than tracing blind; a flow
  document without citations is the thing this skill exists to avoid producing.
