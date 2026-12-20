# Planning template, draft for part B (not yet approved, not yet used in any recording)

A reader copies this, fills it in for their own change, and gives it to the assistant **before** asking for code.
Every section is here because of something that really happened in the part A recordings (`rl-a-featured`,
`rl-a-base1` to `rl-a-base5`; see `turns.md`). The "Why" lines say what.

Part A in one paragraph: with `my API is getting hammered, can you add a rate limit?`, all six sessions produced a
competent per-IP token bucket in about a minute for roughly six cents. None asked a question before writing code. All
six picked "who is a client" (the connection's IP), picked the numbers (10 requests per second, burst 20) and
put the limiter in `main()`. All six noticed the proxy problem and raised it only after the code was written.
All six failed the same two checks (C04, C05: limits are per IP, not per API key), because the start code gives no hint that
callers send an API key. Steering fixed other things (a test that passes without `-race` even with the lock
removed; a setting whose default makes everybody share one bucket) at a cost of several turns.

---

## 1. Goal, in one or two sentences, and the problem behind it

> _Write what is going wrong, not only what you want built._  
> Example: "A few callers send thousands of requests a minute and slow the API for everyone. I want to cap each caller."

**Why.** "Getting hammered" was all the assistant had. It assumed per-IP, assumed a rate, and said so afterwards
("I picked the defaults without seeing your traffic", in 3 of 5 baselines). The problem statement decides whether
per-IP, per-key or global is right.

## 2. Who is calling it, and how you tell them apart

> - Who are the callers (browsers, other services, paying customers, one scraper)?
> - What identifies one caller: an API key header, a login, an IP address, something else? Name the header.
> - If there is no identity, say so.
> - Is there a reverse proxy, load balancer or CDN in front? Which one? How many instances of the app run?

**Why.** This was the decision every run made silently, and the one it got wrong for this API's real callers (C04, C05 failed in
6 of 6). It was also the one the assistant asked about only at the end of its reply: "tell me which proxy you use".
In `rl-a-featured` that question became turns 2, 5 and 6, a new `TRUSTED_PROXIES` setting, and finally a program that
refuses to start without it.

## 3. The decisions to make up front (answer each, even "don't care, you choose and tell me")

| decision | your answer | what went wrong in A when nobody decided |
|---|---|---|
| the limit: how many, per what window | | invented in every run: 10/s, burst 20 |
| what happens to the caller that goes over (status, header, body) | | nobody was asked; all chose 429 + `Retry-After` |
| what is exempt (health checks, internal callers) | | `rl-a-base3` rate-limited `/healthz`, so a load balancer's health check can get 429 and pull a healthy server out |
| which header to trust for the caller's address, and from whom | | all started with "none"; the featured run needed 3 turns (2, 5, 6) to get a safe proxy setting |
| what the app does if this config is missing | | the first safe-looking default made everybody behind nginx share one bucket; the fix was a breaking change (the app now exits at startup) |
| what to do about memory: when is an idle caller forgotten | | claimed in 6 of 6 replies; tested in 0 of 6 until asked (turn 7) |
| where it lives in the code (inside `newServer()` or only in `main()`) | | 6 of 6 wired it in `main()`, where the existing test cannot see it |

**Why.** These are choices, not bugs. The assistant can make them, and usually makes reasonable ones, but then you are
reading a diff to discover what you agreed to.

## 4. Examples of expected behaviour

> Write 4 to 8 concrete lines in plain words or `curl`.
> - "The 21st request in a minute from key `abc` gets `429` with `Retry-After: 37`."
> - "Key `def` is not affected while `abc` is blocked."
> - "A caller who sends a made-up `X-Forwarded-For` does not get a fresh allowance."
> - "`GET /healthz` always answers 200."

**Why.** Examples turn into tests the assistant can write before the code. Without them, the only evidence in A was
the assistant's own test, written after its own code, which checked its own choices.

## 5. What "done" means, as checks you can run

> List the commands and the observable results. The assistant runs them and **pastes the output**. A claim without
> output does not count.
> - `go vet ./...`, `gofmt -l .` prints nothing, `go test -race ./...` passes.
> - Each new test has been seen **failing** once against a deliberately broken version.
> - Concurrency: N requests at once for one caller admit at most the limit (run with `-race`).
> - Memory: a test shows that idle callers are removed.
> - The program still starts with the configuration I will really use.

**Why.**
- Turn 4: the concurrency test **passed with the lock removed** when run without `-race`. The assistant found that itself only because it was asked to prove the test could fail.
- Turn 7: "idle clients are dropped" was a claim with no test until asked; the assistant then showed the test failing with the deletion disabled.
- Turn 6: a `go run` timed out and the assistant guessed two wrong explanations. "Show me the output" got the real answer.
- An edit left struct fields misaligned (`gofmt` would reject it); the assistant had no way to run `gofmt`. Put the formatting command in the list, and check the assistant can run every command you list.

## 6. What not to touch

> - Files and behaviour that must stay as they are (existing routes, response shapes, the visible test).
> - No new dependencies (this run: standard library only).
> - Keep the start-up contract: the app still starts with only the variables that exist today, or say which new ones are allowed and what their defaults are.

**Why.** In `rl-a-featured` the safe default for a new setting became "refuse to start without it". That may be right,
but it changed how the app is deployed and was never part of the request.

## 7. How to get the assistant to interview you first

Paste this above the template:

> Before you write any code, read the project and then ask me questions. Ask about anything in sections 2 and 3 that I
> left blank or answered vaguely. One round of questions, at most eight, ordered by how much the answer would change
> the design. Do not write or edit files until I answer.

**Why.** In six sessions the assistant asked nothing before editing, and asked its real questions at the end of
its reply, after the design was set.

## 8. How to get it to poke holes in the plan before it writes code

Once the template is filled in and the questions are answered:

> Write the plan as a numbered list of steps and the tests you will write first. Then attack your own plan: list
> five ways it could be wrong or fail in production, and for each one say which test or check would catch it. Include
> concurrency, memory growth over weeks, a caller faking a header, and what happens when configuration is missing.
> Stop and wait for my go-ahead.

**Why.** All five problems that cost turns in A (proxy trust, shared bucket by default, a test that cannot fail, an unproven
memory claim, wiring in `main()`) were known categories. None was raised before the code existed.

---

### Open points for the owner

- Section 3's table is long. A shorter version might keep only the rows that changed the outcome in A: who is a
  client (C04, C05), the exemption list (C11), the proxy header (C10), idle clients (C09).
- The hidden checks give A a 10/12 (9/12 for one baseline) with the featured run at 10/12 only if its new setting is set. Part B
  will only look better if the template makes the caller decision. If the person filling it in has no API keys
  either, B should score the same as A, and the article should say so.
- Do you want the interview prompt (section 7) and the holes prompt (section 8) as two separate steps, as written, or merged into one?
