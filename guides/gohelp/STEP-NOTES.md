# STEP-NOTES: what building gohelp showed about the existing pages

For whoever edits the pages. Sorted by how much it matters. "Confirmed" means the gohelp code, run offline against
fakeclaude (or against the real corpus and the real MiniLM weights), reproduced the claim. "Different" means the page and
this code disagree and the page may want a sentence. "Unverified" means nothing here could check it, and the page should
not be read as having been checked by this project.

## Nothing was run against the real services

No key was used anywhere (hard rule), so none of the following has met the real Anthropic API, Voyage, LiveKit or Claude
Code. fakeclaude is written from the documentation (read 2026-12-18) and from what the existing pages' stubs do. Where
this matters, the claim below says so.

* **The wire format of the real API is unverified.** SSE event order, `message_delta` carrying *cumulative* usage that
  replaces the `message_start` placeholder, `input_json_delta` fragments, the error shapes, `retry-after` /
  `x-should-retry` headers, `request-id`, the `enforced_spend_limit_reached` error code, `anthropic-version: 2026-10-21`
  and "`temperature`, `top_p`, `top_k` are removed in that version and answer 400" are all as the docs say, and
  fakeclaude enforces them, which proves the client sends nothing the docs forbid, not that the live API agrees.
* **fakeclaude's token counts are made up** (about bytes / 4). Every `$0.00xx` in the transcripts is arithmetic on those.
  The *prices* were checked against the docs pricing page on 2026-12-18 (Sonnet 5.5 $2 in / $2.50 5-minute cache write /
  $0.10 cache read / $10 out per million; Opus 5.5 $4/$5/$0.20/$20; Haiku 5.5 $0.10/$0.125/$0.01/$0.50, and $0.50/$0.625/$0.05/$2.50
  above 100k prompt tokens); the first-call page's `cost` lab uses the same Sonnet numbers.
* **fakeclaude refuses an early retry** (`enforce`) when a rate-limit says `retry-after: N`, as the first-call page's stub
  does for `429:N!`. Whether the real API refuses requests that come back too early (as opposed to answering 429
  again) is not something this checked, and the code does not depend on it: it only waits at least as long as asked.
* **Nobody checked that a real model would behave like the scripts.** `scenarios/fix-blog.json` is a script; it shows
  that the loop, the confirmation, the tools and `os.Root` do what the pages say with a model that behaves, not that
  a model behaves. In particular the "model edits the test to make it pass" scenario (`cheat-denied`) is a script of the
  failure the coding-agent article describes, not an observation of it.

## `ai-first-call` (and the shared client)

* **Confirmed:** a total `http.Client.Timeout` is the wrong tool for a stream and the phase clocks work. The client in
  `step1/internal/claude` has none of it and `TestLongHealthyStreamIsNotKilled` streams longer than the idle clock
  with no harm, while `TestIdleWatchdogCutsASilentStream` ends a stream that went silent with the connection open.
* **Confirmed:** retry only what is safe; never after text was shown; honour `retry-after` and `x-should-retry`; not a
  spend-cap 429; sleeps are interruptible; cost needs all four token kinds. The cost example (1,200 in, 20,000 cache read, 800
  out on Sonnet 5.5) is **$0.0124** here too.
* **Different, to decide:** the page's `wire` lab authenticates with `Authorization: Bearer` (and says `x-api-key` is a
  legacy fallback) and uses `claude-sonnet-5-5`; the coding-agent article's agent uses `x-api-key` and
  `claude-opus-5-5`. gohelp follows the first-call page (Bearer, Sonnet). Either works according to the docs; the two
  pages should probably not disagree in a series that shares one program.
* **Added, not on the page:** the history is typed content blocks from step 1 (`claude.Block`) rather than strings,
  because by step 2 it holds `tool_use` and `tool_result` blocks that have to round-trip, including block types the
  program does not know. A page that builds the client with `map[string]any` or text-only messages will have to change
  it in step 2; the diff between gohelp's step 1 and step 2 shows no change to `internal/claude`.
* **Unverified:** the retry policy for Messages calls (a duplicate costs tokens and nothing else) is a judgement. A POST
  that creates something needs an `Idempotency-Key`; the toy endpoint in fakeclaude (`POST /v1/things`,
  `TestRetryingAPostThatCreatesSomething`) demonstrates two things without the key and one with it, and does not involve
  the Anthropic API.

## `articles-coding-agent-in-400-lines`

* **Confirmed:** `os.Root` stops `..`, absolute paths and a symlink that leads out (`path escapes from parent`,
  Go 1.27.4), and `filepath.IsLocal("drafts/diary.txt")` is **true**: the lexical check passes the symlink path, the OS-level
  one refuses it. `os.Root` does not cover `run`: `cat ../diary.txt` reads the diary when `-y` says yes, and is stopped only
  by the question.
* **Confirmed:** `tail -f … | grep …` under a timeout keeps the process group alive and holds the pipe, unless
  `Setpgid` + `cmd.Cancel = kill(-pid)` + `cmd.WaitDelay` are set. With them removed, `TestRunKillsTheWholeProcessGroup`
  did not finish in two minutes and the container had to be killed.
* **Consistent with the docs, not tried live:** a cancelled run that leaves `tool_use` without `tool_result` in the history makes
  the next request a 400. fakeclaude enforces that rule (quoting the API's error text), so gohelp's rollback of the whole answer on any
  error is tested against the rule as documented. The real API was not asked.
* **Different, by design:** the article's final agent is 269 lines; gohelp's `internal/agent` + `internal/tools` is several
  times that, because it also has `Session` (serialized, all-or-nothing, for voice), hooks, a registry, `Previewer`/`Describer`,
  Unicode-safe clipping and tests. The page's "in about 400 lines" claim is about the article's agent, and still holds for it.
  The clip matches the article's: 10,000 bytes of head and 10,000 of tail around a marked cut (gohelp: `MaxResult` 20,000 split
  in half), and the turn limit is the same 25.
* **Worth a sentence in the article:** `Preview` runs the same checks as `Run` for `edit_file` (text present, exactly once)
  so a change that cannot happen fails *before* the person is asked to approve it. And a denied call goes back to the model as
  an `is_error` result, which is what lets it say "you said no, so I will fix the code instead".

## `ai-mcp-server`

* **Confirmed:** a hand-written stdio server and client against the 2025-11-25 handshake interoperate with each other
  (and the server's replies for `initialize` and `tools/list` have the shape in the page's recorded runs). The server also
  answers the 2026-07-28-style requests (`server/discover`, `_meta` protocol version, `"resultType":"complete"`) the way the
  recorded runs show the SDK server doing.
* **Not verified:** a hand-written server was never connected to a third-party client (no Claude Code, no editor), and the
  hand-written client was never connected to the SDK's server. `notifications/cancelled` is written from the spec's shape
  (`requestId`, `reason`) and tested only against this code's own server.
* **Unverified:** that the SDK's server stops reading and exits when stdin ends, so that `echo '{…}' | server` prints
  nothing. That is why this code's server has `Drain`. It is an inference from the page's `; sleep 1` in every piped
  example, not something tested.
* **Different:** `go doc` returns `doc: no method or field Builder.WriteAll in package strings` on Go 1.27.4 for a missing
  method, not `no method WriteAll`; if a page quotes that message, it should be copied from a run. And the go command's
  diagnostics on stderr ("go: downloading …", "go: module lookup disabled by GOPROXY=off") must not be mixed into the tool's
  answer: with `CombinedOutput` they are, in any environment where the go command has something to say.
* **Worth stating on the page:** the trap list this code tests that the page may want in its "if you do it naively"
  section: `os.Stdout = os.Stderr` as the one-line defence against a stray print; arguments validated against the schema
  by the server, with a failure returned as an `isError` result the model can read; each request in its own goroutine
  (so `ping` and a slow call do not block each other); `notifications/cancelled` ending the handler's context.
* **Unverified (Claude Code):** the instructions for adding the server to Claude Code in `README.md` come from reading the
  Claude Code documentation and have not been run. The `mcp__godoc__go_doc` tool name is that documentation's convention.

## `ai-rag`

* **Confirmed, exactly:** with real all-MiniLM-L6-v2 weights, `p120` chunking gives 229 chunks and `p120/vec` scores R@1 0.27,
  R@5 0.58, MRR 0.410, 406 words in the top five on the 52 tuning questions; `p120+ctx` hybrid scores R@1 0.35, R@5 0.65, MRR
  0.474, 432 words: all as on the page. gohelp's `internal/rag` is a port of the page's package, not the same
  evaluation program, and the Postgres/pgvector route gives the same top-5 and the same metrics as the Go loop.
* **Worth a sentence:** fusion is not a clear winner. With `p120+ctx`, on the page's own tuning set plain vector search
  has the higher MRR (0.478 against 0.474) and R@1 (0.38 against 0.35); on the 24 held-out questions vector search has MRR 0.552
  and R@1 0.42 against hybrid's 0.471 and 0.29, while hybrid wins R@5 (0.75 against 0.71). The sets are small (a
  difference of one question is 2 points on 52, 4 on 24). If the page says "fusing beats either alone", that holds for
  R@5 and not for ranking.
* **Different:** the page's `voyage` client has no timeout, no batching, no retry and takes the key as a field; gohelp's has a per-request
  timeout, batches of 64, retries on 429/5xx with `Retry-After`, an interruptible wait, and reads the key from `VOYAGE_API_KEY`
  only. The page's `Vectors.Search` **panics** when embedding fails; gohelp returns the error. The page's `Cached` is keyed by text
  and so serves a previous model's vectors after you switch models; gohelp's is keyed by model name too. The page's `Embedder`
  interface has no context; gohelp's does, and `Embedder` has `Name()`.
* **Unverified:** the Voyage client has only met a stand-in server written from the embeddings docs page. `voyage-4`,
  the `https://ai.mongodb.com/v1` base URL and the `input_type` values are as that page says (read for the ai-rag page); the batch size
  64 is a choice, not a documented limit.
* **Licence:** the page's `guide.yaml` header says the corpus is CC BY 4.0, while the `LICENSE` file copied with the pages is the
  BSD-3 licence of the `golang/website` repository. They may both be right (documentation text and code can differ in a repo) but
  the page and the file should say the same thing.
* **Cost of the real model:** indexing 229 chunks with MiniLM in plain Go takes about 15 seconds without `-race`, and
  minutes with it; test accordingly.

## `articles-voice-agent-livekit`

* The only part built is the seam. **Confirmed:** `agent.Session.Answer` as written (serialized, deltas as they arrive, a
  cancelled call leaves the history as it was) is enough for barge-in, and the one ordering that is easy to get wrong (no
  word of the old answer after the interruption, the old turn over before the new one starts) is handled in `voice`
  and tested with a mutation (removing the wait makes `TestTheNewTurnWaitsForTheOldOneToFinish` fail).
* **Unverified:** everything about audio, LiveKit, WebRTC, speech-to-text and text-to-speech latency. `gohelp talk` uses
  text lines; nothing in this folder makes a sound.
* Handlers run while the turn holds the lock that makes "no word after Cancel" true, so a handler that calls
  `Cancel`/`Interrupt`/`Ask` on its own responder deadlocks. A page that wires speech-to-text's "the user started talking"
  event to `Interrupt` must do it from another goroutine than the one that delivers text to the speaker.

## Housekeeping found on the way

* `scripts/e2e.sh` merges stderr into stdout inside the container: `docker run` without a terminal keeps the two streams apart, and
  the "tokens:" line of `gohelp ask` then appears in the middle of the text. Pages that paste a transcript from a recorded run should
  decide whether they show the two streams together.
* Under `-race` the plain-Go MiniLM is slow (minutes), so the real-model test is opt-in (`GOHELP_REAL_MODEL=1`).
* The Docker volume `gohelp-gocache` and the image `gohelp-pg:dev` were created by these scripts and live outside this folder.
