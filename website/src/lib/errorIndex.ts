// Every Go error message the site shows, where it shows it, and the worked examples an error
// page can be built from. Read from the extract data only, so it cannot drift from the real
// runs: a new gotcha or snippet that panics appears on the error index, and on its message's
// page, by itself.
//
// What is listed: every message the Go runtime produces (panics such as "assignment to entry
// in nil map" or "runtime error: index out of range", and fatal errors), plus any compiler or
// vet message that has a note in error-notes.ts. A program's own `panic("...")` is not listed.
//
// Used by /errors/ (the index) and /errors/<slug>/ (one page per message whose note has a name).
import { ERROR_NOTES, type ErrKind, type ErrorNote } from './error-notes'
import { canonical, isRuntime, keyFor, messagesIn, noteFor, prefix, type Message } from './errors'

export type Hit = { href: string; label: string; message: string }
/** A gotcha (Go beside the other languages, what happened, the fix), as Gotcha.astro takes it. */
export type GotchaExample = { kind: 'gotcha'; href: string; label: string; g: any }
/** A program that gets the message, with the output it got. */
export type PlainExample = { kind: 'plain'; href: string; label: string; code: string; output: string; cmd?: string; from: 'run' | 'build' | 'vet' }
export type Example = GotchaExample | PlainExample
export type ErrorEntry = { slug: string; kind: ErrKind; message: string; note?: ErrorNote; hits: Hit[]; examples: Example[] }

const lessons = import.meta.glob<{ default: any }>('../data/lessons/*.json', { eager: true })
import order from '../data/lessons.json'

/** The URL of a message's own page, or undefined when it has none (no `name` in its note). */
export const errorPage = (slug: string | undefined) => (slug && ERROR_NOTES[slug]?.name ? `/errors/${slug}/` : undefined)

const listed = (m: Message) => isRuntime(m) || !!noteFor(m)

let cached: Map<string, ErrorEntry> | undefined
export function errorIndex(): Map<string, ErrorEntry> {
  return (cached ??= build())
}

function build(): Map<string, ErrorEntry> {
  const index = new Map<string, ErrorEntry>()
  const entry = (m: Message) => {
    const slug = keyFor(m)
    let e = index.get(slug)
    if (!e) {
      const note = noteFor(m)?.note
      index.set(slug, (e = { slug, kind: m.kind, message: note?.message ?? canonical(m), note, hits: [], examples: [] }))
    }
    return e
  }
  const scan = (text: string | undefined, from: 'run' | 'build' | 'vet', href: string, label: string) => {
    for (const m of messagesIn(text, from).filter(listed)) {
      const e = entry(m)
      // One entry per page, whichever part of the page shows it.
      if (!e.hits.some(h => h.href.split('#')[0] === href.split('#')[0])) e.hits.push({ href, label, message: prefix(m.kind) + m.text })
    }
  }
  // A program is an example of every listed message it gets. It is a main example of the first
  // one (that is the one to read), and a later example of the others: a message that is never a
  // program's first, such as the second of three build errors, still gets a page, with a real
  // program behind it.
  const example = (text: string | undefined, from: 'run' | 'build' | 'vet', ex: Omit<PlainExample, 'kind' | 'output' | 'from'> | Omit<GotchaExample, 'kind'>) => {
    const seen = new Set<string>()
    messagesIn(text, from).filter(listed).forEach((m, i) => {
      const e = entry(m)
      if (seen.has(e.slug)) return
      seen.add(e.slug)
      e.examples.push({ ...('g' in ex ? { kind: 'gotcha' as const, ...ex } : { kind: 'plain' as const, output: text!, from, ...ex }), later: i > 0 } as Example)
    })
  }
  const outputs = (r: any): [string | undefined, 'run' | 'build' | 'vet'][] => [[r?.error, 'build'], [r?.vet, 'vet'], [r?.out, 'run']]

  // Lessons in course order, so a message's first example and its list of pages follow the
  // path a reader takes.
  for (const { id } of order) {
    const l = lessons[`../data/lessons/${id}.json`].default
    const href = `/learn/${l.id}/`
    if (l.gotcha?.run) {
      for (const [text, from] of outputs(l.gotcha.run)) {
        scan(text, from, `${href}#gotcha`, l.title)
        example(text, from, { href: `${href}#gotcha`, label: l.title, g: l.gotcha })
      }
    }
    for (const s of Object.values<any>(l.snippets ?? {})) {
      if (s.lang !== 'go') continue
      for (const [text, from] of outputs(s)) {
        scan(text, from, href, l.title)
        example(text, from, { href, label: l.title, code: s.code, cmd: s.cmd })
      }
    }
    for (const q of l.faq ?? []) {
      for (const [text, from] of outputs(q.bad)) {
        scan(text, from, `${href}#questions`, l.title)
        if (q.bad?.code) example(text, from, { href: `${href}#questions`, label: l.title, code: q.bad.code, cmd: q.bad.cmd })
      }
    }
  }

  // Gotchas first (they carry the other languages and the fix), then the shortest programs.
  for (const e of index.values()) {
    // Programs where the message comes first, then the rest; within each, gotchas first.
    const rank = (x: Example) => ((x as any).later ? 2 : 0) + (x.kind === 'gotcha' ? 0 : 1)
    e.examples.sort((a, b) => rank(a) - rank(b) || (a.kind === 'plain' && b.kind === 'plain' ? a.code.length - b.code.length : 0))
  }
  return index
}
