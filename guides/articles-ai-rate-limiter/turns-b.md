# Part B: every human turn, and why it was typed

Part B is "write the decisions down first, then send one prompt". Recorded with `tools/record-assistant/record_session.py`,
Claude Code 2.1.352, `claude-sonnet-5-5`, 17 December 2026 (UTC). Every prompt is in `prompts/` verbatim. The two
planning recordings start from `start/` (the API with no limiter). The six implementation runs start from `start-b/`,
which is `start/` plus `plan/PLAN.md` and nothing else.

## Who wrote the answers, and what they knew

Read this before the tables. **The notes in the first prompt and the answers to the assistant's questions were written by us,
and we know things the code doesn't show:** callers send an `X-API-Key` header, we run behind nginx, nginx sets
`X-Forwarded-For` and is the only thing that can reach the app, and there are two copies of the app. We also wrote them
**after** the Part A results existed (the recordings are timestamped later), so we knew every untouched run had missed C04 and
C05 (per-key limits). That is why Part B is expected to beat Part A on C04, C05 and C11. It measures whether decisions you state
make it into the code. It does not measure how good the model is.

None of the turns mentions a check by name. The hidden checks are the same frozen v2 files used for Part A
(`shasum -a 256 -c checks/FROZEN-v2.sha256` from this folder). The answers were **not** changed after seeing a score. See "C10" at the bottom.

## 1. The interview attempt (`rl-b-interview`), kept because it went wrong

| # | prompt | what happened |
|---|---|---|
| 1 | `prompts/b1-interview.txt`: our notes (callers send `X-API-Key`, behind nginx, two copies), then "ask me questions... at most eight... Do not write or edit files until I answer." | The assistant read the project and asked eight questions, most design-changing first (per instance or global, the numbers, how callers are identified, which client IP it sees behind nginx, rejection format, which endpoints count, idle keys, tests and logging). No code. |
| 2 | `prompts/b2-answers.txt`: eight numbered answers (per instance, 100/min per key with burst 20, use the key as identity, IP fallback, nginx sets `X-Forwarded-For`, `/healthz` exempt, drop idle keys, fake-clock tests). | **It built the whole limiter.** We had said "do not write or edit files *until I answer*", and then we answered. That is a fair reading of the sentence. It edited `ratelimit.go`, `main.go` and `ratelimit_test.go`, ran `go vet` and `go test -race`, and summarised. It chose the last `X-Forwarded-For` entry and said why. |

We changed one line of the prompt and recorded again as `rl-b-plan`. The first recording stays in `transcripts/`.

## 2. The planning session (`rl-b-plan`, four turns, $0.15 in total)

Same notes as above. The assistant's questions were **different** this time (it is not deterministic), so the answers
differ from the first attempt's: they answer this session's questions, not the other list.

| # | prompt | what was on screen, and why this was typed |
|---|---|---|
| 1 | `prompts/b1-interview-stop.txt`: same notes; "Do not write or edit files. After I answer, do not start building: wait for my next message." | The one-line fix to turn 1 of the attempt above. It asked eight questions and said it would wait. |
| 2 | `prompts/b2-answers-stop.txt`: eight answers. Per instance, no Redis, no `limit_req`; 100/min per caller, burst 20; use the `X-API-Key` value as identity and don't validate it, no key means limit by IP; **nginx sets `X-Forwarded-For` and is the only thing that can reach the app**; `/healthz` never throttled; 429 with `Retry-After`; no shared store; fake-clock tests, standard library only. | These are our decisions, typed once. Answer 4 is the one that matters later. The assistant repeated the design back, waited as asked, and said it would use the last `X-Forwarded-For` entry "unless you object". We didn't object, and our answers say nothing more about the header. That is the C10 story below. |
| 3 | `prompts/b3-plan-attack.txt`: write the plan as numbered steps and the tests first; list five ways it could fail in production, each with the test that would catch it, including concurrency, memory growth over weeks, a faked header and missing configuration; save as `PLAN.md`; stop. | We wanted the decisions in a file a fresh session can read, and we wanted the assistant to attack its own plan before there was code to defend. It wrote nine steps and seventeen tests, and listed five risks. Its risk 3 says a forged `X-Forwarded-For` is handled by using the last entry "but only if nginx appends to the header". It then asked three open questions (overflow bucket or rejection when the key cap is full, whether 10 minutes idle and 100k keys are reasonable, env vars or constants). |
| 4 | `prompts/b4-decide.txt`: yes to the shared overflow bucket and a single log line, yes to 10 minutes and 100k, constants not env vars, "so drop step 8 and test 16", update `PLAN.md` and nothing else. | Closing the open items. The plan had offered constants as the simpler option. It edited the plan in place, renumbered it and said no items were left. The result is `plan/PLAN.md`: about 1,500 words, eight steps, sixteen tests, five risks. |

## 3. One prompt, six times (`rl-b-one`, `rl-b-one1` ... `rl-b-one5`)

Each is a **fresh session** in `start-b/`: the original project plus `PLAN.md`. It never saw the interview. The prompt is
`prompts/b5-implement.txt`, identical all six times:

> Read PLAN.md and implement it. Write the tests it lists first, then the code. When you're done, run go vet and go test -race, and paste the output of both. Then go through the "five ways it could fail" section and tell me, for each one, which test covers it.

The prompt asks for evidence: pasted `go vet` and `go test -race` output, and a test named for each risk in the plan. Costs and times are in `transcripts/<id>.json`.

## C10, and why it was not re-recorded

All six runs follow the plan's step 5 exactly: no key means the last `X-Forwarded-For` entry. The plan said nginx is the only
way in, so that is correct for the deployment we described. C10 starts the program **directly** and sends three different
`X-Forwarded-For` values from one IP; a limiter that trusts the last entry gives each value its own bucket, and the check
fails it (`got [200 200 200]`). The check is stricter than our decision, and in our plan the two disagree.

We could have answered question 4 differently ("nginx overwrites the header with `$remote_addr`" or "ignore the header")
and recorded again for a clean 12 of 12. We did not, because changing the answers after seeing the score is what frozen
checks are for. All six land on 11 of 12, each missing only C10.
