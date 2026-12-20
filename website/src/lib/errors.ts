// Go has no error codes. What people search for is the message itself: "panic: assignment to
// entry in nil map", "fatal error: all goroutines are asleep - deadlock!", "declared and not
// used". This file finds those messages in real output and gives each one a stable name, so
// the error index and the error pages (/errors/<slug>/) can be built from the extract data.
//
// Shared by the extract (which reports messages that have no note yet) and the site.
import { ERROR_NOTES, type ErrorNote, type ErrKind } from './error-notes'

export type Message = { kind: ErrKind; text: string }

/** The messages in one output. `kind` says what produced it: a run, a build, or vet. */
export function messagesIn(out: string | undefined, from: 'run' | 'build' | 'vet'): Message[] {
  const text = out ?? ''
  const found: Message[] = []
  if (from === 'run') {
    for (const m of text.matchAll(/^panic: (.*?)(?: \[recovered\])?$/gm)) found.push({ kind: 'panic', text: m[1] })
    for (const m of text.matchAll(/^fatal error: (.*)$/gm)) found.push({ kind: 'fatal', text: m[1] })
  } else {
    // ./main.go:5:2: declared and not used: x   (vet adds its own "# example" header too)
    for (const m of text.matchAll(/^(?:\.\/)?[\w./-]+\.go:\d+(?::\d+)?: (.*)$/gm)) found.push({ kind: from === 'vet' ? 'vet' : 'compile', text: m[1] })
  }
  return found
}

/** Runtime panics that are not prefixed "runtime error:" but come from the runtime all the same. */
const PLAIN_RUNTIME = /^(assignment to entry in nil map|close of closed channel|close of nil channel|send on closed channel|sync: negative WaitGroup counter|sync: WaitGroup is reused before previous Wait has returned)$/

/** Is this a message the Go runtime itself produces (not a program's own `panic("...")`)? */
export function isRuntime(m: Message) {
  return m.kind === 'fatal' || (m.kind === 'panic' && (/^runtime error: /.test(m.text) || PLAIN_RUNTIME.test(m.text)))
}

/** The message with the specifics of one program taken out: indexes, lengths, names. */
export function canonical(m: Message): string {
  return m.text
    .replace(/^runtime error: /, '')
    .replace(/^(interface conversion):.*$/, '$1')
    // A bracket that stands alone, like "index out of range [5]" or " [recovered]". Not the
    // brackets of a type ("[]string", "[5]int"), which are followed by the element type.
    .replace(/ \[[^\]]+\](?=\s|$)/g, '')
    .replace(/ with (length|capacity) -?\d+/g, '')
    .replace(/\s+$/, '')
}

export const slugify = (s: string) => s.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '')

/** The note for a message, and its slug: matched by the note's pattern, or by its message. */
export function noteFor(m: Message): { slug: string; note: ErrorNote } | undefined {
  // Of the notes that fit, the most specific: the one with the longest message. Notes are
  // written by several people in one file, so the order they happen to be in must not decide
  // (a general "does not implement" note would otherwise hide one for http.Handler).
  const c = canonical(m)
  let best: { slug: string; note: ErrorNote } | undefined
  for (const [slug, note] of Object.entries(ERROR_NOTES)) {
    if (note.kind !== m.kind) continue
    if (!(note.match ? note.match.test(m.text) : note.message === c)) continue
    if (!best || note.message.length > best.note.message.length) best = { slug, note }
  }
  return best
}

/** The index key for a message: its note's slug, or the slug of its canonical form. */
export function keyFor(m: Message): string {
  return noteFor(m)?.slug ?? slugify(canonical(m))
}

/** What a reader sees at the start of the line: "panic: ", "fatal error: ", or nothing. */
export const prefix = (k: ErrKind) => (k === 'panic' ? 'panic: ' : k === 'fatal' ? 'fatal error: ' : '')
export const KIND_WORD: Record<ErrKind, string> = { panic: 'panic', fatal: 'fatal error', compile: 'compiler error', vet: 'go vet warning' }

/** The tool a message comes from, in words: staticcheck's findings end in their check code (ST1006, SA4005). */
export const kindWord = (kind: ErrKind, message: string) =>
  kind === 'vet' && /\((?:S[A-Z]?|ST|QF)\d{3,4}\)$/.test(message) ? 'staticcheck warning' : KIND_WORD[kind]
