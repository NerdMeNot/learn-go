/**
 * Runs every program in lessons/ (and every session in guides/) and writes what the site shows.
 *
 *     bun run extract            # run what changed, reuse the rest from the cache
 *     bun run extract --fresh    # ignore the cache and run everything again
 *     bun run extract --check    # fail if any claim a lesson makes is false
 *     bun run extract --only lessons | --only guide:<id>
 *     bun run extract --only lesson:<folder>      # check one lesson; writes nothing in the repo
 *     bun run extract --only guides [--quarter 0..3] [--shard k/n]   # how freshness.yml splits them
 *
 * Nothing on the site is typed by hand. A lesson folder holds prose (lesson.yaml, lesson.mdx)
 * and source files. This script builds and runs each file inside the runner image
 * (tools/runner), with every toolchain pinned, and writes the outputs, panics, race reports
 * and compiler errors to src/data/. It also checks every claim a lesson makes: that a gotcha
 * said to panic really panics, that a race is really reported under -race, that a "wrong"
 * program really prints something other than what it seems to say, that its fix runs clean,
 * that "fails in Python" really fails. A false claim fails the extract.
 *
 * Results are cached in src/data/runs.json by a hash of (runner, language, mode, code), so
 * only changed programs run again. The cache is committed: a fresh clone builds the site
 * without Docker.
 */

import { $ } from 'bun'
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { normalise, settle, steady } from './settle'
import { loadGuides, writeGuide } from './guides.ts'
import { KIND, OTHERS, commandFor, type Kind, type Lang, type Mode, type Status } from '../src/lib/langs.ts'
import { canonical, isRuntime, messagesIn, noteFor } from '../src/lib/errors.ts'

const HERE = import.meta.dir
const REPO = join(HERE, '..', '..')
const LESSONS = join(REPO, 'lessons')
const DATA = join(HERE, '..', 'src', 'data')
const CACHE_FILE = join(DATA, 'runs.json')
const IMAGE = 'learngo-runner:dev'
const RUNNER_DIR = join(REPO, 'tools', 'runner')
// run.py is mounted rather than baked in, so changing how a language runs does not need an
// image rebuild. Its hash is part of every cache key either way.
// seccomp=unconfined lets ThreadSanitizer switch off address randomisation (setarch -R).
// linux/arm64, always: some outputs depend on the CPU (C's `char` is unsigned on ARM and
// signed on x86; Go's stack traces show arm64 offsets), so every run, local or CI, is on ARM.
const DOCKER_ARGS = [
  '--platform', 'linux/arm64',
  '--security-opt', 'seccomp=unconfined',
  // The stack limit is the machine's, and PHP prints it in its recursion error: Docker Desktop
  // gives 8 MB and GitHub's runners 16 MB, so it is set here.
  '--ulimit', 'stack=8388608:-1',
  // The same for open files, which Redis mentions as it starts when the limit is low.
  '--ulimit', 'nofile=1024:524288',
  // RUNNER_CPUSET=0,1 runs on two CPUs, like GitHub's ARM runners for a private repo.
  ...(process.env.RUNNER_CPUSET ? ['--cpuset-cpus', process.env.RUNNER_CPUSET] : []),
  '-v', `${join(RUNNER_DIR, 'run.py')}:/opt/runner/run.py:ro`,
  // The libraries' health check asks the GitHub API about each repository; without a token that
  // is 60 requests an hour, shared by everything on the machine. A GITHUB_TOKEN in the
  // environment (CI's, or `GITHUB_TOKEN=$(gh auth token) bun run extract`) is passed through by
  // name only: it is not part of any cache key and never appears in output. Only the sessions that
  // run that check get it (TOKEN_ARGS): the others run third-party programs, some of which would
  // use a token they found.
]
const TOKEN_ARGS = process.env.GITHUB_TOKEN ? ['-e', 'GITHUB_TOKEN'] : []
const asksGitHub = (j: { files: Record<string, string> }) => !!j.files['main.go']?.includes('api.github.com')

const argv = process.argv.slice(2)
const args = new Set(argv)
const FRESH = args.has('--fresh')
// --only lessons | guides | guide:<id> : run and write just that part. Guides keep their cache
// in their own file, so runs for different guides can happen at the same time.
const flag = (name: string) => (argv.includes(name) ? argv[argv.indexOf(name) + 1] ?? '' : undefined)
const ONLY = flag('--only')
const QUARTER = flag('--quarter')
const SHARD = flag('--shard')
// lesson:<folder> runs and checks one lesson, one container at a time, and writes its data to a
// temporary folder, so several can be worked on at once.
const ONE = ONLY?.startsWith('lesson:') ? ONLY.slice(7) : undefined
const doLessons = !ONLY || ONLY === 'lessons' || !!ONE
const guideFilter = (id: string) =>
  !ONLY || ONLY === `guide:${id}` || (ONLY === 'guides' && picked.has(id))

// A mistyped flag must not look like a clean run of nothing.
function usage(why: string): never {
  console.error(why)
  process.exit(2)
}
if (ONLY !== undefined && ONLY !== 'lessons' && ONLY !== 'guides'
  && !(ONLY.startsWith('guide:') && existsSync(join(REPO, 'guides', ONLY.slice(6), 'guide.yaml')))
  && !(ONE && existsSync(join(LESSONS, ONE, 'lesson.yaml'))))
  usage(`--only ${ONLY}: want lessons, guides, or guide:<id> for a folder in guides/`)
if ((QUARTER !== undefined || SHARD !== undefined) && ONLY !== 'guides') usage('--quarter and --shard go with --only guides')
if (QUARTER !== undefined && !/^[0-3]$/.test(QUARTER)) usage(`--quarter ${QUARTER}: want 0, 1, 2 or 3`)
const [shard, shards] = (SHARD ?? '1/1').split('/').map(Number)
if (!(Number.isInteger(shards) && Number.isInteger(shard) && shard >= 1 && shard <= shards)) usage(`--shard ${SHARD}: want k/n with 1 <= k <= n`)

// The cache key includes a hash of the runner itself, so changing a toolchain version or how
// a language is built re-runs everything. Comments are left out of the hash, so explaining
// the Dockerfile better does not re-run every program. Lines of run.py tagged `hash-exempt`
// add a capability without touching how an existing program runs, so they stay out too.
const dockerfile = readFileSync(join(RUNNER_DIR, 'Dockerfile'), 'utf8').split('\n').filter(l => !/^\s*#/.test(l)).join('\n')
const runPy = readFileSync(join(RUNNER_DIR, 'run.py'), 'utf8').split('\n').filter(l => !l.includes('hash-exempt')).join('\n')
const RUNNER_HASH = sha(dockerfile + runPy)

function sha(s: string) {
  return createHash('sha256').update(s).digest('hex').slice(0, 16)
}

// ---------------------------------------------------------------- reading lessons

type Job = { key: string; lang: Lang; mode?: Mode; code: string; files?: Record<string, string>; args?: string[]; hash: string }
type Result = {
  key: string; compiled: boolean; compile_out: string; exit?: number | null; out?: string
  timed_out?: boolean; stable?: boolean; out_2?: string; exit_2?: number | null; runner_error?: string; seconds?: number
  gofmt?: string[]; vet_ok?: boolean; vet_out?: string; staticcheck_ok?: boolean; staticcheck_out?: string
}

const FILE: Record<Lang, string> = {
  go: 'main.go', python: 'main.py', typescript: 'main.ts', ruby: 'main.rb', php: 'main.php',
  java: 'Main.java', kotlin: 'Main.kt', csharp: 'Program.cs', c: 'main.c', cpp: 'main.cpp',
}
/** Languages with no build step: a program they refuse is one that fails when run. */
const DYNAMIC = new Set<Lang>(['python', 'ruby', 'php'])

const read = (p: string) => (existsSync(p) ? readFileSync(p, 'utf8') : undefined)

const jobs: Job[] = []
function job(key: string, lang: Lang, code: string, mode?: Mode, files?: Record<string, string>, args?: string[]): Job {
  // `args` joins the hash only when given, so the keys of every other job stay as they were.
  const parts = [RUNNER_HASH, lang, mode ?? '', files ? JSON.stringify(files) : code, ...(args ? [JSON.stringify(args)] : [])]
  const j = { key, lang, mode, code, files, args, hash: sha(parts.join('\0')) }
  jobs.push(j)
  return j
}

/** Words of prose in an MDX file: code fences, tags, table rules and URLs don't count. */
function proseWords(mdx: string) {
  const text = mdx
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/<Memory[\s\S]*?\/>/g, ' ')
    .replace(/<[^>]+>/g, ' ')
    .replace(/\]\([^)]*\)/g, ' ')
    .replace(/^\|?[-| :]+\|?$/gm, ' ')
    .replace(/[|#*`>_-]/g, ' ')
  return text.split(/\s+/).filter(w => /\w/.test(w)).length
}
const WORD_LIMIT = 4000

const SNIPPET_EXT: Record<string, Lang> = { go: 'go', py: 'python', ts: 'typescript', rb: 'ruby', php: 'php', java: 'java', kt: 'kotlin', cs: 'csharp', c: 'c', cpp: 'cpp' }
/** The language of a snippet file, from its extension. */
const snippetLang = (file: string): Lang | undefined => SNIPPET_EXT[file.split('.').pop() ?? '']
/** The markers between the name and the extension: `nil-map.panic.go` -> ['panic']. */
const snippetTokens = (file: string): string[] => file.split('.').slice(1, -1)
/** How the runner runs a snippet, from its markers. */
function snippetMode(file: string): Mode | undefined {
  const t = snippetTokens(file)
  if (t.includes('race') || t.includes('racefree')) return 'race'
  if (t.includes('go121')) return 'go121'
  if (t.includes('vet')) return 'vet'
  if (t.includes('asan')) return 'asan'
  if (t.includes('tsan')) return 'tsan'
}

// ---------------------------------------------------------------- test snippets
// A test snippet is a package with its tests, run with `go test`: either a pair in snippets/,
// `name.go` + `name_test.go` (markers go in the name: `double.fail.go` + `double.fail_test.go`),
// or a folder `snippets/name/` holding .go files and, if it likes, a testdata/ corpus.
// The page refers to a pair by its test file (`double.fail_test.go`) and to a folder by its name.
// Markers: fail (a test fails: exit 1 and `--- FAIL`), race (-race reports a race), racefree
// (-race, clean), go121 (Go 1.21.13), vet (go vet must report something), and the flag
// shortcuts v (-v), cover (-cover) and bench (-bench=. -run=^$). lesson.yaml's
// `test_flags: { <key>: [...] }` adds any other flags, such as `-fuzz=FuzzX -fuzztime=2s`.
const TEST_FLAGS: Record<string, string[]> = { v: ['-v'], cover: ['-cover'], bench: ['-bench=.', '-run=^$'], race: ['-race'], racefree: ['-race'] }
/** The markers of a test snippet's key: `double.fail_test.go` -> ['fail'], `reverse.v` -> ['v']. */
const testTokens = (key: string) => key.replace(/_test\.go$/, '').split('.').slice(1)
function walkDir(dir: string, base = dir, out: Record<string, string> = {}) {
  for (const name of readdirSync(dir).filter(f => !f.startsWith('.')).sort()) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) walkDir(p, base, out)
    else out[p.slice(base.length + 1)] = readFileSync(p, 'utf8')
  }
  return out
}
/** Files in the order a page shows them: the package, then its tests, then testdata. */
const fileOrder = (f: string) => (f.startsWith('testdata/') ? 2 : f.endsWith('_test.go') ? 1 : 0)
function testSnippets(dir: string) {
  const all = existsSync(dir) ? readdirSync(dir).filter(f => !f.startsWith('.')).sort() : []
  const found: Record<string, Record<string, string>> = {}
  const used = new Set<string>()
  for (const f of all) {
    const p = join(dir, f)
    if (statSync(p).isDirectory()) { found[f] = walkDir(p); used.add(f); continue }
    const m = f.match(/^(.*)_test\.go$/)
    if (m && all.includes(`${m[1]}.go`)) {
      const plain = m[1].split('.')[0]
      found[f] = { [`${plain}.go`]: readFileSync(join(dir, `${m[1]}.go`), 'utf8'), [`${plain}_test.go`]: readFileSync(p, 'utf8') }
      used.add(f); used.add(`${m[1]}.go`)
    }
  }
  return { found, used }
}

const lessonDirs = readdirSync(LESSONS).filter(d => /^\d\d[a-z]?-/.test(d) && (!ONE || d === ONE)).sort()
const lessons = lessonDirs.map((dir, rank) => {
  const base = join(LESSONS, dir)
  const doc: any = Bun.YAML.parse(readFileSync(join(base, 'lesson.yaml'), 'utf8'))
  // Lesson numbers come from position in the folder order, not from a number in the YAML, so
  // folders can leave gaps for lessons not written yet without the site showing them.
  doc.order = rank + 1
  const id = dir.replace(/^\d\d[a-z]?-/, '')
  const program: Partial<Record<Lang, Job>> = {}
  for (const lang of ['go', ...OTHERS] as Lang[]) {
    const code = read(join(base, FILE[lang]))
    if (code) program[lang] = job(`${id}/program/${lang}`, lang, code)
  }
  // A lesson about testing shows a test as its Go program: main.go and main_test.go, run with
  // `go test` and lesson.yaml's `test_flags: { main: [...] }` (default -v).
  const mainTest = read(join(base, 'main_test.go'))
  if (program.go && mainTest) {
    jobs.splice(jobs.indexOf(program.go), 1)
    program.go = job(`${id}/program/go`, 'go', mainTest, 'gotest', { 'main.go': program.go.code, 'main_test.go': mainTest }, doc.test_flags?.main ?? ['-v'])
  }
  let gotcha: any
  if (doc.gotcha) {
    const g = join(base, 'gotcha')
    const kind: Kind = doc.gotcha.kind
    const goMode: Mode | undefined = kind === 'race' ? 'race' : kind === 'vet' ? 'vet' : doc.gotcha.mode
    const langs: Partial<Record<Lang, Job>> = {}
    for (const lang of OTHERS) {
      const code = read(join(g, FILE[lang]))
      if (code) langs[lang] = job(`${id}/gotcha/${lang}`, lang, code, doc.gotcha.langs?.[lang]?.mode)
    }
    const main = read(join(g, 'main.go'))
    const fixed = read(join(g, 'fixed.go'))
    gotcha = {
      go: main ? job(`${id}/gotcha/go`, 'go', main, goMode) : undefined,
      fixed: fixed ? job(`${id}/gotcha/fixed`, 'go', fixed, goMode) : undefined,
      langs,
    }
  }
  const faq = (doc.faq ?? []).map((_: any, i: number) => {
    const d = join(base, `faq-${i + 1}`)
    const bad = read(join(d, 'bad.go'))
    const good = read(join(d, 'main.go'))
    return {
      bad: bad ? job(`${id}/faq-${i + 1}/bad`, 'go', bad) : undefined,
      good: good ? job(`${id}/faq-${i + 1}/good`, 'go', good) : undefined,
    }
  })
  // Layers 2 and 3 (lesson.mdx): every snippet and exercise is a real program. See lessons/README.md
  // for the markers (`.fail`, `.panic`, `.deadlock`, `.race`, `.racefree`, `.vet`, `.go121`, ...).
  // Hidden files (an editor's swap file, macOS's ._ files) are never programs.
  const list = (sub: string) => (existsSync(join(base, sub)) ? readdirSync(join(base, sub)).filter(f => !f.startsWith('.')).sort() : [])
  const tested = testSnippets(join(base, 'snippets'))
  const tests = Object.fromEntries(Object.entries(tested.found).map(([key, files]) => {
    const t = testTokens(key)
    const args = [...t.flatMap(k => TEST_FLAGS[k] ?? []), ...(doc.test_flags?.[key] ?? [])]
    const shown = Object.keys(files).sort((a, b) => fileOrder(a) - fileOrder(b) || a.localeCompare(b))
    const code = files[shown.find(f => f.endsWith('_test.go')) ?? shown[0]]
    return [key, { job: job(`${id}/snippets/${key}`, 'go', code, t.includes('go121') ? 'gotest121' : 'gotest', files, args), shown }]
  }))
  const snippets = Object.fromEntries(list('snippets').filter(f => snippetLang(f) && !tested.used.has(f)).map(f =>
    [f, job(`${id}/snippets/${f}`, snippetLang(f)!, read(join(base, 'snippets', f))!, snippetMode(f))] as const))
  // Exercises: exercises/<name>.go (the starter), <name>.solution.go, and <name>_test.go, which
  // both are tested with. The starter must build and fail its tests; the solution must pass them.
  const exFiles = list('exercises')
  const exercises = Object.fromEntries(exFiles.filter(f => f.endsWith('.go') && !f.endsWith('.solution.go') && !f.endsWith('_test.go')).map(f => {
    const name = f.replace(/\.go$/, '')
    const starter = read(join(base, 'exercises', f))!
    const solution = read(join(base, 'exercises', `${name}.solution.go`))
    const test = read(join(base, 'exercises', `${name}_test.go`))
    const files = (code: string) => ({ [`${name}.go`]: code, [`${name}_test.go`]: test ?? '' })
    return [name, {
      starter: job(`${id}/exercises/${name}`, 'go', starter, 'test', files(starter)),
      solution: solution ? job(`${id}/exercises/${name}.solution`, 'go', solution, 'test', files(solution)) : undefined,
      test,
    }]
  }))
  const mdx = existsSync(join(base, 'lesson.mdx'))
  return { id, dir, doc, program, gotcha, faq, snippets, tests, exercises, mdx, words: mdx ? proseWords(read(join(base, 'lesson.mdx'))!) : 0 }
})

/** The guides an `--only guides` run takes. */
function pickGuides() {
  const root = join(REPO, 'guides')
  let ids = readdirSync(root).filter(id => existsSync(join(root, id, 'guide.yaml'))).sort()
  // A guide's quarter comes from its name alone, so it stays put as others are added.
  if (QUARTER !== undefined) ids = ids.filter(id => parseInt(sha(id).slice(0, 8), 16) % 4 === Number(QUARTER))
  // Longest first into the lightest shard, by the time each took when it was last recorded.
  const seconds = (id: string) => {
    const f = join(DATA, 'guides', `${id}.runs.json`)
    return existsSync(f) ? Object.values<any>(JSON.parse(readFileSync(f, 'utf8'))).reduce((t, r) => t + (r.seconds ?? 0), 0) : 0
  }
  const bins = Array.from({ length: shards }, () => ({ total: 0, ids: [] as string[] }))
  for (const g of ids.map(id => ({ id, s: seconds(id) })).sort((a, b) => b.s - a.s || a.id.localeCompare(b.id))) {
    const bin = bins.reduce((x, y) => (y.total < x.total ? y : x))
    bin.total += g.s
    bin.ids.push(g.id)
  }
  return new Set(bins[shard - 1].ids)
}
const picked = ONLY === 'guides' ? pickGuides() : new Set<string>()

const guides = loadGuides(join(REPO, 'guides'), s => sha(RUNNER_HASH + s), guideFilter)
if (!doLessons) jobs.length = 0
const sessionJobs = guides.flatMap(g => Object.values(g.jobs))

// ---------------------------------------------------------------- running

const readJson = (p: string) => (!FRESH && existsSync(p) ? JSON.parse(readFileSync(p, 'utf8')) : {})
const guideCacheFile = (id: string) => join(DATA, 'guides', `${id}.runs.json`)
const cache: Record<string, Result> = doLessons ? readJson(CACHE_FILE) : {}
const guideCache: Record<string, any> = {}
for (const g of guides) Object.assign(guideCache, readJson(guideCacheFile(g.id)))
// A session marked `external` needs something this script cannot give it (a binary that is not in
// the runner image) and has a script of its own. Its recorded run stands, even with --fresh.
const external = new Set(guides.flatMap(g => Object.entries(g.jobs).filter(([n]) => g.doc.sessions[n].external).map(([, j]) => j.key)))
if (FRESH) for (const g of guides) {
  const f = guideCacheFile(g.id)
  if (!existsSync(f)) continue
  for (const [key, r] of Object.entries(JSON.parse(readFileSync(f, 'utf8')))) if (external.has(key)) guideCache[key] = r
}
const sortObj = (o: object) => JSON.stringify(Object.fromEntries(Object.entries(o).sort()), null, 1) + '\n'
function saveCaches() {
  if (ONE) return
  mkdirSync(join(DATA, 'guides'), { recursive: true })
  if (doLessons) writeFileSync(CACHE_FILE, sortObj(cache))
  for (const g of guides) {
    const keys = new Set(Object.values(g.jobs).map(j => j.key))
    writeFileSync(guideCacheFile(g.id), sortObj(Object.fromEntries(Object.entries(guideCache).filter(([k]) => keys.has(k)))))
  }
}
const todo = [...new Map(jobs.filter(j => !cache[j.hash]).map(j => [j.hash, j])).values()]
// An external session with no recorded run is left out here and reported as "not run".
const sessionTodo = [...new Map(sessionJobs.filter(j => !guideCache[j.key] && !external.has(j.key)).map(j => [j.key, j])).values()]

if (todo.length || sessionTodo.length) {
  const docker = await $`docker image inspect ${IMAGE}`.quiet().nothrow()
  if (docker.exitCode !== 0) {
    console.error(`${todo.length} programs and ${sessionTodo.length} sessions need running, but the runner image is missing.`)
    console.error(`Build it:  docker build -t ${IMAGE} tools/runner`)
    process.exit(1)
  }
  console.log(`running ${todo.length} programs and ${sessionTodo.length} sessions (${jobs.length - todo.length + sessionJobs.length - sessionTodo.length} cached)`)
  const run = async (batch: object[], extra: string[] = []) => {
    const p = Bun.spawn(['docker', 'run', '-i', '--rm', ...DOCKER_ARGS, ...extra, IMAGE], {
      stdin: new Blob([JSON.stringify(batch)]), stdout: 'pipe', stderr: 'inherit',
    })
    const text = await new Response(p.stdout).text()
    if ((await p.exited) !== 0) throw new Error('runner failed')
    for (const r of JSON.parse(text) as any[]) {
      if (r.runner_error) console.error(`${r.key}: ${r.runner_error}`)
      ;(r.steps ? guideCache : cache)[r.key] = r
    }
    // Save as we go: a later batch failing should not throw away finished work.
    saveCaches()
  }
  // Languages in separate batches keep each container's compiler caches warm; long batches
  // are cut so three containers can share the work.
  const batches: object[][] = []
  for (const list of Object.values(Object.groupBy(todo, j => j.lang))) {
    const all = list!.map(j => ({ key: j.hash, lang: j.lang, mode: j.mode, code: j.code, files: j.files, args: j.args }))
    for (let i = 0; i < all.length; i += 40) batches.push(all.slice(i, i + 40))
  }
  // Guide sessions run on their own first, never beside another batch, and each guide gets a
  // container to itself: a database or a server that one guide leaves behind changes what the
  // next one sees.
  // A session with `memory:` gets a container of its own with that limit and no swap, so a
  // program that outgrows it is really OOM-killed.
  const waiting = new Set(sessionTodo.filter(j => !j.memory).map(j => j.key))
  for (const g of guides) {
    const mine = Object.values(g.jobs).filter(j => waiting.delete(j.key))
    for (const [list, extra] of [[mine.filter(j => !asksGitHub(j)), []], [mine.filter(asksGitHub), TOKEN_ARGS]] as const) {
      if (list.length) await run(list.map(({ dir, ...j }) => j), extra)
    }
  }
  for (const { dir, memory, ...j } of sessionTodo.filter(j => j.memory)) await run([j], ['--memory', memory!, '--memory-swap', memory!])
  const queue = [...batches]
  await Promise.all((ONE ? [0] : [0, 1, 2]).map(async () => { while (queue.length) await run(queue.shift()!) }))
} else {
  console.log(`all ${jobs.length} programs cached`)
}

// Drop entries nothing refers to any more, so the committed cache does not grow forever.
const live = new Set(jobs.map(j => j.hash))
if (doLessons) for (const k of Object.keys(cache)) if (!live.has(k)) delete cache[k]
saveCaches()

// ---------------------------------------------------------------- checking claims

const problems: string[] = []
const notes: string[] = []
const R = (j: Job) => cache[j.hash]
const indent = (s: string) => s.replace(/\n+$/, '').split('\n').map(l => '      ' + l).join('\n')
const trimEnd = (s: string) => s.replace(/\n+$/, '')

/** Same output on every run, once addresses, goroutine numbers and timings are set aside? */
const stable = (r: Result) => r.stable !== false || (steady(r.out ?? '') === steady(r.out_2 ?? '') && (r.exit === r.exit_2))

const PANICKED = /^(panic: |fatal error: )/m
const DEADLOCK = /^fatal error: all goroutines are asleep - deadlock!/m
const RACE = /WARNING: DATA RACE/

/** What a Go run did, in one word. */
function goOutcome(r: Result): 'compile' | 'hang' | 'deadlock' | 'race' | 'panic' | 'ok' | 'exit' {
  if (!r.compiled) return 'compile'
  if (r.timed_out) return 'hang'
  const out = r.out ?? ''
  if (DEADLOCK.test(out)) return 'deadlock'
  if (RACE.test(out)) return 'race'
  if (r.exit === 2 && PANICKED.test(out)) return 'panic'
  return r.exit === 0 ? 'ok' : 'exit'
}
const describe = (r: Result) => (r.compiled ? `ran (exit ${r.exit}${r.timed_out ? ', timed out' : ''}):\n${indent(r.out ?? '')}` : `did not compile:\n${indent(r.compile_out)}`)

/** Checks every shown Go program must pass, whatever it is meant to do: gofmt-clean, and vet-clean unless vet is the point. */
function goHygiene(j: Job, { vet = true } = {}) {
  const r = R(j)
  if (!r || r.runner_error) return
  if (r.gofmt?.length) problems.push(`${j.key}: not gofmt-clean (${r.gofmt.join(', ')}): run gofmt -w on it`)
  if (vet && r.compiled && r.vet_ok === false) problems.push(`${j.key}: go vet reports:\n${indent(r.vet_out ?? '')}`)
}

/** A program that must build and run to completion. */
function ran(j: Job, what: string) {
  const r = R(j)
  if (!r) { problems.push(`${j.key}: no result`); return r }
  if (r.runner_error) problems.push(`${j.key}: runner error ${r.runner_error}`)
  else if (!r.compiled) problems.push(`${j.key}: ${what} does not compile:\n${indent(r.compile_out)}`)
  else if (r.timed_out) problems.push(`${j.key}: ${what} timed out`)
  else if (r.exit !== 0) problems.push(`${j.key}: ${what} exited with ${r.exit}:\n${indent(r.out ?? '')}`)
  else if (j.lang === 'go' && j.mode === 'race' && RACE.test(r.out ?? '')) problems.push(`${j.key}: ${what} has a data race:\n${indent(r.out ?? '')}`)
  if (j.lang === 'go') goHygiene(j)
  if (r.compiled && !stable(r)) notes.push(`${j.key}: output differs between runs (the page will say so)`)
  return r
}

/** A gotcha's Go code against its kind: the claim the page makes. */
function checkKind(j: Job, kind: Kind, g: any) {
  const r = R(j)
  if (!r || r.runner_error) return problems.push(`${j.key}: runner error ${r?.runner_error ?? 'no result'}`)
  const o = goOutcome(r)
  const out = r.out ?? ''
  const say = (why: string) => problems.push(`${j.key}: the gotcha says "${kind}" (${KIND[kind].goes}), but ${why}`)
  switch (kind) {
    case 'compile': if (r.compiled) say(`it compiles and ${describe(r)}`); break
    case 'panic': if (o !== 'panic') say(`it ${describe(r)}`); break
    case 'deadlock': if (o !== 'deadlock' || r.exit !== 2) say(`it ${describe(r)}`); break
    case 'race': if (o !== 'race') say(`-race reported no race; it ${describe(r)}`); break
    case 'wrong': {
      if (o !== 'ok') { say(`it ${describe(r)}`); break }
      if (typeof g.expected !== 'string') { say('lesson.yaml has no `expected:` (what the code seems to print) to compare with'); break }
      if (trimEnd(out).trim() === trimEnd(g.expected).trim()) say(`it prints exactly what \`expected\` says it seems to print:\n${indent(out)}`)
      break
    }
    case 'leak': {
      if (o !== 'ok' && o !== 'hang') say(`it ${describe(r)}`)
      if (!g.shows) say('lesson.yaml has no `shows:` (the goroutine counts the output must contain)')
      break
    }
    case 'vet': {
      if (!r.compiled) say(`it does not compile:\n${indent(r.compile_out)}`)
      else if (r.vet_ok !== false && r.staticcheck_ok !== false) say('neither go vet nor staticcheck reports anything')
      break
    }
    default: problems.push(`${j.key}: unknown gotcha kind "${kind}" (one of ${Object.keys(KIND).join(', ')})`)
  }
  // `shows:` is a pattern the real output (or, for compile and vet, the tool's message) must contain.
  if (g.shows) {
    const text = kind === 'compile' ? r.compile_out : kind === 'vet' ? `${r.vet_out ?? ''}${r.staticcheck_out ?? ''}` : out
    if (!new RegExp(g.shows, 'm').test(text)) problems.push(`${j.key}: \`shows: ${g.shows}\` is not in the real output:\n${indent(text)}`)
  }
  goHygiene(j, { vet: false })
}

/** Another language's run against the status lesson.yaml gives it. */
function checkStatus(j: Job, status: Status) {
  const r = R(j)
  if (!r || r.runner_error) return problems.push(`${j.key}: runner error ${r?.runner_error ?? 'no result'}`)
  const out = r.out ?? ''
  const ok = (() => {
    switch (status) {
      case 'refuses': return !r.compiled || (DYNAMIC.has(j.lang) && r.exit !== 0)
      case 'runs':
      case 'wrong': return r.compiled && r.exit === 0 && !r.timed_out
      case 'crash': return r.compiled && !r.timed_out && (r.exit !== 0 || /Sanitizer|Exception|Traceback|Segmentation|Fatal error|Unhandled/.test(out))
      case 'hangs': return r.compiled && r.timed_out === true
      case 'race': return r.compiled && (j.mode === 'tsan' ? /ThreadSanitizer/.test(out) : true)
      case 'none': return false
    }
  })()
  if (!ok) problems.push(`${j.key}: lesson says "${status}", but it ${describe(r)}`)
}

/** What a page shows for one program. */
function display(j: Job) {
  const r = R(j)
  if (!r) return { code: j.code }
  if (!r.compiled) return { code: j.code, error: normalise(trimEnd(r.compile_out)), cmd: commandFor(j.lang, j.mode, j.code) }
  // What the compiler printed on the way to a successful build: gcc's -Wall warnings, C#'s
  // and Kotlin's warnings. A reader running the command sees them, and some gotchas are
  // about exactly that warning.
  const warnings = j.lang !== 'go' && r.compile_out.trim() ? normalise(trimEnd(r.compile_out)) : undefined
  // go vet and staticcheck, when they had something to say.
  const vetText = j.lang === 'go' ? [r.vet_ok === false ? r.vet_out : '', r.staticcheck_ok === false ? r.staticcheck_out : ''].filter(Boolean).join('') : ''
  return {
    code: j.code, cmd: commandFor(j.lang, j.mode, j.code), warnings, vet: vetText ? normalise(trimEnd(vetText)) : undefined,
    out: normalise(r.out ?? ''), exit: r.exit, timed_out: r.timed_out || undefined, varies: !stable(r) || undefined,
  }
}

// ---------------------------------------------------------------- writing

const outDir = ONE ? join(tmpdir(), 'learngo-lesson', ONE) : join(DATA, 'lessons')
mkdirSync(outDir, { recursive: true })
const index: object[] = []
const wordCounts: string[] = []

for (const l of doLessons ? lessons : []) {
  for (const f of ['title', 'part', 'description', 'intro', 'notes']) if (!l.doc[f]) problems.push(`${l.id}: lesson.yaml has no ${f}`)
  const d = l.doc.description ?? ''
  if (d && (d.length < 70 || d.length > 160)) problems.push(`${l.id}: description is ${d.length} characters (want 70-160)`)
  if (!l.program.go) problems.push(`${l.id}: no main.go`)
  const program: Record<string, unknown> = {}
  for (const [lang, j] of Object.entries(l.program) as [Lang, Job][]) {
    ran(j, 'lesson program')
    program[lang] = display(j)
    if (j.mode === 'gotest') program[lang] = {
      ...display(j), files: ['main.go', 'main_test.go'].map(name => ({ name, code: j.files![name] })),
      cmd: `$ go test ${j.args!.join(' ')}`.trimEnd(),
    }
  }
  for (const lang of OTHERS) if (!l.doc.coming_from?.[lang]) notes.push(`${l.id}: no coming_from line for ${lang}`)

  let gotcha: any
  if (l.gotcha) {
    const g = l.doc.gotcha
    if (!g.kind || !(g.kind in KIND)) problems.push(`${l.id}: gotcha needs a kind, one of ${Object.keys(KIND).join(', ')}`)
    if (!l.gotcha.go) problems.push(`${l.id}: gotcha/main.go is missing`)
    else checkKind(l.gotcha.go, g.kind, g)
    if (!l.gotcha.fixed) problems.push(`${l.id}: gotcha/fixed.go is missing`)
    else {
      const fr = ran(l.gotcha.fixed, 'the fix')
      if (fr && g.kind === 'vet' && fr.staticcheck_ok === false) problems.push(`${l.gotcha.fixed.key}: the fix still has staticcheck findings:\n${indent(fr.staticcheck_out ?? '')}`)
      if (fr && g.kind === 'wrong' && typeof g.expected === 'string' && trimEnd(fr.out ?? '').trim() !== trimEnd(g.expected).trim())
        problems.push(`${l.gotcha.fixed.key}: the fix should print what \`expected\` says, but prints:\n${indent(fr.out ?? '')}`)
    }
    const langs: Record<string, unknown> = {}
    for (const lang of OTHERS) {
      const meta = g.langs?.[lang]
      const j = l.gotcha.langs[lang]
      if (!meta && !j) continue
      const status: Status = meta?.status ?? 'runs'
      if (j) checkStatus(j, status)
      else if (status !== 'none') problems.push(`${l.id}/gotcha/${lang}: status "${status}" but no ${FILE[lang]}: a claim about ${lang} needs a run`)
      if (!meta?.says) notes.push(`${l.id}/gotcha/${lang}: no \`says\` line`)
      langs[lang] = { status, mode: meta?.mode, says: meta?.says, ...(j ? display(j) : {}) }
    }
    const { langs: _, ...prose } = g
    gotcha = { ...prose, run: l.gotcha.go && display(l.gotcha.go), fixed: l.gotcha.fixed && display(l.gotcha.fixed), langs }
  }

  const faq = (l.doc.faq ?? []).map((f: any, i: number) => {
    const jf = l.faq[i]
    if (jf.bad) {
      const o = goOutcome(R(jf.bad))
      if (o === 'ok') problems.push(`${jf.bad.key}: bad.go is supposed to go wrong, but it runs cleanly`)
      goHygiene(jf.bad, { vet: false })
    }
    if (jf.good) ran(jf.good, 'the FAQ program')
    return { ...f, bad: jf.bad && display(jf.bad), good: jf.good && display(jf.good) }
  })

  const snippets: Record<string, unknown> = {}
  for (const [f, j] of Object.entries(l.snippets)) {
    const r = R(j)
    if (!r || r.runner_error) { problems.push(`${j.key}: runner error ${r?.runner_error ?? 'no result'}`); continue }
    const t = snippetTokens(f)
    const fail = (why: string) => problems.push(`${j.key}: ${why}; it ${describe(r)}`)
    if (j.lang === 'go') {
      const o = goOutcome(r)
      let continueHygiene = true
      if (t.includes('fail')) { if (r.compiled) fail('named .fail, but it compiles') }
      else if (t.includes('panic')) { if (o !== 'panic') fail('named .panic, so it must exit 2 with "panic:" or "fatal error:"') }
      else if (t.includes('deadlock')) { if (o !== 'deadlock') fail('named .deadlock, so it must print "all goroutines are asleep - deadlock!"') }
      else if (t.includes('race')) { if (o !== 'race') fail('named .race, so -race must report a data race') }
      else if (t.includes('vet')) { if (!r.compiled || (r.vet_ok !== false && r.staticcheck_ok !== false)) fail('named .vet, so go vet or staticcheck must report something') }
      else { ran(j, /^check-/.test(f) ? 'check' : 'snippet'); continueHygiene = false }
      if (continueHygiene && !t.includes('fail')) goHygiene(j, { vet: !t.includes('vet') })
    } else {
      // Another language. A build-less language's ".fail" is a program that raises.
      const failsAtRun = t.includes('fail') && DYNAMIC.has(j.lang)
      const failed = r.exit !== 0 || /Sanitizer|Exception|Traceback|Unhandled|Fatal error/.test(r.out ?? '')
      if (t.includes('fail') && !failsAtRun) { if (r.compiled) fail('named .fail, but it compiles') }
      else if (t.includes('crash') || t.includes('panic') || failsAtRun) { if (!r.compiled || !failed) fail(`named .${failsAtRun ? 'fail' : 'crash'}, so it must build and then fail`) }
      else ran(j, 'snippet')
    }
    snippets[f] = { ...display(j), lang: j.lang, mode: j.mode }
    // Output that differs between machines but not between two runs on one machine can't be
    // caught by running twice: lesson.yaml names it.
    if (l.doc.output_varies?.includes(f)) (snippets[f] as any).varies = true
  }

  // Test snippets: the outcome the name claims, checked against the real `go test` run.
  for (const [key, { job: j, shown }] of Object.entries(l.tests)) {
    const r = R(j)
    if (!r || r.runner_error) { problems.push(`${j.key}: runner error ${r?.runner_error ?? 'no result'}`); continue }
    const t = testTokens(key)
    const out = r.out ?? ''
    const fail = (why: string) => problems.push(`${j.key}: ${why}; it ${describe(r)}`)
    if (!r.compiled) fail('a test snippet must compile')
    else if (r.timed_out) fail('go test timed out')
    else if (t.includes('race')) { if (!RACE.test(out)) fail('named .race, so go test -race must report a data race') }
    else if (t.includes('fail')) { if (r.exit !== 1 || !/^\s*--- FAIL/m.test(out)) fail('named .fail, so go test must exit 1 with a "--- FAIL" line') }
    else if (r.exit !== 0 || RACE.test(out)) fail('go test must pass (name it .fail if a test is meant to fail)')
    if (t.includes('vet') && r.compiled && r.vet_ok !== false) fail('named .vet, so go vet must report something')
    goHygiene(j, { vet: !t.includes('vet') })
    if (r.compiled && !stable(r)) notes.push(`${j.key}: output differs between runs (the page will say so)`)
    const files = shown.map(name => ({ name, code: j.files![name] }))
    const args = j.args?.length ? ` ${j.args.join(' ')}` : ''
    snippets[key] = { ...display(j), lang: 'go', mode: j.mode, files, cmd: `${commandFor('go', j.mode)}${args}` }
    if (l.doc.output_varies?.includes(key)) (snippets[key] as any).varies = true
  }

  const exercises: Record<string, unknown> = {}
  for (const [name, ex] of Object.entries(l.exercises)) {
    if (!ex.test) problems.push(`${l.id}/exercises/${name}: no ${name}_test.go`)
    const st = R(ex.starter)
    if (!st || st.runner_error) problems.push(`${ex.starter.key}: runner error ${st?.runner_error ?? 'no result'}`)
    else if (!st.compiled) problems.push(`${ex.starter.key}: the starter and its tests must compile (use panic("TODO: a hint") for the missing parts):\n${indent(st.compile_out)}`)
    else if (st.exit === 0) problems.push(`${ex.starter.key}: the starter already passes its tests; it should fail until the reader fills it in`)
    goHygiene(ex.starter)
    if (!ex.solution) problems.push(`${ex.starter.key}: no ${name}.solution.go`)
    else ran(ex.solution, 'the solution')
    exercises[name] = { starter: ex.starter.code, test: ex.test, starter_run: display(ex.starter), solution: ex.solution && display(ex.solution) }
  }

  if (l.words > WORD_LIMIT) notes.push(`${l.id}: lesson.mdx is ${l.words} words (over ${WORD_LIMIT}); move reference material into tables or cut`)
  if (l.words) wordCounts.push(`${l.id}: ${l.words}`)

  const data = { id: l.id, ...l.doc, program, gotcha, faq, snippets, exercises, mdx: l.mdx || undefined }
  // A re-run that differs from the committed output only by noise keeps the committed text (see settle.ts).
  const dest = join(outDir, `${l.id}.json`)
  const settled = existsSync(dest) ? settle(JSON.parse(readFileSync(dest, 'utf8')), data) : data
  writeFileSync(dest, JSON.stringify(settled, null, 1) + '\n')
  index.push({ id: l.id, dir: l.dir, title: l.doc.title, part: l.doc.part, order: l.doc.order, kind: (l.doc.gotcha?.kind as Kind) ?? null, mdx: l.mdx })
}

for (const g of guides) writeGuide(g, guideCache, join(DATA, 'guides'), problems, notes)

// Every runtime error message the site shows should have a plain-language note on the error index.
if (doLessons) {
  const missing = new Set<string>()
  for (const f of readdirSync(outDir).filter(f => f.endsWith('.json')).sort()) {
    const d = JSON.parse(readFileSync(join(outDir, f), 'utf8'))
    const outs: (string | undefined)[] = [d.gotcha?.run?.out, ...Object.values<any>(d.snippets ?? {}).filter(s => s.lang === 'go').map(s => s.out)]
    for (const o of outs) for (const m of messagesIn(o, 'run')) if (isRuntime(m) && !noteFor(m)) missing.add(`${m.kind}: ${canonical(m)}`)
  }
  if (missing.size) notes.push(`error index: no note yet for ${[...missing].sort().join('; ')} (add to website/src/lib/error-notes.ts)`)
}

if (doLessons && !ONE) {
  writeFileSync(join(DATA, 'lessons.json'), JSON.stringify(index, null, 1) + '\n')
  // A lesson folder that was renamed or removed leaves its JSON behind; the site would still build a page from it.
  const ids = new Set(lessons.map(l => `${l.id}.json`))
  for (const f of readdirSync(outDir)) if (f.endsWith('.json') && !ids.has(f)) rmSync(join(outDir, f))
}

if (!ONE && (todo.length || !existsSync(join(DATA, 'versions.json')))) {
  const v = await $`docker run --rm --platform linux/arm64 ${IMAGE} versions`.nothrow().text()
  // PHP's version line carries the image's build time, which is new on every build.
  if (v.trim()) writeFileSync(join(DATA, 'versions.json'), v.trim().replace(/ \(built: [^)]*\)/, '') + '\n')
}

// ---------------------------------------------------------------- report

const REPORT = join(ONE ? outDir : DATA, ONLY ? `extract-report.${ONLY.replace(':', '-')}.txt` : 'extract-report.txt')
if (wordCounts.length) console.log(`words (lesson.mdx): ${wordCounts.join(', ')}`)
writeFileSync(REPORT, `problems: ${problems.length}\n\n${problems.join('\n\n')}\n\nnotes: ${notes.length}\n\n${notes.join('\n\n')}\n`)
console.log(`${doLessons ? lessons.length : 0} lessons, ${guides.length} guides, ${jobs.length} programs, ${sessionJobs.length} sessions, ${problems.length} problems, ${notes.length} notes`)
console.log(`details: ${ONE ? REPORT : REPORT.slice(REPO.length + 1)}`)
if (ONE) console.log(`outputs: ${join(outDir, `${lessons[0].id}.json`)}`)
if (problems.length && args.has('--check')) process.exit(1)
