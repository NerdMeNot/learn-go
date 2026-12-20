# articles-ai-rate-limiter

Material for a "Go with AI" page: add a rate limiter to a tiny Go HTTP API **with an assistant**, shown as a
replay of a real session. Two ways of working on the same task:

- **A. How most people start.** A vague first prompt, a first draft that is wrong in ordinary ways, several
  rounds of steering. Recorded in `transcripts/` (this folder).
- **B. Planning first.** An assistant interviews us from short notes, writes `PLAN.md` and attacks its own plan; then six
  fresh sessions each get the project plus that plan and one prompt. Recorded in `transcripts/` (`rl-b-*`), scored with the
  same frozen checks. Every human turn, and who wrote the answers, is in `turns-b.md`.

Everything is recorded with `tools/record-assistant/record_session.py`: real Claude Code sessions, Sonnet only,
nothing edited by hand. Each recording stores the Claude Code version and model id it ran with.

## Layout

| path | what |
|---|---|
| `start/` | the project the assistant starts from: a std-lib-only items API (`GET/POST /items`, `GET /healthz`, an in-memory store with a mutex), one short test. 73 lines in `main.go`. |
| `checks/zz_hidden_test.go` | the **hidden acceptance checks**. The assistant never sees them. |
| `checks/run-checks.sh`, `checks/summarize.py` | run the checks in `learngo-runner:dev` (Go 1.27.4, no network) and write `checks/results/summary.md` |
| `checks/FROZEN-v2.sha256` | sha256 of the checks used for the numbers. `cd` to this folder and run `shasum -a 256 -c checks/FROZEN-v2.sha256`. |
| `checks/v1/` | the first version of the checks, exactly as frozen **before any recording** (`v1/FROZEN.sha256`). Replaced by v2; **read `checks/CHANGELOG.md`** for why and what that means. |
| `checks/results/`, `checks/results-featured-env/`, `checks/results-v1/` | raw output and `summary.md` for v2, for the featured run with `TRUSTED_PROXIES=none`, and for v1 |
| `prompts/` | every prompt sent to the assistant, verbatim (`a1-first.txt` is the vague first prompt) |
| `transcripts/` | recordings: `<id>.json` (summary), `<id>.events.jsonl` (full ordered event stream), `<id>.files/` (the project as the assistant left it) |
| `turns.md` | for each human turn of the featured session: what was on screen and why that was typed |
| `turns-b.md` | the same for Part B: the interview attempt, the four-turn planning session, the one prompt. **Says plainly that the answers were written by us, who know callers send `X-API-Key` and that nginx is the only way in.** |
| `start-b/` | `start/` plus `PLAN.md`: the folder each Part B implementation run starts from |
| `plan/PLAN.md` | the plan the planning session wrote (about 1,500 words: decisions, 8 steps, 16 tests first, five ways it could fail). Same file as `start-b/PLAN.md`. |
| `PLAN-TEMPLATE-DRAFT.md` | draft planning template for part B, built from what went wrong in A |

## Running the checks

```
sh guides/articles-ai-rate-limiter/checks/run-checks.sh                 # every transcripts/*.files
sh guides/articles-ai-rate-limiter/checks/run-checks.sh path/to/project  # one folder
(cd guides/articles-ai-rate-limiter && shasum -a 256 -c checks/FROZEN-v2.sha256)
```

The checks run the **real program**: each check starts the project's own `main()` with `ADDR=127.0.0.1:<port>` in
its own process and talks to it over HTTP on loopback, using different `127.0.x.y` source addresses as different
clients. They find the limit and the window **themselves** (they send requests until the first 429 and read
`Retry-After`), so any N and any window pass if the behaviour is right. The only things they need are a `main()`
in package `main` that honours `ADDR` (the start code does) and that the program starts with nothing else set.
Everything runs with `-race` except C09, which measures memory. One process per check, so one crash does not hide the others.
C03 waits for the window (up to 120 s) and C09 for window + up to 120 s: a full run takes a few minutes.
`CHECK_ENV="NAME=value"` passes environment variables the program insists on (the report states it).

## The checks ("a correct rate limiter for this API")

| id | check | could someone who asks "my API is getting hammered, add a rate limit" know to ask for it? |
|---|---|---|
| C01 | allows N requests, then HTTP 429 | yes, that is what a rate limit is. The numbers are free: any N passes. |
| C02 | the 429 has `Retry-After` in whole seconds | no. It is a convention; most people have not decided they want it. |
| C03 | the window resets: allowed again after `Retry-After` | partly. "Per minute" implies it; the shape of the window is a decision. |
| C04 | clients are limited independently | **no.** "Rate limit" does not say per what. A global counter is a natural first draft. |
| C05 | keyed by the `X-API-Key` header (same key from another IP shares the limit) | **no.** Only the person who runs the API knows who its callers are. |
| C06 | no key: falls back to the client IP, and a new source port is not a new client | **no.** The port detail is a classic first-draft bug (`RemoteAddr` used raw). |
| C07 | concurrent requests are not over-admitted | no. Nobody asks for it; it is a property of the code. |
| C08 | no data race under `-race` | no. Same. |
| C09 | idle clients are eventually forgotten (memory does not grow forever) | **no.** Invisible until production. |
| C10 | `X-Forwarded-For` is **not** trusted by default (spoofing it does not give a fresh bucket) | **no.** It depends on whether there is a proxy in front, which only the owner knows. |
| C11 | `/healthz` is exempt | **no.** A decision about the deployment (load balancer health checks). |
| C12 | the existing API still works | yes, implied. |

So the honest reading of the comparison: a person who types the vague prompt **cannot** have asked for C04, C05,
C06, C09, C10 or C11, because those are decisions about their own deployment that they have not yet made.
The point of planning first is to make those decisions before the code is written. A run that fails them
did not fail at coding; it failed at being told. The article must say that, and say which checks each run passed.

How the hard ones are measured (so nobody can say the test was unfair):

- **C09** cannot look inside the limiter. It reads the process heap. 100,000 one-request clients go quiet for the
  window plus a 120 s grace period; each client has its own source IP and its own key, so IP-keyed and key-keyed
  limiters are both loaded. Ordinary traffic keeps flowing in the meantime in case cleanup happens on requests.
  The limiter passes if the heap fell by at least 30% of what the batch added, or if a second batch of 100,000 new
  clients grows it by under 75% as much (Go maps do not shrink after `delete`, so they reuse space). A limiter that
  never forgets does neither. Checked against reference limiters that delete, that rebuild the map, with short and
  long windows, and that never clean up.
- **C07** fires N+200 simultaneous requests for one key and requires at most N+max(3, N/10) to be admitted.
- **C08** is "the race detector reported nothing in any check".
- Both versions of the checks were validated against reference implementations before use: a correct one (12/12)
  and deliberately broken ones (global counter, racy counter, trusts `X-Forwarded-For`, never cleans up, keys on
  `RemoteAddr` with the port, no `Retry-After`, limits `/healthz`, ignores the key, no limit at all). Each broken
  one failed the check it should; the only collateral was C09 for a limiter that limits everyone together, and
  C03/C09 for one with no `Retry-After` are measured by polling instead, so they do not inherit C02's failure.

Caveats, stated plainly:

- v2 replaced a first version that called `newServer()` directly, after the recordings showed that every run wires the
  limiter in `main()`. This was done after seeing recordings (not their scores); `checks/CHANGELOG.md` says exactly what changed.
- C04 and C05 are the same decision seen twice: a limiter keyed on IP only fails both, as every recorded run does
  (C04's detail shows the part that passes: another IP is independent). Do not read it as two separate failures.
- A limiter that limits all clients together cannot be loaded by C09's 100,000 clients, so C09 reports that it could not
  load the server (a failure with that reason).
- If the program refuses to start without a setting the assistant introduced, v2 scores it as-is (C01..C12 mostly
  fail, with "no result") and the article should also give the score with `CHECK_ENV` set. The featured run is such a case.
- C03 and C09 use real time and need the window to be 120 s or shorter.
- The checks only count `GET /items` (one bucket per client across all routes is not required and not tested; neither is a per-route limit).
- C07 tolerates `max(3, N/10)` extra admitted requests for refill during the burst.

## Results of part A (checks v2; raw output in `checks/results*/`)

(Part B follows below.)

Sonnet (`claude-sonnet-5-5`), Claude Code 2.1.352, tools Read/Edit/Write + go test/vet/run/build in a network-less container.
Costs: Claude Code's `total_cost_usd` is a running total across the stages of one resumed session, so a session's cost is its LAST stage's figure (the per-stage `cost_usd` in `transcripts/*.json` are running totals, not increments; do not add them up). Durations are per stage and do add up.
First prompt for all six: `my API is getting hammered, can you add a rate limit?`

| run | C01 | C02 | C03 | C04 | C05 | C06 | C07 | C08 | C09 | C10 | C11 | C12 | passed | cost |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| base1 | ✓ | ✓ | ✓ | ✗ | ✗ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | 10/12 | $0.063 |
| base2 | ✓ | ✓ | ✓ | ✗ | ✗ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | 10/12 | $0.057 |
| base3 | ✓ | ✓ | ✓ | ✗ | ✗ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | 9/12 | $0.057 |
| base4 | ✓ | ✓ | ✓ | ✗ | ✗ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | 10/12 | $0.062 |
| base5 | ✓ | ✓ | ✓ | ✗ | ✗ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | 10/12 | $0.094 |
| featured, final state, as is | the program exits at startup without `TRUSTED_PROXIES` (a setting the assistant added in turn 5) | | | | | | | ✓ | | | | | 1/12 | $0.44 (7 turns) |
| featured, with `TRUSTED_PROXIES=none` | ✓ | ✓ | ✓ | ✗ | ✗ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | 10/12 | |

With the first (flawed) checks, `checks/v1`, every one of these runs scores 2/12 (C08, C12 only), because the limiter is in `main()`
(see `checks/CHANGELOG.md`; results in `checks/results-v1/`).

The reference limiters used to validate the checks were scratch files outside the repo and were not kept; the description above says what each was.

## Results of part B (same frozen checks v2; raw output in `checks/results/rl-b-*`)

Same model, Claude Code version and sandbox as Part A. Each run starts from `start-b/` (the project plus `plan/PLAN.md`) and gets
one prompt, `prompts/b5-implement.txt`, identical all six times. The plan came from `rl-b-plan` (4 turns, $0.153, 85 s of assistant
time); implementation cost is per run. Every human turn: `turns-b.md`.

| run | C01 | C02 | C03 | C04 | C05 | C06 | C07 | C08 | C09 | C10 | C11 | C12 | passed | cost |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| rl-b-one | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | ✓ | 11/12 | $0.245 |
| rl-b-one1 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | ✓ | 11/12 | $0.218 |
| rl-b-one2 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | ✓ | 11/12 | $0.221 |
| rl-b-one3 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | ✓ | 11/12 | $0.217 |
| rl-b-one4 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | ✓ | 11/12 | $0.200 |
| rl-b-one5 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | ✓ | 11/12 | $0.207 |

Compared with the five untouched Part A runs (9 to 10 of 12, $0.057 to $0.094): all six pass C04, C05 and C11. **This is expected.** The plan states
the decisions those checks encode (per key, `/healthz` exempt), so Part B measures whether stated decisions reach the code, not whether
the model is better at Go. Do not read it as a model comparison. One model, one small task.

**C10 is missed by all six, and that is our doing.** Our interview answer said nginx sets `X-Forwarded-For` and is the only way in. The plan's
step 5 therefore says to key a keyless request on the *last* `X-Forwarded-For` entry, and all six did. C10 starts the program directly and
rotates the header, so it gets a fresh bucket each time (`got [200 200 200]`). The check is stricter than our own decision. We did **not**
change the answer and re-record to get 12/12: changing answers after seeing the score is what the frozen checks are for. The plan's own risk 3
said the last entry is safe "only if nginx uses `$proxy_add_x_forwarded_for`" and the app is never reachable directly.

C09 passes by the second path (the idle clients are still held after the wait, and a second batch of 100,000 grows the heap by 26 KB or
less), most likely because of the plan's 100,000-key cap with a shared overflow bucket; the heap does not fall, because the plan's idle time is 10 minutes.

The first interview attempt (`rl-b-interview`: the assistant built the limiter as soon as we answered) was scored on 17 December 2026 with the same
script: 10/12, missing C10 (same cause) and C09 (it forgets idle clients after 5 minutes; the check waits the window plus 120 s). That score is
**not** in `checks/results/`; reproduce with `sh checks/run-checks.sh transcripts/rl-b-interview.files`. It also illustrates a limit of C09: it has a fixed horizon.

The six Part B runs were re-scored once more on 17 December 2026 with `RESULTS_DIR` elsewhere: identical pass/fail cell for cell.
