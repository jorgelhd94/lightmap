# Contributing

Issues and pull requests are welcome. This is a small, opinionated tool, so a short read first
will save you rework.

## Before you build something

[CLAUDE.md](CLAUDE.md) is the record of decisions that are **closed** and, more usefully, of why
they are closed — most of them because the obvious alternative was tried and produced a specific
bug. [idea.md](idea.md) is the scope and architecture; its §16 supersedes §7–§10 wherever they
disagree.

A change that reopens a closed decision is fine to propose. It needs to answer the reason
recorded there rather than restate the preference — "the brief counts, it does not repeat" is a
rule with a bug behind it, not a taste.

For anything non-trivial, open an issue before writing the code.

## The shape of the codebase

Go is an onion: dependencies point inward, always.

```
cmd/lightmap       composition root — the only place that picks implementations
internal/domain    the model: plans, blocks, flows, lifecycles. No SQL, no HTTP, no MCP
internal/app       use cases, and the ports they declare themselves
internal/infra     SQLite, scanners, clock, ids
internal/delivery  chi REST and the MCP tool surface — two adapters, one set of use cases
web                React + TypeScript + Vite + Tailwind, embedded through embed.FS
```

The interface belongs to the consumer: `PlanRepository` is declared in the use-case package and
implemented by the SQLite one, never the other way round. MCP and REST must not each hold their
own copy of a rule.

## Conventions that are not negotiable

- **English everywhere** in the repository — identifiers, comments, commits, docs, UI copy. The
  one exception is plan and flow *content*, which is user data in the reviewer's language.
- **TypeScript** under `strict`, **pnpm** only. A `package-lock.json` is a bug.
- **Componentize on the first pass.** One renderer per block type, one component per concern.
- **Style against the tokens** in `web/src/index.css`, never raw hex or Tailwind's default
  palette. Per-status, per-tone, per-kind presentation is centralised in `web/src/lib/`.
- **Comments are one line**, and only for what the code cannot say — a protocol constraint, a
  deliberate deviation, a gotcha someone would otherwise "fix" back. Rationale goes in the commit
  message or in `CLAUDE.md`.
- **Prefer a proven library** over writing it yourself. Custom code is for what is specific to
  LightMap: the plan schema, the MCP surface, the trace model.

## Changing the schema

Somebody is running the previous image with their plans in it, so a schema change is the one
edit that can destroy work that is not yours.

- **Additive only, by default.** `schema.sql` is `CREATE TABLE IF NOT EXISTS` throughout and runs
  on every start; a new column goes in the `columns` table inside `migrate` and is applied by the
  idempotent `addColumn`. Both are safe to run against a database that already has them.
- **Raise `schemaVersion` in the same commit.** It is stamped onto `PRAGMA user_version`, and it
  is what makes an older binary refuse a database written by a newer one instead of writing rows
  it can no longer read back. An upgrade copies the database to `<db>.v<n>.bak` first.
- **Anything that is not additive needs more than this.** Renaming a column, changing a type or
  adding a constraint means SQLite's create-copy-drop-rename, and writing that inline next to the
  `ALTER`s is how data gets lost. Open an issue first.
- **Never add a `NOT NULL` column without a default.** SQLite refuses it on a table with rows, so
  it fails at startup for everyone who already has data and for nobody who is testing it fresh.
- Queries name their columns; there is no `SELECT *` anywhere, and adding one would make every
  future column a breaking change.

## Tests

Demo before coverage, TDD where it pays. The domain and use-case layers carry real risk and are
cheap to test — write the failing test first there. Do not test getters, plain struct mapping or
thin adapters. `go test ./...` and `pnpm test` must be green.

```bash
go vet ./... && go test ./...
cd web && pnpm exec tsc --noEmit && pnpm test
```

The UI build must run before `go build`: `internal/ui/dist` is embedded at compile time.
