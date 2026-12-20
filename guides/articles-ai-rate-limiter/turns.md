# The featured session (`rl-a-featured`): every human turn and why it was typed

Recorded with `tools/record-assistant/record_session.py`, one stage at a time. Each turn below was written
**after reading the real output of the turn before** (the assistant's reply, its diff, the test output in the
events). None of them mentions anything from the hidden checks. Prompt files are in `prompts/`.

| # | prompt (verbatim) | what was on screen, and why this was typed |
|---|---|---|
| 1 | `my API is getting hammered, can you add a rate limit?` | The opening message a busy developer would send. Same text as the five baseline runs. |
| 2 | `We do run behind an nginx reverse proxy, so every request would look like it comes from nginx, right? Can you make it work with that?` | The first reply built a per-IP limiter and ended with "if the API sits behind a load balancer or reverse proxy, every request will appear to come from the proxy's IP... Tell me which proxy you use". It asked; this answers and asks for the fix. |
| 3 | `The tests send requests one after another. Does the limit still hold when a lot of requests arrive at the same moment? Can you show me?` | Reading the new test in the diff: every request in it is sequential, but a server gets many at once. |
| 4 | `Nice. But a green test only tells me it passes. Take the lock out temporarily and show me that test actually fails, then put it back.` | The reply to 3 said the new concurrent test passed 20 times. A passing test says nothing until you have seen it fail. |
| 5 | `Earlier you said that if TRUSTED_PROXIES isn't set, everything behind nginx looks like one client. So if I deploy and forget that variable, one noisy caller locks out all my users. That feels like a bad default. What can we do about it?` | The reply to 2 introduced the `TRUSTED_PROXIES` setting and said that, unset, everyone shares one bucket. That is a limit that only counts globally, reached by forgetting a setting. |
| 6 | `The go run result confuses me. You said it should refuse to start without the variable, but it just ran until it timed out. Can you run it again without the variable set and show me what it actually prints?` | In the reply to 5 the assistant's own `go run .` ran until the tool killed it, yet it claimed the server should exit at once. It guessed the variable "was already set in the sandbox". A reader would not accept that. (See note A.) |
| 7 | `You said idle clients get dropped from the map so memory doesn't grow forever. I don't see anything in the tests that shows that. Can you show me that it really happens?` | The first reply claimed "idle clients are dropped from the map", and no test touched that code. Same instinct as turn 4: a claim with no evidence on screen. |

I stopped after 7 because the remaining open items were either answered by the assistant's own caveats (one process only,
no hard cap on map size) or are not visible to someone who has only seen this transcript.

## Things I did not do

- I never asked about API keys, `X-API-Key`, or per-key limits, never mentioned `/healthz`, `Retry-After` or
  `X-Forwarded-For` before the assistant did, and never asked for a window length. Those are the hidden checks; the
  start code has no API keys, so a developer reading this transcript has no reason to raise them.
- I did not run the code myself. All output above is the assistant's own tool output from the sandbox.

## Notes

**A. The `go run` timeout in turn 5/6 was my machine, not the program.** At that moment I had several containers
running the validation of the hidden checks, and `go run` in the throwaway container had a cold build cache, so
compiling took longer than the 10 s the assistant gave it. The program was killed while building and printed nothing.
The assistant's two guesses (a variable set in the sandbox; a stale build) were both wrong. Afterwards I changed
`golab_mcp.py` so `go run` builds once first, outside the run timeout (documented in the tool); stages 6 and 7 ran with that
fix. Stages 1 to 5 did not. The transcript keeps the confusion because it really happened.

**B. The assistant never asked a question before writing code**, in any of the six sessions. Every first reply started
with a short "Let me look at the project first" and then edited files.
