// Small helpers shared by the server-rendered Read view and the client script.
import type { Series } from './types'

export const fmtClock = (ms: number) => {
  const s = Math.max(0, Math.round(ms / 1000))
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
}

/** Seconds with one decimal, as the skip note says it: 3.2 s. */
export const fmtSecs = (ms: number) => `${(ms / 1000).toFixed(1)} s`

/** Points for an SVG polyline in a 0..w by 0..h box, y up. `until` cuts the series at a time. */
export function sparkPoints(series: Series, w: number, h: number, max: number, span: number, until = Infinity, warp: (ms: number) => number = x => x): string {
  const top = max > 0 ? max : 1
  const t = span > 0 ? span : 1
  const pts: string[] = []
  for (const [ms, v] of series) {
    if (ms > until) break
    pts.push(`${((warp(ms) / t) * w).toFixed(1)},${(h - (v / top) * (h - 2) - 1).toFixed(1)}`)
  }
  return pts.join(' ')
}

/** What a gauge did, in words (a caption for the sparkline: it is also what a screen reader gets). */
export function gaugeCaption(name: string, series: Series): string {
  if (!series.length) return `${name}: no readings`
  const vals = series.map(s => s[1])
  const peak = Math.max(...vals)
  const last = vals[vals.length - 1]
  const secs = ((series[series.length - 1][0] - series[0][0]) / 1000).toFixed(1)
  return `${name}: from ${vals[0]} to ${last}, peak ${peak}, ${series.length} readings over ${secs} s`
}

export const label = (t: { tool: string; tool_version?: string; model?: string; recorded?: string; sample: boolean }) =>
  t.sample ? t.tool : [t.tool + (t.tool_version ? ` ${t.tool_version}` : ''), t.model, t.recorded ? `recorded ${t.recorded.slice(0, 10)}` : ''].filter(Boolean).join(', ')
