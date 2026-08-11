# Security

## LightMap has no authentication, on purpose

There is one identity — a single `Guest` user created on first request. No sign-in, no session,
no token, no second user. This is a design decision, not a gap waiting to be filled: LightMap is
a single-user tool meant to run on the machine of the person using it, and the identity exists
only so a plan records who wrote it.

**Anything that can reach the port can read and write every plan, flow and comment, and can
delete an archived plan.** Bind it to loopback:

```
-p 127.0.0.1:8080:8080
```

The shipped `docker-compose.yml` and the `docker run` line in the README already do. Putting
LightMap on a network, behind a tunnel, or on `0.0.0.0` makes it readable and writable by
whoever finds it. If you need more than one person on it, that is the multi-identity design
deferred in [idea.md](idea.md) §11 and it does not exist yet.

Reports that amount to "there is no authentication" are already answered by this page.

## What the tool does with your code

`lightmap routes`, `lightmap tasks` and `lightmap flow check` run on your machine and read your
source with `go/parser`. The server never receives code — a flow carries file paths, line
numbers and symbol names, never bodies. Zero code egress is a requirement of the design, not a
setting.

Plans and flows are stored in one SQLite file on the `/data` volume. Anyone with that file has
everything.

## Reporting something

For anything other than the above, open a
[security advisory](https://github.com/jorgelhd94/lightmap/security/advisories/new) rather than a
public issue, and give it a few days before disclosing.

Useful to include: the version (`lightmap version`), whether you are on the image or a source
build, and the smallest request or plan payload that reproduces it.
