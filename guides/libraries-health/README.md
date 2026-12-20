# libraries-health

The health table every Libraries page shows: one program, `health/main.go`, run by each
category's own guide with that category's modules. Category pages do not copy the program
and do not write their own checks.

For each module path it prints:

| Column | Source | Notes |
| --- | --- | --- |
| USED | the argument | only when some argument is `module@version` (the version the page pins) |
| NEWEST, RELEASED | `proxy.golang.org/<module>/@latest` | the newest release and the day it was published |
| LICENCE | `api.deps.dev/v3/systems/go/packages/<module>/versions/<v>` | SPDX ids, as deps.dev reads them |
| ADVISORIES | the same deps.dev response | known advisories of USED (or of NEWEST when no version is given) |
| SCORECARD | `api.deps.dev/v3/projects/<repo>` | the OpenSSF Scorecard overall score; `n/a` off GitHub/GitLab |
| REPOSITORY | deps.dev's SOURCE_REPO relation | e.g. `github.com/go-chi/chi`, `go.googlesource.com/sync` |
| ARCHIVED, LAST PUSH | `api.github.com/repos/<owner>/<repo>` | one request per repository; `n/a` off GitHub |

Below the table it lists notes: a newer major version (it probes `<module>/vN+1/@latest`),
the page's version behind the newest, a deprecation, each advisory, an archived repository.
Anything a service does not answer is printed as `unknown`, never guessed. GitHub allows 60
requests an hour without a token; once it refuses, the program stops asking and says so in a
note. If `GITHUB_TOKEN` is set in the environment it is sent (the runner does not set one).

`-strict` makes the program exit 1 when a module is deprecated, its repository is archived,
or the version in use has an advisory. The extract treats that as a problem, so the weekly
Freshness run fails loudly instead of a page quietly recommending a dead or vulnerable
module.

## Adding the table to a category page

In the category's `guides/libraries-<category>/guide.yaml`, add a session that runs this
program through `overlay:` (paths in `overlay` are relative to the category's folder, so
`../libraries-health/...` reaches this one). `dir: empty` names no folder, so the session
starts empty and gets exactly these two files:

```yaml
  health:
    dir: empty
    overlay:
      go.mod: ../libraries-health/health/go.mod
      main.go: ../libraries-health/health/main.go
    steps:
      - cmd: go run . -strict github.com/go-chi/chi/v5@v5.5.0 github.com/gin-gonic/gin@v1.12.0
        show: "$ go run ./health -strict github.com/go-chi/chi/v5@v5.5.0 github.com/gin-gonic/gin@v1.12.0"
        varies: true
```

- List the modules the page shows, in the order the page discusses them, each with the
  version the page pins (`module@version`), so the table shows when a page falls behind.
- Use `-strict`. A module the page names only to warn against (a deprecated or archived one)
  goes in a second session without `-strict`, so it does not fail the run.
- Keep `varies: true`: versions, dates and scores change. The table prints the day it was
  checked on its first line; Freshness re-runs it weekly, keeps the committed table when it
  still passes, and fails when `-strict` finds something.
- `show:` is there because the reader does not have the program in their own folder; it
  names `./health` the way the index page links it.

In the page:

```mdx
import { Session } from '../../../components/guide'

<Session guide="libraries-web" run="health" />
```

Quote numbers from the table in prose only with the date the table shows, and end the page
with a "How this page was checked" note that gives that date.

## Changing the program

`health/` is standard library only (no `go.sum`). A change to `main.go` changes the cache key
of every category's health session, so the next extract re-runs them all: run
`bun run extract` (not `--only`) after changing it, and check every page's table still reads
well. Keep the output stable: rows in argument order, dates as `YYYY-MM-DD`, no timings.
