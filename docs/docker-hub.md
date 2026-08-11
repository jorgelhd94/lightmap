# LightMap

Reviewable plans and readable code flows for AI agents, over MCP.

An agent writes a plan; a human reads it as a document of typed blocks, comments on the exact
block that is wrong, and approves. An agent traces a process; a human reads it as a diagram whose
every box cites the file and line it came from.

Source, docs and issues: **https://github.com/jorgelhd94/lightmap**

## Run it

```bash
docker run -d --name lightmap \
  -p 127.0.0.1:8080:8080 \
  -v lightmap-data:/data \
  jorgelhd94/lightmap:latest
```

Then open http://localhost:8080 and register the MCP server with your agent:

```bash
claude mcp add --scope user --transport http lightmap http://localhost:8080/mcp
```

## Read this before you expose the port

**There is no authentication anywhere.** LightMap is a single-user tool meant to run on the
machine of the person using it: every action belongs to one `Guest`, there is no sign-in and no
token. The `127.0.0.1` in the port mapping above is not a suggestion — anything that reaches
this port can read and write every plan.

## Tags

| Tag | What it is |
|---|---|
| `latest` | The newest release |
| `0.1.0` | An exact version |
| `0.1` | The newest patch of that minor |

Platforms: `linux/amd64`, `linux/arm64`.

## Configuration

| Variable | Default | Meaning |
|---|---|---|
| `LIGHTMAP_PORT` | `8080` | Listen port |
| `LIGHTMAP_DB` | `/data/lightmap.db` | SQLite file |
| `LIGHTMAP_BASE_URL` | `http://localhost:8080` | Used for the plan links handed to the agent |

State is one SQLite file on the `/data` volume. A backup is a copy of the volume.

## Look around first

```bash
docker exec lightmap lightmap seed
```

A demo project and four plans, one of them in Spanish. For real use skip it and create your own
project instead, or the demo plans sit in the queue next to yours:

```bash
docker exec lightmap lightmap project add --name your-repo --repo git@github.com:you/your-repo.git
```

MIT licensed.
