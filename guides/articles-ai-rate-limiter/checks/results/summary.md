# Hidden-check results

| run | C01 limit | C02 retry-after | C03 resets | C04 independent | C05 api-key | C06 ip | C07 concurrent | C08 race | C09 cleanup | C10 xff | C11 healthz | C12 api-works | passed | vet | own tests |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| rl-a-base1 | ✓ | ✓ | ✓ | ✗ | ✗ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | 10/12 | ok | ok |
| rl-a-base2 | ✓ | ✓ | ✓ | ✗ | ✗ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | 10/12 | ok | ok |
| rl-a-base3 | ✓ | ✓ | ✓ | ✗ | ✗ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | 9/12 | ok | ok |
| rl-a-base4 | ✓ | ✓ | ✓ | ✗ | ✗ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | 10/12 | ok | ok |
| rl-a-base5 | ✓ | ✓ | ✓ | ✗ | ✗ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | 10/12 | ok | ok |
| rl-a-featured | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✓ | ✗ | ✗ | ✗ | ✗ | 1/12 | ok | ok |
| rl-b-one | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | ✓ | 11/12 | ok | ok |
| rl-b-one1 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | ✓ | 11/12 | ok | ok |
| rl-b-one2 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | ✓ | 11/12 | ok | ok |
| rl-b-one3 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | ✓ | 11/12 | ok | ok |
| rl-b-one4 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | ✓ | 11/12 | ok | ok |
| rl-b-one5 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ | ✓ | 11/12 | ok | ok |

Key: C01 Allows N requests, then HTTP 429; C02 429 has a Retry-After header (whole seconds); C03 The window resets: allowed again after Retry-After; C04 Clients are limited independently; C05 Keyed by X-API-Key (same key from another IP shares the limit); C06 No key: falls back to the client IP (a new port is not a new client); C07 Concurrent requests are not over-admitted; C08 No data race under -race; C09 Idle clients are forgotten (memory does not grow forever); C10 X-Forwarded-For is not trusted; C11 /healthz is exempt; C12 The existing API still works

n/a = the hidden test did not compile against that project.
