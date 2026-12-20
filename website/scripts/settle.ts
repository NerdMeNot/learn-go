/**
 * Keeping the committed output when a re-run differs only by noise.
 *
 * Freshness (.github/workflows/freshness.yml) re-runs every program and fails if any shown
 * output changed. Many outputs change on every run without anything having happened: a
 * goroutine's number or a heap address in a stack trace, how long a test took, the order a
 * race report lists its two accesses in, and everything in a step the page already marks as
 * varying (timings, map iteration order, data races). If those reached the diff, the job
 * would fail every week and nobody would read it.
 *
 * So when the extract writes a lesson's or a guide's JSON, it settles each output against
 * the one already on disk: a step marked `varies` keeps its committed run (the page says
 * the output is one run of many, and its exit code too while it still passes or fails the
 * same way), and any other output keeps its committed text if the two are the same once the
 * noise below is set aside. What is left in the diff is a real change: a new compiler
 * message, a runtime that words a panic differently, a tool's new version.
 *
 * One thing counts differently in Freshness itself (`--fresh --check`): a program seen to
 * vary for the first time, whose output still matches the committed one, is not marked. Which
 * goroutine programs happen to differ between their two runs changes from week to week, and
 * a new mark on unchanged output would fail the job with nothing to review.
 *
 * None of this touches the checks: whether a program compiles, panics, races or passes
 * its tests is decided from the new run, before anything is settled.
 */

/** What the page shows: addresses (always 12 dots, so an 11-digit and a 12-digit address read the same), process and thread ids set to fixed values. */
export function normalise(out: string) {
  return out
    // Heap and stack addresses: 0xc000012345 in a trace or a race report.
    .replace(/0x[0-9a-f]{6,16}/g, () => '0x' + '·'.repeat(12))
    .replace(/==\d+==/g, '==1==')
    .replace(/\b(pid|tid)=\d+/g, '$1=1')
    .replace(/\/tmp\/job\/\w+\//g, '')
    .replace(/ \(BuildId: [0-9a-f]+\)/g, '')
}

/**
 * Output with what changes between two runs of the same program set aside, but in its own
 * order: two runs that agree here are "the same output". Used to decide whether a program
 * varies (map iteration order does count as varying, so lines are not sorted here).
 */
export function steady(out: string) {
  return normalise(out)
    // Goroutine numbers are handed out as goroutines start, and the runtime starts its own.
    .replace(/\b([Gg]oroutine) \d+\b/g, '$1 N')
    // Fatal errors name the OS thread (m=5) a goroutine ran on.
    .replace(/\b(m|mp|gp)=(\d+|0x[·0-9a-f]+)/g, '$1=N')
    // Durations: Go's "ok example 0.003s", "--- FAIL: TestX (0.00s)", "took 1.2ms".
    .replace(/\b\d{2}:\d{2}:\d{2}\.\d+\b/g, 'T')
    .replace(/\b\d+(?:\.\d+)?\s?(?:ns|µs|us|ms|s)\b/g, 'T')
    .replace(/\bduration_ms [\d.]+/g, 'duration_ms T')
    .replace(/\/tmp\/\.tmp\w+/g, '/tmp/.tmp')
    // go test: a fuzz run's progress lines and the file names of what it found, and a
    // benchmark's iteration count and the GOMAXPROCS suffix on its name.
    .replace(/^fuzz: elapsed: .*$/gm, 'fuzz: elapsed: …')
    .replace(/\b(testdata\/fuzz\/\w+\/|-run=\w+\/)[0-9a-f]{16}\b/g, '$1H')
    .replace(/^(Benchmark\S*?)(-\d+)?\s+\d+\s/gm, '$1 N ')
    // Its columns are padded to the width of the numbers, which changes with them.
    .replace(/^Benchmark.*$/gm, l => l.replace(/\s+/g, ' '))
}

/** Output with everything that changes from run to run removed, for comparing two runs. */
export function quiet(out: string) {
  return steady(out)
    // When a log line was written: a date followed by a time of day. A date on its own stays.
    .replace(/\b\d{4}[-/]\d{2}[-/]\d{2}[T ](?:T\b|\d{2}:\d{2}:\d{2}(?:[.,]\d+)?)(?:Z\b| UTC\b| ?[+-]\d{2}:?\d{2}\b)?/g, 'DATETIME')
    // Redis puts the process id before its date, PostgreSQL after it.
    .replace(/^\d+:([CMSX]) \d{1,2} [A-Z][a-z]{2} \d{4} \S+/gm, 'N:$1 DATETIME')
    .replace(/DATETIME \[\d+\]/g, 'DATETIME [N]')
    .replace(/\brequest id: \w+/g, 'request id: N')
    .replace(/-test\.shuffle \d+/g, '-test.shuffle N')
    .replace(/\bafter \d+ milliseconds\b/g, 'after N milliseconds')
    .replace(/\(built: [^)]*\)/g, '(built: DATE)')
    .replace(/\btime="\d+\.\d+"/g, 'time="T"')
    // Temporary folders end in a random number.
    .replace(/(\/tmp\/[A-Za-z_.-]+)\d{6,}/g, '$1N')
    // go-cmp pads its diffs with non-breaking or plain spaces, chosen at random, on purpose.
    .replace(/\u00a0/g, ' ')
    // Bash names the process that crashed by its id.
    .replace(/^(bash: line \d+:) +\d+ /gm, '$1 N ')
    // encoding/json words this one two ways, chosen at random, so that nobody depends on it.
    .replace(/\bjson: (?:unable to|cannot) /g, 'json: cannot ')
    .replace(/"ts":\d+\.\d+/g, '"ts":N')
    // `ls -l` dates.
    .replace(/\b(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) [ \d]\d \d{2}:\d{2}\b/g, 'DATETIME')
    // Ports the system picks for a test server.
    .replace(/\b127\.0\.0\.1:(?:3[2-9]\d{3}|[45]\d{4}|6[0-5]\d{3})\b/g, '127.0.0.1:PORT')
    // Argument values in a stack frame, short ones included.
    .replace(/^\S+\(.*0x.*\)$/gm, frame => frame.replace(/0x[·0-9a-f]+/g, '0x·'))
    .split('\n')
    // Upgrade notices depend on the day, not on the program.
    .filter(l => !/^\[notice\] /.test(l))
    // Goroutines, parallel tests and maps print in an order that changes between runs, and a
    // race report may name either access first.
    .sort()
    .join('\n')
}

// The race detector reports however many races it happens to catch, in any order, so two race
// reports say the same thing to a reader.
const sameRace = (a: string, b: string) => a.includes('WARNING: DATA RACE') && b.includes('WARNING: DATA RACE')

const OUTPUT_KEYS = new Set(['out', 'error', 'warnings', 'vet'])
const FRESHNESS = process.argv.includes('--fresh') && process.argv.includes('--check')

/**
 * `fresh`, with each output field replaced by the one in `committed` when the two differ only
 * by noise (or the step is marked as varying). Walks objects and arrays in step.
 */
export function settle(committed: unknown, fresh: unknown): unknown {
  if (Array.isArray(fresh)) return Array.isArray(committed) ? fresh.map((v, i) => settle(committed[i], v)) : fresh
  if (!fresh || typeof fresh !== 'object' || !committed || typeof committed !== 'object') return fresh
  const c = committed as Record<string, unknown>
  const f = fresh as Record<string, unknown>
  // Settling keeps a committed run only for the same program. If the code changed, the new run
  // is the truth for it, whatever the noise rules say (and even if the step is marked varying).
  if (typeof f.code === 'string' && typeof c.code === 'string' && f.code !== c.code) return fresh
  // Once a run has been seen to vary, it varies: a later pair of runs that happened to agree
  // (two maps that came out in the same order) does not make it stable.
  const unmarked = FRESHNESS && f.varies === true && c.varies !== true &&
    [...OUTPUT_KEYS].every(k => typeof f[k] !== 'string' || typeof c[k] !== 'string' || quiet(c[k] as string) === quiet(f[k] as string))
  const varies = !unmarked && (f.varies === true || c.varies === true)
  const out: Record<string, unknown> = {}
  for (const [k, v] of Object.entries(f)) {
    const old = c[k]
    if (OUTPUT_KEYS.has(k) && typeof v === 'string' && typeof old === 'string') out[k] = varies || quiet(old) === quiet(v) || sameRace(old, v) ? old : v
    // A varying step may fail with a different code (a race report's 66, a panic's 2).
    // Whether it passed or failed is what the page claims, and that was checked on the new run.
    else if (k === 'exit' && varies && typeof v === 'number' && typeof old === 'number' && (v === 0) === (old === 0)) out[k] = old
    // A recorded step's frames and gauges are timings: they stay with the committed `out` they belong to.
    else if ((k === 'frames' || k === 'gauges') && varies && old !== undefined) out[k] = old
    else out[k] = settle(old, v)
  }
  if (varies) out.varies = true
  if (unmarked) delete out.varies
  return out
}
