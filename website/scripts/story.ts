/**
 * The story half of the extract: guides/<id>/story.yaml is the script of a Session Player
 * (see .player-spec.md). This checks every reference it makes and resolves it to the data
 * the player shows: the transcript turn, the guide file (as a diff), the recorded session step.
 *
 *   title: "The crawler that wouldn't stop"
 *   page: articles/crawler-that-wouldnt-stop       # optional: the long read it belongs to
 *   chapters:
 *     - id: naive
 *       title: "A goroutine per link"
 *       beats:
 *         - say: "Goroutines are cheap."           # narration (inline markdown)
 *         - prompt: {transcript: t01, turn: 0}     # a user turn of guides/<id>/transcripts/t01.json
 *         - reply:  {transcript: t01, turn: 1}     # an assistant turn
 *         - code:   {file: crawl/naive/main.go, from: crawl/start/main.go}   # paths under guides/<guide>/
 *         - run:    {session: naive, step: 1, gauges: [goroutines]}          # step counts from 1
 *         - fail: "cannot assign requested address"    # must appear in the run's output just before
 *         - gauge:  {session: naive, step: 1, name: goroutines}              # a gauge without a run
 *         - note: "Sped up 4x."
 *         - pause:                                  # the last beat of its chapter
 *             ask: "Ship it?"
 *             options: [{label: "Ship it", goto: ship}, {label: "Check first", goto: check}]
 *     - id: ship
 *       branch: true                                # not part of the main line: reached from a pause
 *       next: bounded                               # where the story goes after the branch
 *
 * Every beat but `say`, `fail`, `note` and `pause` takes `guide:` to read from another guide.
 * Nothing here is typed output: a run is a recorded step (or a plain one, shown whole), a reply is a
 * transcript, a code beat is the guide's own file.
 */
import { existsSync, readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import type { Beat, Chapter, DiffLine, Frame, Series, Story, TranscriptMeta, TranscriptTurn } from '../src/components/player/types'

const KINDS = ['say', 'prompt', 'reply', 'code', 'run', 'fail', 'pause', 'gauge', 'note'] as const

/** A line diff with `ctx` lines of context around each change. */
export function lineDiff(before: string | undefined, after: string, ctx = 3): { lines: DiffLine[]; added: number; removed: number } {
  const split = (s: string) => { const l = s.replace(/\n$/, '').split('\n'); return s === '' ? [] : l }
  const b = before === undefined ? [] : split(before)
  const a = split(after)
  let ops: DiffLine[] = []
  if (b.length * a.length > 6_000_000) ops = [...b.map(s => ({ t: '-' as const, s })), ...a.map(s => ({ t: '+' as const, s }))]
  else {
    const w = a.length + 1
    const L = new Uint32Array((b.length + 1) * w)
    for (let i = b.length - 1; i >= 0; i--)
      for (let j = a.length - 1; j >= 0; j--)
        L[i * w + j] = b[i] === a[j] ? L[(i + 1) * w + j + 1] + 1 : Math.max(L[(i + 1) * w + j], L[i * w + j + 1])
    let i = 0, j = 0
    while (i < b.length && j < a.length) {
      if (b[i] === a[j]) { ops.push({ t: ' ', s: a[j] }); i++; j++ }
      else if (L[(i + 1) * w + j] >= L[i * w + j + 1]) ops.push({ t: '-', s: b[i++] })
      else ops.push({ t: '+', s: a[j++] })
    }
    while (i < b.length) ops.push({ t: '-', s: b[i++] })
    while (j < a.length) ops.push({ t: '+', s: a[j++] })
  }
  const added = ops.filter(o => o.t === '+').length
  const removed = ops.filter(o => o.t === '-').length
  if (before === undefined) return { lines: ops, added, removed }
  // Collapse long runs of unchanged lines.
  const keep = ops.map(() => false)
  ops.forEach((o, n) => { if (o.t !== ' ') for (let k = Math.max(0, n - ctx); k <= Math.min(ops.length - 1, n + ctx); k++) keep[k] = true })
  const lines: DiffLine[] = []
  for (let n = 0; n < ops.length; n++) {
    if (keep[n]) { lines.push(ops[n]); continue }
    let m = n
    while (m < ops.length && !keep[m]) m++
    lines.push({ t: '…', s: `${m - n} unchanged line${m - n === 1 ? '' : 's'}` })
    n = m - 1
  }
  return { lines, added, removed }
}

const isObj = (v: unknown): v is Record<string, any> => !!v && typeof v === 'object' && !Array.isArray(v)

type Ctx = {
  id: string
  /** guides/ */
  root: string
  /** The sessions this run produced for the story's own guide; other guides are read from their written JSON. */
  sessions: Record<string, any[]>
  outDir: string
  problems: string[]
}

function sessionsOf(c: Ctx, guide: string): Record<string, any[]> | undefined {
  if (guide === c.id) return c.sessions
  const f = join(c.outDir, `${guide}.json`)
  return existsSync(f) ? JSON.parse(readFileSync(f, 'utf8')).sessions : undefined
}

export function buildStory(raw: unknown, c: Ctx): Story | undefined {
  const bad = (msg: string) => c.problems.push(`story ${c.id}: ${msg}`)
  if (!isObj(raw)) { bad('story.yaml is not a mapping'); return }
  if (typeof raw.title !== 'string' || !raw.title) bad('title is missing')
  if (raw.page !== undefined && !existsSync(join(c.root, '..', 'website', 'src', 'content', 'docs', `${raw.page}.mdx`))) bad(`page ${raw.page} has no website/src/content/docs/${raw.page}.mdx`)
  if (!Array.isArray(raw.chapters) || !raw.chapters.length) { bad('chapters is missing or empty'); return }

  const transcripts: Record<string, TranscriptMeta> = {}
  const turns: Record<string, TranscriptTurn[]> = {}
  const transcript = (guide: string, tid: string, where: string) => {
    const key = `${guide}/${tid}`
    if (turns[key]) return turns[key]
    const f = join(c.root, guide, 'transcripts', `${tid}.json`)
    if (!existsSync(f)) { bad(`${where}: transcript ${key} does not exist (guides/${guide}/transcripts/${tid}.json)`); return }
    let t: any
    try { t = JSON.parse(readFileSync(f, 'utf8')) } catch (e) { bad(`${where}: transcript ${key} is not valid JSON`); return }
    if (!Array.isArray(t.turns) || !t.turns.every((x: any) => (x.role === 'user' || x.role === 'assistant') && typeof x.text === 'string')) { bad(`${where}: transcript ${key} has no turns of {role, text}`); return }
    if (typeof t.tool !== 'string') { bad(`${where}: transcript ${key} has no "tool"`); return }
    transcripts[tid] = { id: tid, tool: t.tool, tool_version: t.tool_version, model: t.model, recorded: t.recorded, sample: /^SAMPLE/.test(t.tool) }
    return (turns[key] = t.turns)
  }

  const ids = new Set<string>()
  for (const ch of raw.chapters) {
    if (!isObj(ch) || typeof ch.id !== 'string' || !/^[a-z0-9][a-z0-9-]*$/.test(ch.id)) { bad(`a chapter needs an id of lowercase letters, digits and hyphens (got ${JSON.stringify(isObj(ch) ? ch.id : ch)})`); continue }
    if (ids.has(ch.id)) bad(`chapter id ${ch.id} is used twice`)
    ids.add(ch.id)
  }

  const chapters: Chapter[] = []
  for (const ch of raw.chapters) {
    if (!isObj(ch) || typeof ch.id !== 'string') continue
    const here = `chapter ${ch.id}`
    if (typeof ch.title !== 'string' || !ch.title) bad(`${here}: title is missing`)
    for (const k of Object.keys(ch)) if (!['id', 'title', 'beats', 'branch', 'next'].includes(k)) bad(`${here}: unknown key "${k}"`)
    if (ch.next !== undefined && !ids.has(ch.next)) bad(`${here}: next "${ch.next}" is not a chapter`)
    if (ch.branch && ch.next === undefined) bad(`${here}: a branch needs next: <chapter-id> (where the story goes after it)`)
    if (!Array.isArray(ch.beats) || !ch.beats.length) { bad(`${here}: beats is missing or empty`); continue }
    const beats: Beat[] = []
    let lastRun: Extract<Beat, { k: 'run' }> | undefined
    ch.beats.forEach((b: any, n: number) => {
      const at = `${here} beat ${n + 1}`
      const kinds = isObj(b) ? KINDS.filter(k => k in b) : []
      if (kinds.length !== 1 || Object.keys(b).length !== 1) { bad(`${at}: a beat has exactly one of ${KINDS.join(', ')}`); return }
      const kind = kinds[0]
      const v = b[kind]
      const guide = isObj(v) && typeof v.guide === 'string' ? v.guide : c.id
      switch (kind) {
        case 'say': case 'note':
          if (typeof v !== 'string' || !v.trim()) bad(`${at}: ${kind} wants a line of text`)
          else beats.push({ k: kind, text: v.trim() })
          return
        case 'prompt': case 'reply': {
          if (!isObj(v) || typeof v.transcript !== 'string' || !Number.isInteger(v.turn)) { bad(`${at}: ${kind} wants {transcript: <id>, turn: <number>}`); return }
          const ts = transcript(guide, v.transcript, at)
          if (!ts) return
          const turn = ts[v.turn]
          if (!turn) { bad(`${at}: transcript ${v.transcript} has ${ts.length} turns, no turn ${v.turn}`); return }
          const want = kind === 'prompt' ? 'user' : 'assistant'
          if (turn.role !== want) { bad(`${at}: turn ${v.turn} of ${v.transcript} is by the ${turn.role}, but a ${kind} is the ${want}'s`); return }
          if (kind === 'prompt') beats.push({ k: 'prompt', text: turn.text, transcript: v.transcript })
          else beats.push({ k: 'reply', text: turn.text, edits: turn.edits?.length ? turn.edits : undefined, transcript: v.transcript })
          return
        }
        case 'code': {
          if (!isObj(v) || typeof v.file !== 'string') { bad(`${at}: code wants {file: <path under guides/${c.id}/>, from?: <path>}`); return }
          const read = (p: string) => { const f = join(c.root, guide, p); return existsSync(f) ? readFileSync(f, 'utf8') : (bad(`${at}: guides/${guide}/${p} does not exist`), undefined) }
          const after = read(v.file)
          const before = typeof v.from === 'string' ? read(v.from) : undefined
          if (after === undefined || (typeof v.from === 'string' && before === undefined)) return
          beats.push({ k: 'code', file: v.file, from: typeof v.from === 'string' ? v.from : undefined, ...lineDiff(before, after) })
          return
        }
        case 'run': case 'gauge': {
          if (!isObj(v) || typeof v.session !== 'string' || !Number.isInteger(v.step) || v.step < 1) { bad(`${at}: ${kind} wants {session: <name>, step: <number from 1>${kind === 'gauge' ? ', name: <gauge>' : ''}}`); return }
          const steps = sessionsOf(c, guide)?.[v.session]
          if (!steps) { bad(`${at}: guide ${guide} has no (run) session "${v.session}"`); return }
          const st = steps[v.step - 1]
          if (!st) { bad(`${at}: session ${v.session} has ${steps.length} steps, no step ${v.step}`); return }
          const frames: Frame[] = st.frames ?? [[0, st.out]]
          const gauges: Record<string, Series> = st.gauges ?? {}
          if (kind === 'gauge') {
            if (typeof v.name !== 'string' || !gauges[v.name]) { bad(`${at}: step ${v.step} of ${v.session} recorded no gauge "${v.name}" (it has: ${Object.keys(gauges).join(', ') || 'none; the session needs record: true'})`); return }
            beats.push({ k: 'gauge', name: v.name, series: gauges[v.name] })
            return
          }
          const want: string[] = v.gauges === undefined ? [] : Array.isArray(v.gauges) ? v.gauges : [v.gauges]
          for (const g of want) if (!gauges[g]) bad(`${at}: step ${v.step} of ${v.session} recorded no gauge "${g}" (it has: ${Object.keys(gauges).join(', ') || 'none; the session needs record: true'})`)
          const run: Extract<Beat, { k: 'run' }> = {
            k: 'run', session: v.session, step: v.step, show: st.show, out: st.out, exit: st.exit, recorded: !!st.frames,
            varies: st.varies || undefined, frames, gauges: Object.fromEntries(want.filter(g => gauges[g]).map(g => [g, gauges[g]])),
          }
          lastRun = run
          beats.push(run)
          return
        }
        case 'fail':
          if (typeof v !== 'string' || !v.trim()) { bad(`${at}: fail wants the message the run printed`); return }
          if (!lastRun) bad(`${at}: a fail beat follows a run beat in the same chapter`)
          else if (!lastRun.out.includes(v)) bad(`${at}: the run before it (${lastRun.session} step ${lastRun.step}) did not print "${v}"`)
          beats.push({ k: 'fail', text: v })
          return
        case 'pause': {
          if (!isObj(v) || typeof v.ask !== 'string' || !Array.isArray(v.options) || v.options.length < 2) { bad(`${at}: pause wants {ask: <question>, options: [two or more {label, goto}]}`); return }
          if (n !== ch.beats.length - 1) bad(`${at}: a pause is the last beat of its chapter`)
          const options = v.options.filter((o: any) => {
            const ok = isObj(o) && typeof o.label === 'string' && typeof o.goto === 'string'
            if (!ok) bad(`${at}: an option is {label: <text>, goto: <chapter-id>}`)
            else if (!ids.has(o.goto)) bad(`${at}: option "${o.label}" goes to "${o.goto}", which is not a chapter`)
            return ok
          })
          beats.push({ k: 'pause', ask: v.ask, options: options.map((o: any) => ({ label: o.label, goto: o.goto })) })
        }
      }
    })
    chapters.push({ id: ch.id, title: ch.title, branch: ch.branch || undefined, next: ch.next, beats })
  }

  // Every branch should be reachable from some pause, and every chapter should be reachable at all.
  const targets = new Set(chapters.flatMap(ch => ch.beats.flatMap(b => (b.k === 'pause' ? b.options.map(o => o.goto) : []))))
  for (const ch of chapters) if (ch.branch && !targets.has(ch.id)) bad(`chapter ${ch.id} is a branch no pause goes to`)
  if (chapters.length && chapters[0].branch) bad('the first chapter cannot be a branch')
  return { title: raw.title, page: raw.page, chapters, transcripts }
}

/** guides/ for a guide's folder: its parent. */
export const guidesRoot = (base: string) => dirname(base)
