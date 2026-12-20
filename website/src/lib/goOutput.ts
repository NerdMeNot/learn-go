// Go's output, coloured the way a reader learns to scan it: the panic or error line red, the
// goroutine headers cyan, frames in the reader's own code bright and frames inside the Go
// runtime dim, a race report's accesses in cyan, a test's FAIL red and its ok green.
// Returns HTML for a <pre> (the classes are styled by .lr-term in lesson.css).
//
// It only colours. The text is the real output, character for character.

export const escHtml = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

const span = (cls: string, s: string) => (s ? `<span class="${cls}">${escHtml(s)}</span>` : '')

function colourLine(raw: string): string {
  let m: RegExpMatchArray | null
  // panic: assignment to entry in nil map   /   fatal error: concurrent map writes
  if ((m = raw.match(/^(panic|fatal error)(:)(.*)$/))) return span('e', m[1] + ':') + span('eh', m[3])
  // [signal SIGSEGV: segmentation violation code=... addr=0x0 pc=...]
  if (/^\[signal /.test(raw)) return span('m', raw)
  // goroutine 1 [running]:   /   goroutine 18 gp=... m=5 mp=... [running]:
  if (/^goroutine \d+.*\[.*\]:$/.test(raw)) return span('h', raw)
  // WARNING: DATA RACE   /   Found 1 data race(s)
  if (/^WARNING: DATA RACE$/.test(raw) || /^Found \d+ data race\(s\)$/.test(raw)) return span('e', raw)
  if (/^=+$/.test(raw)) return span('g', raw)
  // Write at 0x... by goroutine 7:   /   Previous read at ...   /   Goroutine 7 (running) created at:
  if (/^(Previous )?(write|read|Write|Read) at .* by (main )?goroutine \d+:$/.test(raw) || /^Goroutine \d+ \(.*\) created at:$/.test(raw)) return span('h', raw)
  // A file:line in a stack trace or race report: the reader's own files bright, Go's own dim.
  if ((m = raw.match(/^(\s+)(\/\S+\.go)(:\d+)(.*)$/))) {
    const own = !m[2].startsWith('/usr/local/go')
    return escHtml(m[1]) + span(own ? 'f' : 'g', m[2] + m[3]) + span('g', m[4])
  }
  // A function in a stack trace: main.main() bright, runtime.mapassign_faststr(...) dim.
  if ((m = raw.match(/^(\s*)((?:main|example)[\w./]*\.[\w.\[\]]+\(.*\))$/))) return escHtml(m[1]) + span('eh', m[2])
  if ((m = raw.match(/^(\s*)([\w./-]+\.[\w.\[\]*()-]+\(.*\))$/))) return escHtml(m[1]) + span('g', m[2])
  if (/^\s*created by /.test(raw)) return span('g', raw)
  // A build or vet message: ./main.go:5:2: declared and not used: x
  if ((m = raw.match(/^((?:\.\/)?[\w./-]+\.go:\d+(?::\d+)?:)( .*?)(\s\([A-Z]+\d+\))?$/))) return span('g', m[1]) + span('e', m[2]) + span('m', m[3] ?? '')
  // # example   /   exit status 2
  if (/^# \S+$/.test(raw) || /^exit status \d+$/.test(raw)) return span('g', raw)
  // go test
  if (/^(--- FAIL|FAIL)\b/.test(raw)) return span('e', raw)
  if (/^(--- PASS|PASS$|ok\s)/.test(raw)) return span('a', raw)
  return escHtml(raw)
}

/** The whole output as coloured HTML, one line of output per line of input. */
export const colourGo = (text: string) => text.split('\n').map(colourLine).join('\n')
