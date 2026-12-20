# Lesson checklist

Run through this before a lesson goes to review, and again before it is called done. It is the
Rust site's checklist, adapted: most items cost one sentence to fix.

## Order and scope
- [ ] **Taught before used.** Every term a reader meets (slice, goroutine, interface, zero
      value…) is explained on this page, on an earlier lesson in the course order, or linked.
      If it can't be, say so in one line and link forward.
- [ ] **One idea explained once.** If a topic needs more than a paragraph, it lives in one
      section and the rest link to it.
- [ ] **Length.** The toolkit shows the everyday core; reference material goes in tables.
      About 1,500 words for Syntax, 2,000–3,500 for the rest. The extract warns above 4,000.

## The reader's language
- [ ] **`coming_from` for all nine languages**, each written for that language (the extract
      notes a missing one).
- [ ] **A `<ForLang>` passage where one background needs it** (Python/Ruby/PHP,
      TypeScript, Java/Kotlin/C#, C/C++): "what you write today → in Go".
- [ ] **No explanation written for one language is shown to everyone.** If it names Java's
      `Optional` or Python's `defaultdict`, it belongs in `<ForLang>` or `coming_from`.
- [ ] **Each language is described fairly.** Kotlin and TypeScript (strict) catch a lot at
      compile time; PHP arrays keep order; Python's dict is ordered. When unsure, run it.
- [ ] **Gotcha kind matches what really happens**, and each language's status is its real run.
      The extract checks both; the `says` lines are yours to keep true.

## Truth
- [ ] **Every claim about output, a message or behaviour is backed by a program on the page**,
      or by an official doc you opened and linked. Not "I remember that…". Two pilot sentences
      were wrong until the runs said so (Kotlin's unused-variable warning; PHP's uninitialized
      array property).
- [ ] **The platform is named.** Outputs come from Linux on ARM64, Go 1.27.5. Anything that
      depends on the machine or the run (map order, goroutine numbers, addresses, timings)
      says so.
- [ ] **No hype and no invented numbers** ("90% of Go code", "10x faster").
- [ ] **Words that overclaim are checked:** "always", "never", "only", "every", "safe",
      "zero-cost". Qualify or prove.
- [ ] **Re-read the generated output** in `website/src/data/lessons/<id>.json` after every
      change, and compare it with the sentence beside it.

## Craft
- [ ] **Outputs are labelled**: `fmt.Println("len:", len(m))`, so a reader can match output to code.
- [ ] **Each diagram is backed by a program** that prints the same facts.
- [ ] **Each snippet shows one idea.** Use the markers: `.fail.go`, `.panic.go`,
      `.deadlock.go`, `.race.go`, `.racefree.go`, `.vet.go`, `.go121.go`.
- [ ] **At least one snippet that won't build, one that panics**, and, where the topic has
      goroutines, one race run with `-race` and its race-free fix.
- [ ] **Exercises** (2–3): a starter that builds and fails its tests with
      `panic("TODO: a hint")`; a solution that passes; tests that include the case people get
      wrong (empty input, nil, non-English text, zero).
- [ ] **"Read more"** links to the exact pkg.go.dev pages, the spec section, the Go blog or
      Effective Go. Every link returns 200.
- [ ] **Conversational voice**, as in `19-goroutines` (see rule 6 of CONTRIBUTING-CONTENT.md):
      plain words, a picture before a hard term, "you" and "let's". Explain a term the first
      time. Say what a thing is *for*, not only what it is.
- [ ] Every `.go` file is gofmt-clean and vet-clean (the extract checks; `bun run gofmt` fixes
      formatting).

## Review loop
1. Write the lesson (one agent per lesson folder).
2. `cd website && bun run extract --only lessons`: 0 problems; read the notes.
3. Fact-check: open every linked source, run every disputed claim.
4. Two reader reviews, chosen for the topic (Java and Python for interfaces; C and Python for pointers).
5. Revise.
6. Read the built page and screenshot it as 2–3 languages.

**Only the person integrating runs `astro build`.** Parallel builds share `.astro/` and corrupt
each other. Writers run the extract and read the JSON.
