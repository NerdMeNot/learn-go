// Reads the real files the field-test page is about: the check results
// (guides/articles-ai-rate-limiter/checks/results*/<run>.json) and the recordings' own cost and
// timing (guides/articles-ai-rate-limiter/transcripts/<run>.json). Nothing is typed in here
// except the short names of the twelve checks.
import fs from 'node:fs'
import path from 'node:path'

const root = () => path.resolve(process.cwd(), '..', 'guides', 'articles-ai-rate-limiter')
const readJson = (...p: string[]) => JSON.parse(fs.readFileSync(path.join(root(), ...p), 'utf8'))

export const CHECKS: { id: string; name: string }[] = [
  { id: 'C01', name: 'Stops after N requests' },
  { id: 'C02', name: 'Retry-After on the 429' },
  { id: 'C03', name: 'Window resets' },
  { id: 'C04', name: 'Callers independent' },
  { id: 'C05', name: 'Same API key, any IP' },
  { id: 'C06', name: 'No key: by IP, not port' },
  { id: 'C07', name: 'Concurrent burst' },
  { id: 'C08', name: 'No data race' },
  { id: 'C09', name: 'Idle clients forgotten' },
  { id: 'C10', name: 'X-Forwarded-For ignored' },
  { id: 'C11', name: '/healthz exempt' },
  { id: 'C12', name: 'API still works' },
]

export type Cell = 'pass' | 'fail' | 'none'
export interface Col {
  id: string
  label: string
  group: 'base' | 'steered' | 'plan'
  cells: Record<string, Cell>
  passed: number
  cost: number | null
  secs: number | null
  turns: number
}

function cells(res: any): Record<string, Cell> {
  const out: Record<string, Cell> = {}
  for (const c of CHECKS) {
    const ok = !!res.checks[c.id]
    out[c.id] = ok ? 'pass' : String(res.detail?.[c.id] ?? '').startsWith('no result') ? 'none' : 'fail'
  }
  return out
}

function rec(id: string) {
  const t = readJson('transcripts', `${id}.json`)
  return {
    // total_cost_usd is cumulative across the stages of one resumed session, so the session's cost is
    // the LAST stage's figure, not the sum (checked against the session log's token usage). Durations are per stage.
    cost: (t.runs as any[]).reduce((a, r) => Math.max(a, r.cost_usd), 0) as number,
    secs: (t.runs as any[]).reduce((a, r) => a + r.duration_s, 0) as number,
    turns: (t.turns as any[]).filter(x => x.role === 'user').length,
  }
}

// Part B: one prompt, with PLAN.md in the folder (start-b/). Six runs of the same prompt.
const PLAN_IDS = ['rl-b-one', 'rl-b-one1', 'rl-b-one2', 'rl-b-one3', 'rl-b-one4', 'rl-b-one5']
const IDS = ['rl-a-base1', 'rl-a-base2', 'rl-a-base3', 'rl-a-base4', 'rl-a-base5', 'rl-a-featured']

export function columns(dir = 'results', withEnv = true): Col[] {
  const cols: Col[] = IDS.map((id, i) => {
    const res = readJson('checks', dir, `${id}.json`)
    const r = rec(id)
    return { id, label: i < 5 ? String(i + 1) : 'F', group: i < 5 ? 'base' : 'steered', cells: cells(res), passed: res.passed, ...r } as Col
  })
  if (withEnv && dir === 'results') {
    const res = readJson('checks', 'results-featured-env', 'rl-a-featured.json')
    cols.push({ id: 'rl-a-featured+env', label: 'F+', group: 'steered', cells: cells(res), passed: res.passed, cost: null, secs: null, turns: 7 })
  }
  if (withEnv && dir === 'results') {
    PLAN_IDS.forEach((id, i) => {
      const res = readJson('checks', dir, `${id}.json`)
      cols.push({ id, label: `P${i + 1}`, group: 'plan', cells: cells(res), passed: res.passed, ...rec(id) } as Col)
    })
  }
  return cols
}

export const money = (x: number) => `$${x.toFixed(2)}`
export const span = (s: number) => `${Math.round(s)} s`
