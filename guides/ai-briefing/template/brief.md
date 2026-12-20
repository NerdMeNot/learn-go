Before you write any code, read the project and ask me questions. Ask about
anything below that I left blank or answered vaguely: one round, at most eight
questions, the ones that would change the design most first. Do not write or
edit files. After I answer, do not start building: wait for my next message.

CHANGE
<One or two sentences: what is going wrong, and what I want. Not only what to build.>

WHO AND WHAT TOUCHES THIS
- Who calls it or uses it, and how I tell them apart: <name the header, field or column>
- What sits in front of it, and how many copies run: <proxy, load balancer, instances>
- Anything I know from production that the code does not show: <...>

DECISIONS ALREADY MADE
(Write "you choose, and tell me" where I don't care.)
- Numbers: <limits, sizes, timeouts>
- When it goes wrong: <what the caller sees, what gets logged>
- Exempt, never affected: <routes, callers, cases>
- What to trust, and from whom: <headers, input, config>
- If a setting is missing: <refuse to start, or this default>
- What it must forget, and when: <anything that grows>
- Where it plugs in: <so the existing tests can see it>

EXAMPLES OF EXPECTED BEHAVIOUR
(Four to eight, in plain words or curl.)
- <this input> gives <this result>
- <...>

DONE MEANS
(Commands I can run. Paste their output: a claim without output does not count.)
- <go vet ./...>, <gofmt -l .>, <go test -race ./...>
- Each new test has been seen failing once, against a deliberately broken version.
- <How I will check whatever nobody can unit-test>

DO NOT TOUCH
- <Routes, response shapes, files, the existing tests>
- New dependencies: <none, or these>
- Start-up contract: <it still starts with only today's settings, or say which new ones are allowed>

=== SECOND MESSAGE, after you answer its questions ===

Write the plan as a numbered list of steps, and the tests you will write first.
Then attack your own plan: list five ways it could be wrong or fail in
production, and for each one say which test or check would catch it. Include
<concurrency, memory growth over weeks, a caller faking a header, what happens
when configuration is missing: keep the ones that fit your change and add yours>.
Save the result as PLAN.md. Do not write any other file, and stop and wait for
my go-ahead.

=== THIRD MESSAGE, in a new session, once you have edited the plan ===

Read PLAN.md and implement it. Write the tests it lists first, then the code.
When you're done, run <your commands> and paste the output of each. Then go
through the "five ways it could fail" section and tell me, for each one, which
test covers it.
