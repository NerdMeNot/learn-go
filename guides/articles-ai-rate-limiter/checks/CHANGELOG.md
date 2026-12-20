# Changes to the hidden checks

## v1 (frozen first, before any recording)

`v1/` holds the files exactly as frozen (`v1/FROZEN.sha256` verifies them). v1 drove the project through
`newServer()` in-process.

## v2 (the checks used for the numbers in the article)

v2 was written **after the first recordings existed**, and the reason is stated here so nobody has to wonder:

- The first recorded run (`rl-a-featured`, stage 1) and all five baseline runs put the limiter in `main()`
  (`rl.middleware(newServer(), "/healthz")`), not inside `newServer()`. v1 called `newServer()` directly, so it
  would have seen **no limiter at all** in every one of them and scored them 0 for a reason that has nothing to do
  with whether the program rate-limits. That is a flaw in the harness, not in the runs.
- v2 therefore runs the real program: each check starts the project's own `main()` (with `ADDR=127.0.0.1:<free port>`)
  in its own process and talks to it over HTTP on the loopback interface, with different `127.0.x.y` source
  addresses standing for different clients. It no longer matters where the limiter is wired in.
- Nothing about what a correct limiter does was changed: same twelve checks, same pass conditions, same
  reference-implementation validation (a correct limiter passes 12/12 and each deliberately broken one fails
  the check it should). Two measurement details differ because of HTTP: C07 tolerates `max(3, N/10)` extra
  admitted requests for refill during the burst (v1 tolerated 1), and C09 is built without `-race` so the
  100,000-client load is fast enough that a limiter with a short window is not forgetting clients while they are
  still being added (and says so in its output when it had to allow for that).
- No v2 detail was tuned against any recording's result. The v1 results for the recordings are kept next to the
  v2 results (`results-v1/`) so the effect can be seen.
- v2 needs the program to start with only `ADDR` set. A run whose program refuses to start without an
  environment variable it introduced (the featured session does, after turn 5) is scored twice: as is, and with
  `CHECK_ENV="TRUSTED_PROXIES=none"`. The summary says which.
