# Plan: per-caller rate limiting

## Decisions (from the Q&A)
- Limit is per instance. Two copies means a caller can get up to 2x the cap, and that is accepted.
- 100 requests/minute per caller, burst 20, same for everyone.
- Caller identity is the `X-API-Key` value. The app does not validate keys.
- A request with no key is limited by client IP, with the same numbers.
- nginx sets `X-Forwarded-For` and is the only thing that can reach the app.
- `/healthz` is never throttled. All other endpoints share one budget per caller.
- Rejection is `429` with a `Retry-After` header and a plain text body. No other headers.
- Standard library only. Unit tests with a fake clock. No load test.
- Rate, burst, idle TTL (10 minutes) and key cap (100k) are constants. No env vars.
- When the key cap is full, new keys share one overflow bucket. This is logged once.

## Steps
1. Add `limiter.go` with a token bucket type. The numbers are package constants: `ratePerMinute = 100`, `burst = 20`, `idleTTL = 10 * time.Minute`, `maxKeys = 100_000`. The limiter takes a `now func() time.Time`, so tests can control the clock. Tests construct it with the constants, or with smaller values for the cap test if the constructor accepts them as arguments.
2. Add a `limiter` that holds a `map[string]*bucket` behind a mutex and has `allow(key) (ok bool, retryAfter time.Duration)`. Refill is computed lazily from elapsed time on each call, with no goroutine per bucket.
3. Add idle eviction. Drop any bucket that has been full for longer than a TTL (say 10 minutes), since a full bucket is the same as a new one. Sweep amortized inside `allow` (for example at most once a minute), so there is no background goroutine to leak or stop.
4. Add a hard cap of 100k tracked keys. When it is hit, sweep first. If still at the cap, new keys share a single overflow bucket (same rate and burst), and the app logs once that the cap was reached. The log fires once per process, not once per request.
5. Add `callerKey(r)`:
   - If `X-API-Key` is non-empty, use `"key:" + value`.
   - Otherwise take the last entry of `X-Forwarded-For`, trimmed, and use `"ip:" + value`.
   - If that is also missing or unparseable, fall back to the host part of `r.RemoteAddr`.
   - The prefixes keep an API key from colliding with an IP string.
6. Add middleware `limit(l, next)`. It passes `/healthz` straight through. Otherwise it calls `allow`. On rejection it sets `Retry-After` to whole seconds, rounded up with a minimum of 1, and writes `429` with the body `rate limit exceeded`.
7. Wire it into `newServer`. Wrap the mux, keep `newServer()`'s signature, and construct the limiter with the real clock.
8. Run `go vet` and `go test -race ./...`.

## Tests to write first
All use a fake clock that the test advances by hand.

1. Burst: 20 requests at the same instant pass and the 21st gets 429.
2. Refill: after the burst is spent, advancing 0.6s allows exactly one more request. This is 100 per minute.
3. Retry-After: the header is present on 429, is an integer of at least 1, and matches the time until the next token.
4. Isolation: caller A exhausting its budget does not affect caller B.
5. `/healthz`: 1000 requests from an exhausted caller all return 200.
6. Shared budget: `GET /items` and `POST /items` from one key draw from the same bucket.
7. Identity, key: two requests with the same key but different IPs share a bucket.
8. Identity, no key: different `X-Forwarded-For` values get separate buckets.
9. Spoofing: with `X-Forwarded-For: 1.2.3.4, 9.9.9.9`, the bucket is keyed on `9.9.9.9`. Rotating the first entry does not give a fresh bucket.
10. Empty key: `X-API-Key:` with an empty value is treated as no key.
11. Key and IP namespaces: a key whose value looks like an IP does not share a bucket with that IP.
12. Fallbacks: a missing `X-Forwarded-For` falls back to `RemoteAddr`. A malformed header does not panic.
13. Eviction: after the TTL passes, idle buckets are removed and the map size drops.
14. Cap: pushing more unique keys than the cap keeps the map size bounded. Keys past the cap share one overflow bucket, so they exhaust it together. Existing keys keep their own buckets. The cap log line is emitted exactly once.
15. Concurrency, run with `-race`: many goroutines hit one key and exactly `burst` requests succeed with a frozen clock. Many goroutines hit many keys with no race and no panic.
16. Existing behavior: the existing handlers still return the same status codes and bodies under the limit.

## Attacking the plan: five ways it could fail

### 1. Concurrency: races or lock contention
**Failure:** The check-and-decrement is not atomic, so concurrent requests overspend a bucket. Or one global mutex becomes a bottleneck on the hot path and slows everyone down, which is the problem we are trying to fix.
**Catch:** Test 15 under `-race` asserts that exactly `burst` of N concurrent requests pass at a frozen clock. That catches overspend and data races. The critical section is a map lookup and a little arithmetic, so a single mutex should be fine at this scale. If contention is a concern, I'd shard the map by key hash. A quick `go test -bench` with parallel callers would show it, though you said no load test, so I'd only do that if you ask.

### 2. Memory growth over weeks
**Failure:** Every distinct key or IP leaves a bucket behind. A client sending random `X-API-Key` values, or a scanner rotating IPs, grows the map until the process runs out of memory. Eviction that only runs on a timer goroutine could also leak or never fire. Once the cap is reached, new legitimate callers share the overflow bucket with junk keys, so they can be throttled by someone else's traffic until idle buckets expire.
**Catch:** Test 13 checks that idle buckets are evicted after the TTL. Test 14 checks the hard cap, the shared overflow bucket and the single log line. The sweep runs inside `allow`, so it works with the fake clock and has no goroutine to leak. The overflow behaviour is a decided trade-off: a flood of junk keys cannot grow memory, but real new callers can be throttled while it lasts. The one-time log line is the signal to look at it.

### 3. A caller faking a header
**Failure:**
- **Rotating keys:** a caller sends a new random `X-API-Key` each request and gets a fresh bucket every time, so the limit does nothing. Because the app does not validate keys, this cannot be fully fixed here. It is a known gap of your design choice. The cap and overflow bucket in risk 2 limit the damage but do not prevent it.
- **Spoofed `X-Forwarded-For`:** with no key, the client can send a fake first entry. Using the last entry (the one nginx appended) defeats this, but only if nginx uses `$proxy_add_x_forwarded_for`. If nginx instead passes the header through unchanged, or the app is ever reachable directly, the last entry can also be forged.
**Catch:** Test 9 checks last-entry selection. Tests 10 to 12 cover empty, prefixed and malformed values. For rotating keys there is no test that can pass, so I'd state it plainly in the final summary. The nginx config needs a manual check on your side, because it is outside this repo.

### 4. Two instances and nginx behaviour
**Failure:** The effective limit is up to 2x, which is accepted. A worse case is nginx balancing unevenly or restarts resetting the in-memory buckets, so a caller briefly gets a fresh budget after each deploy. Also, if nginx health checks or other internal traffic hit non-`/healthz` paths, they would consume a budget.
**Catch:** No unit test can show real balancing. Test 5 confirms `/healthz` is exempt. The reset-on-restart behaviour is inherent to in-memory state, and I'd note it in the summary. You'd confirm in staging that nginx forwards the header as expected.

### 5. Missing input and bad constants
**Failure:** Configuration is now constants, so there is no env parsing to get wrong. What remains is missing request input. A missing `X-Forwarded-For` or `RemoteAddr` could put all keyless callers into one shared empty-string bucket, so one noisy caller throttles all the others. An empty `X-API-Key` could do the same. A mistaken edit to a constant (rate 0, burst 0) would block every request.
**Catch:** Test 12 covers missing and malformed header fallbacks. Test 10 ensures an empty key does not become a shared `"key:"` bucket. Tests 1 and 2 pin the constants' behaviour (20 burst, one token per 0.6s), so a bad edit fails the suite. I'd also log the effective values once at startup so they are visible.

## Open items
None. All earlier open items were decided: shared overflow bucket with a one-time log, 10 minute TTL, 100k cap, and constants instead of env vars.

No code has been written. Waiting for the go-ahead.
