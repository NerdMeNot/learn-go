CHANGE
Send gives up after one failed POST. Customers' servers restart and hiccup,
and we lose events. I want Send to try again when trying again could help.

WHO AND WHAT TOUCHES THIS
- Send runs inside our own request handlers, so the handler waits for it.
- The receivers are customers' servers. They drop duplicates by the
  Idempotency-Key header: same key, same event, handled once.

DECISIONS ALREADY MADE
- Numbers: three attempts in all, waiting 1s and then 2s.
- When it goes wrong: after the last attempt Send returns an error that says
  it gave up and includes the last status.
- Never retried: any status except a 429 or a 5xx. A 400 means the receiver
  understood us and said no.
- Where it plugs in: inside Send. The Sender gets a Sleep field so tests
  don't have to wait.

EXAMPLES OF EXPECTED BEHAVIOUR
- A 503, another 503, then a 200 is delivered, in three requests.
- A 429, then a 200, is delivered, in two requests.
- A 400 is sent once.
- Every attempt of one event carries the same Idempotency-Key.
- Two different events never share a key.
- Always a 503: three requests, waits of 1s and 2s, then an error.

DONE MEANS
- go vet ./... and go test -race pass, and you paste the output.
- Each new test has been seen failing once, against a version without the retry rules.

DO NOT TOUCH
- Send's signature and its callers, and the two tests that exist.
- No new dependencies.
