# Skills

Agent-side instructions that live here but run **in the project being worked on**, not in
this one. LightMap is the server; the skill is what teaches an agent in some other
repository to use it.

## lightmap-plan

Teaches an agent to write a plan into LightMap, hand it over, act on the review feedback and
wait for approval before writing code.

### Install

Copy the directory to wherever the agent will look for it:

```bash
# Available in every project on this machine
cp -r skills/lightmap-plan ~/.claude/skills/

# Or scoped to one repository, and committed with it so the team shares it
cp -r skills/lightmap-plan /path/to/your-project/.claude/skills/
```

### Connect the agent to the server

There are no credentials. Registering it at user scope covers every project on the
machine, so there is nothing to add per repository:

```bash
claude mcp add --scope user --transport http lightmap http://localhost:8080/mcp
```

That is only safe because the port is bound to loopback in `docker-compose.yml`.
Anything that can reach it can read and write plans.

### Register the source first

Plans hang off a source, and nothing discovers one until the indexer lands:

```bash
lightmap source add --name your-repo
```

The agent finds it with `resolve_project`, and asks you when it cannot tell; you do not need to hand it the id.
