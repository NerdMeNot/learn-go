// The raw recordings of the AI sessions the pages quote, served as they were written:
// /recordings/<guide>/<id>.events.jsonl (every event) and /recordings/<guide>/<id>.json (the summary).
import fs from 'node:fs'
import path from 'node:path'
import type { APIRoute, GetStaticPaths } from 'astro'

const root = () => path.resolve(process.cwd(), '..', 'guides')

export const getStaticPaths: GetStaticPaths = () => {
  const out: { params: { guide: string; file: string } }[] = []
  for (const guide of fs.existsSync(root()) ? fs.readdirSync(root()) : []) {
    const dir = path.join(root(), guide, 'transcripts')
    if (!fs.existsSync(dir)) continue
    for (const f of fs.readdirSync(dir)) {
      if (/\.events\.jsonl$/.test(f) || /^[\w.-]+\.json$/.test(f)) out.push({ params: { guide, file: f } })
    }
  }
  return out
}

export const GET: APIRoute = ({ params }) => {
  const { guide, file } = params as { guide: string; file: string }
  const p = path.join(root(), guide, 'transcripts', file)
  if (!p.startsWith(root()) || !fs.existsSync(p)) return new Response('not found', { status: 404 })
  return new Response(fs.readFileSync(p), { headers: { 'content-type': file.endsWith('.jsonl') ? 'application/x-ndjson; charset=utf-8' : 'application/json; charset=utf-8' } })
}
