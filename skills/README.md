# Skills

Agent-side instructions that live here but run **in the project being worked on**, not in
this one. lighten is the server; the skill is what teaches an agent in some other
repository to use it.

## lighten-plan

Teaches an agent to write a plan into lighten, hand it over, act on the review feedback and
wait for approval before writing code.

### Install

Copy the directory to wherever the agent will look for it:

```bash
# Available in every project on this machine
cp -r skills/lighten-plan ~/.claude/skills/

# Or scoped to one repository, and committed with it so the team shares it
cp -r skills/lighten-plan /path/to/your-project/.claude/skills/
```

### Connect the agent to the server

On your own machine, `docker-compose.yml` binds the port to loopback and sets
`LIGHTEN_MCP_OPEN=true`, so one command covers every project and there is no token to
manage:

```bash
claude mcp add --scope user --transport http lighten http://localhost:8080/mcp
```

For anything shared, issue a token per person rather than one for everyone — the plan
records who created it:

```bash
lighten token --login <github-login> --scope mcp --label "claude code"
```

Then, in the project the agent works in, `.mcp.json`:

```json
{
  "mcpServers": {
    "lighten": {
      "type": "http",
      "url": "http://localhost:8080/mcp",
      "headers": { "Authorization": "Bearer ${LIGHTEN_TOKEN}" }
    }
  }
}
```

Put the token in the environment rather than in the file — `.mcp.json` is usually
committed, and a token in git history is a token you have to rotate.

### Register the source first

Plans hang off a source, and nothing discovers one until the indexer lands:

```bash
lighten source add --name your-repo
```

The agent finds it with `list_sources`; you do not need to hand it the id.
