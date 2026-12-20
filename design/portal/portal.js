// Shared by every page of the prototype: the language you come from, the AGENTS.md
// drawer, a tiny highlighter and the scroll progress line.
export const LANGS = { python: 'Python', typescript: 'TypeScript', java: 'Java', ruby: 'Ruby' }
export const getFrom = () => {
  const q = new URLSearchParams(location.search).get('from')
  const v = q || localStorage.getItem('lg-from') || 'python'
  return v in LANGS ? v : 'python'
}
export const setFrom = v => { localStorage.setItem('lg-from', v); document.dispatchEvent(new CustomEvent('from', { detail: v })) }

export function fromPicker(sel, fit = false) {
  sel.innerHTML = Object.entries(LANGS).map(([k, v]) => `<option value="${k}">${v}</option>`).join('')
  // fit: size the select to the chosen word, so a big headline select doesn't leave a gap.
  const size = () => {
    if (!fit) return
    const m = document.createElement('span')
    m.style.cssText = 'position:absolute;visibility:hidden;white-space:pre;font:inherit;font-variation-settings:inherit;letter-spacing:inherit'
    m.textContent = LANGS[sel.value]; sel.parentElement.append(m)
    sel.style.width = m.getBoundingClientRect().width + 4 + 'px'; m.remove()
  }
  sel.value = getFrom(); size()
  document.fonts?.ready.then(size)
  sel.addEventListener('change', () => setFrom(sel.value))
  document.addEventListener('from', e => { sel.value = e.detail; size() })
}

export const esc = s => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

const KW = {
  go: 'package import func return if else for range var const type struct defer go nil err',
  python: 'def return if else for in try except raise from class import pass not and or None',
  typescript: 'import from const let function return if else for of try catch throw new class extends',
  java: 'public static class void return if else for try catch throw throws new extends int String',
  ruby: 'def end return if unless else do raise rescue class puts',
}
export function highlight(line, lang) {
  const kw = new Set((KW[lang] || '').split(' '))
  const cm = lang === 'python' || lang === 'ruby' ? '#' : '//'
  let out = '', i = 0
  while (i < line.length) {
    const rest = line.slice(i)
    if (rest.startsWith(cm)) { out += `<span class="tok-c">${esc(rest)}</span>`; break }
    const q = rest[0]
    if (q === '"' || q === "'" || q === '`') {
      let j = 1
      while (j < rest.length && rest[j] !== q) j += rest[j] === '\\' ? 2 : 1
      out += `<span class="tok-s">${esc(rest.slice(0, j + 1))}</span>`; i += j + 1; continue
    }
    const w = rest.match(/^[A-Za-z_]\w*/)
    if (w) { out += kw.has(w[0]) ? `<span class="tok-k">${w[0]}</span>` : w[0]; i += w[0].length; continue }
    const n = rest.match(/^\d[\d_]*/)
    if (n) { out += `<span class="tok-n">${n[0]}</span>`; i += n[0].length; continue }
    out += esc(rest[0]); i++
  }
  return out
}
export const codeLines = (src, lang) => src.replace(/\n$/, '').split('\n').map(l => `<div class="ln"><span>${highlight(l.replace(/\t/g, '    '), lang)}</span></div>`).join('')

export function term(cmd, out, exit) {
  const body = esc(out).replace(/\n$/, '')
  return `<pre class="term"><span class="cmd">${esc(cmd)}</span>\n${body}</pre>` +
    (exit === undefined ? '' : `<div class="exit">exit status <b class="${exit === 0 ? 'ok' : ''}">${exit}</b></div>`)
}

// ---------- AGENTS.md ----------
const AKEY = 'lg-agents'
const readA = () => { try { return JSON.parse(localStorage.getItem(AKEY) || '[]') } catch { return [] } }
const fileText = lines => ['# Go rules', '', 'Rules for writing Go in this project.', '', ...lines.map(l => `- ${l.text}`)].join('\n') + '\n'
export function agents() {
  const box = document.createElement('div')
  box.className = 'agents'
  box.innerHTML = `<button type="button" aria-expanded="false">AGENTS.md <span class="count">0</span></button>
    <div class="file" hidden><pre></pre><div class="acts"><button type="button" data-a="copy">Copy</button><button type="button" data-a="dl">Download</button><button type="button" data-a="clear">Clear</button></div></div>`
  document.body.append(box)
  const btn = box.querySelector('button'), file = box.querySelector('.file'), pre = box.querySelector('pre')
  const render = () => {
    const l = readA()
    box.querySelector('.count').textContent = l.length
    pre.textContent = l.length ? fileText(l) : 'Empty for now. Each episode ends with one line for this file.\nIt is what your assistant reads before it writes Go for you.'
  }
  btn.addEventListener('click', () => { file.hidden = !file.hidden; btn.setAttribute('aria-expanded', String(!file.hidden)) })
  box.querySelector('.acts').addEventListener('click', e => {
    const a = e.target.dataset.a
    if (a === 'copy') navigator.clipboard.writeText(fileText(readA()))
    if (a === 'dl') { const x = document.createElement('a'); x.href = URL.createObjectURL(new Blob([fileText(readA())])); x.download = 'AGENTS.md'; x.click() }
    if (a === 'clear') { localStorage.removeItem(AKEY); render(); document.dispatchEvent(new Event('agents')) }
  })
  render()
  return {
    has: id => readA().some(l => l.id === id),
    add(id, text, fromEl) {
      if (readA().some(l => l.id === id)) return
      localStorage.setItem(AKEY, JSON.stringify([...readA(), { id, text }]))
      const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches
      if (fromEl && !reduce) {
        const r = fromEl.getBoundingClientRect(), t = btn.getBoundingClientRect()
        const f = document.createElement('div')
        f.className = 'flying'; f.textContent = '- ' + text
        f.style.left = r.left + 'px'; f.style.top = r.top + 'px'
        document.body.append(f)
        requestAnimationFrame(() => {
          f.style.transform = `translate(${t.left - r.left}px, ${t.top - r.top}px) scale(0.3)`; f.style.opacity = '0'
        })
        setTimeout(() => { f.remove(); render(); box.classList.add('bump'); setTimeout(() => box.classList.remove('bump'), 700) }, 700)
      } else render()
    },
  }
}

export function progress(bar) {
  const p = document.createElement('div'); p.className = 'progress'; bar.append(p)
  const f = () => { const h = document.documentElement; p.style.width = (100 * h.scrollTop / (h.scrollHeight - h.clientHeight || 1)) + '%' }
  addEventListener('scroll', f, { passive: true }); f()
}
