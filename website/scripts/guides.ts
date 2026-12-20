/**
 * The guide half of the extract: guides/<id>/guide.yaml describes real projects and the
 * shell sessions a page shows. This turns them into runner jobs, then checks and writes
 * src/data/guides/<id>.json. See guides/README.md.
 *
 * guide.yaml:
 *
 *   name: notes-api                 # the project's name, used in paths the page shows
 *   sessions:
 *     run:
 *       dir: go                     # a folder in guides/<id>/, copied as the project
 *       overlay:                    # optional: swap files in before running
 *         main.go: gotcha/main.go
 *       steps:
 *         - cmd: go run .
 *           background: true        # keep running; wait for `ready`
 *           ready: listening on
 *         - cmd: curl -s localhost:8080/notes
 *           expect: fail            # ok (default) | fail | any
 *           raw: true               # keep "go: downloading ..." lines
 *           show: "$ go run ."      # what the page prints as the command
 *           varies: true            # the output changes between runs; the page says so
 *           may_differ: true        # a later run can honestly end the other way (a test that
 *                                   # fails now and then, a vulnerability database that grows):
 *                                   # the recorded run is kept and the difference is a note
 *       pin: true                   # optional: write the go.sum the session ends with into
 *                                   # guides/<id>/<dir>/ (only if that folder exists and has none)
 *       record: true                # optional: keep each step's output as timed frames and its
 *                                   # `##gauge name=value` lines as gauges, for the Session Player
 *                                   # (story.yaml, see story.ts). Never set it on other sessions:
 *                                   # it changes the cache key.
 *
 * A session runs in a fresh copy of its folder at /tmp/job/session, with the network on
 * (sessions may `go get`; lesson programs may not). Paths in the output are shown as
 * /home/you/<name>, the module cache as /home/you/go.
 */
import { existsSync, readdirSync, readFileSync, statSync, writeFileSync, mkdirSync } from 'node:fs'
import { dirname, join, relative } from 'node:path'
import { normalise, settle } from './settle'
import { buildStory } from './story'

// sessions/: raw session records kept in the repo as evidence, not shown on any page.
// transcripts/: recorded assistant sessions for a story (story.yaml), not a project.
const SKIP = new Set(['node_modules', '.DS_Store', 'sessions', 'transcripts'])

// Sorted: the order a directory lists its files in depends on the filesystem, and the order
// goes into the cache key, so an unsorted walk gives macOS and Linux (CI) different keys.
function walk(dir: string, base = dir, out: Record<string, string> = {}) {
  for (const name of readdirSync(dir).sort()) {
    if (SKIP.has(name)) continue
    const p = join(dir, name)
    if (statSync(p).isDirectory()) walk(p, base, out)
    else out[relative(base, p)] = readFileSync(p, 'utf8')
  }
  return out
}

export type SessionJob = { key: string; kind: 'session'; project: string; files: Record<string, string>; steps: any[]; collect: string[]; record?: true; memory?: string }

export function loadGuides(root: string, hash: (s: string) => string, only: (id: string) => boolean = () => true) {
  if (!existsSync(root)) return []
  // Filter before reading anything, so a page someone is half-way through editing cannot
  // break a run for a different page.
  return readdirSync(root).filter(d => only(d) && existsSync(join(root, d, 'guide.yaml'))).sort().map(id => {
    const base = join(root, id)
    const doc: any = Bun.YAML.parse(readFileSync(join(base, 'guide.yaml'), 'utf8'))
    const dirs = readdirSync(base).sort().filter(d => statSync(join(base, d)).isDirectory() && !SKIP.has(d))
    const files = Object.fromEntries(dirs.map(d => [d, walk(join(base, d))]))
    const jobs: Record<string, SessionJob & { dir: string }> = {}
    for (const [name, s] of Object.entries<any>(doc.sessions ?? {})) {
      const projectFiles = { ...files[s.dir] }
      for (const [to, from] of Object.entries<string>(s.overlay ?? {})) projectFiles[to] = readFileSync(join(base, from), 'utf8')
      const steps = s.steps.map((st: any) => ({ cmd: st.cmd, cwd: st.cwd, background: st.background, ready: st.ready, raw: st.raw, timeout: st.timeout }))
      // Only a session that asks to pin collects go.sum: in Go, most sessions start from a
      // committed go.sum, and one that runs `go get` on purpose should not change its own input.
      const body = { kind: 'session' as const, project: `${id}-${s.dir}`, files: projectFiles, steps, collect: s.pin ? ['go.sum'] : [], ...(s.record ? { record: true } : {}), ...(s.memory ? { memory: String(s.memory) } : {}) }
      jobs[name] = { ...body, dir: s.dir, key: hash(JSON.stringify(body)) }
    }
    const storyFile = join(base, 'story.yaml')
    const story: unknown = existsSync(storyFile) ? Bun.YAML.parse(readFileSync(storyFile, 'utf8')) : undefined
    return { id, base, doc, files, jobs, story }
  })
}

// The same step: the real command (what ran), not the shown one, which `show:` may keep the same
// when the command changes. Data written before steps recorded `cmd` falls back to `show`.
const sameStep = (c: any, v: any) => !!c && (c.cmd !== undefined ? c.cmd === v.cmd : c.show === v.show)

export function writeGuide(g: ReturnType<typeof loadGuides>[number], results: Record<string, any>, outDir: string, problems: string[], notes: string[]) {
  const name = g.doc.name ?? g.id
  // The runner's paths, as they would read on a reader's machine; then the same address and id
  // masking lesson output gets (settle.ts).
  const clean = (s: string) => normalise(s.replace(/\/tmp\/job\/session/g, `/home/you/${name}`).replace(/\/root\/go\b/g, '/home/you/go').replace(/\/root\/\.cache\b/g, '/home/you/.cache'))
  const sessions: Record<string, unknown[]> = {}
  const dest = join(outDir, `${g.id}.json`)
  const committed = existsSync(dest) ? JSON.parse(readFileSync(dest, 'utf8')) : undefined
  if (committed) delete committed.story
  // The recorded runs still belong to these files.
  const sameFiles = !!committed && JSON.stringify(committed.files) === JSON.stringify(g.files)
  for (const [sname, job] of Object.entries(g.jobs)) {
    const r = results[job.key]
    if (!r || r.runner_error) { problems.push(`guide ${g.id}/${sname}: ${r?.runner_error ?? 'not run'}`); continue }
    const spec = g.doc.sessions[sname].steps
    sessions[sname] = r.steps.map((st: any, i: number) => {
      const expect = spec[i].expect ?? 'ok'
      const failed = st.exit !== 0 && st.exit !== null
      const wrong = !spec[i].background && expect === 'ok' && (failed || st.timed_out) ? `guide ${g.id}/${sname} step ${i + 1} (${st.cmd}) failed (exit ${st.exit}):\n${st.out}`
        : expect === 'fail' && !failed ? `guide ${g.id}/${sname} step ${i + 1} (${st.cmd}) was supposed to fail, but exited 0`
        : ''
      // `may_differ`: the recorded run stands, provided it did what the step expects and the
      // files have not changed since. A timeout is never excused.
      if (wrong && spec[i].may_differ && !st.timed_out) {
        const was = committed?.sessions?.[sname]?.[i]
        if (sameFiles && sameStep(was, st) && (was.exit !== 0 && was.exit !== null) === (expect === 'fail')) {
          notes.push(`guide ${g.id}/${sname} step ${i + 1} (${st.cmd}) came out differently this time (exit ${st.exit}, recorded ${was.exit}); the page keeps the recorded run`)
          return was
        }
      }
      if (wrong) problems.push(wrong)
      // A recorded step's timing differs on every run, so it keeps its committed run like a `varies` step.
      const rec = !!(g.doc.sessions[sname].record && st.frames)
      return {
        show: spec[i].show ?? `$ ${st.cmd}`, cmd: st.cmd, out: clean(st.out), exit: st.exit, error: failed || undefined, varies: spec[i].varies || rec || undefined,
        ...(rec ? { frames: st.frames.map(([ms, text]: [number, string]) => [ms, clean(text)]), gauges: st.gauges } : {}),
      }
    })
    // Pin what the first run resolved, so later runs build against the same versions.
    for (const [path, text] of Object.entries<string>(r.collected ?? {})) {
      const dest = join(g.base, job.dir, path)
      if (existsSync(join(g.base, job.dir)) && !existsSync(dest)) writeFileSync(dest, text)
    }
  }
  mkdirSync(outDir, { recursive: true })
  // A re-run that differs from the committed output only by noise keeps the committed text (see settle.ts).
  const data = { id: g.id, files: g.files, sessions }
  // A guide's outputs carry no code of their own (the files are in `files`), so a changed file
  // makes the whole guide fresh: settling only keeps committed runs of unchanged programs.
  // Steps are settled one to one, and only against a committed step with the same command: a
  // step added, removed or changed in guide.yaml must not inherit another step's output.
  const aligned = committed && {
    ...committed,
    sessions: Object.fromEntries(Object.entries(sessions).map(([n, steps]) =>
      [n, (steps as any[]).map((st, i) => (sameStep(committed.sessions?.[n]?.[i], st) ? committed.sessions[n][i] : undefined))])),
  }
  const settled = aligned && JSON.stringify(committed.files) === JSON.stringify(data.files) ? settle(aligned, data) : data
  // The story is built from the settled sessions, so it shows exactly the runs the page's other
  // components show; it is not settled itself (its beats are not in step with the committed ones).
  if (g.story) {
    const story = buildStory(g.story, { id: g.id, root: dirname(g.base), sessions: (settled as any).sessions, outDir, problems })
    if (story) (settled as any).story = story
  }
  writeFileSync(dest, JSON.stringify(settled, null, 1) + '\n')
}
