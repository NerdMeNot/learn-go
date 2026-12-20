// Long reads and Libraries: what their front pages, the home page and the article footer
// know about each page. It all comes from the pages' own frontmatter.
import { pathById } from './aiPath'
import { getCollection } from 'astro:content'
import { approx, minutes } from './readingTime'
// Libraries we list but haven't run ourselves yet. Each was checked on GitHub on 17 December
// 2026: it exists, isn't archived, and either had a push in the last 18 months or says on its
// card how long it has been quiet.
import more from '../data/more-libraries.json'

export const jobSlug = (s: string) => s.toLowerCase().replace(/[^a-z0-9]+/g, '-')

const GROUPS = [
  'Build a service', 'Build with AI', 'Work with data', 'Everyday utilities', 'Talk to other systems',
  'Files and media', 'The web and email', 'Build a command-line tool', 'Run it in production',
]

// The categories on /articles/, in the order it shows them. An article names its category
// in `read.shelf`.
export const SHELVES = [
  { name: 'Build the real thing', about: 'Take something you use every day. Write our own, break it, fix it.' },
  { name: "When it's in production", about: 'It worked on your laptop. These are about what happens next.' },
  { name: 'The basics, done properly', about: "Things you use every week and only sort of understand. Let's fix that." },
  { name: 'The ones with opinions', about: 'We pick a side, show the code, and tell you when we would be wrong.' },
]

// The long reads you can read today.
export const getReads = async () => (await getAllReads()).filter(r => !r.soon)

// Those, plus the ones that are planned.
export async function getAllReads() {
  const docs = await getCollection('docs', d => d.id.startsWith('articles/') && !!d.data.read)
  return docs
    .map(d => ({
      ...d.data.read!,
      id: d.id,
      href: `/${d.id}/`,
      title: d.data.sidebar?.label ?? d.data.title,
      time: `${approx(minutes(d.body ?? ''))} read`,
    }))
    .sort((a, b) => a.order - b.order)
}

export async function getLibraryGroups() {
  const docs = await getCollection('docs', d => d.id.startsWith('libraries/') && !!d.data.library)
  // A library with a page of its own links there. Until it has one, it links to its
  // section of the comparison page.
  const pages = await getCollection('docs', d => d.id.startsWith('libraries/') && !!d.data.lib)
  const rows = docs
    .map(d => {
      const job = d.id.replace('libraries/', '')
      const libs = d.data.library!.libs.map(l => {
        const page = pages.find(p => p.data.lib!.job === job && p.data.lib!.name === l.name)
        return { name: l.name, about: l.about, own: !!page, untested: !page && !!l.url, href: page ? `/${page.id}/` : (l.url ?? `/${d.id}/#${l.at}`) }
      })
      return { ...d.data.library!, libs, href: `/${d.id}/`, title: d.data.sidebar?.label ?? d.data.title }
    })
    .sort((a, b) => a.order - b.order)
  // The concurrency category is a page of the course, so it has no file under libraries/.
  const x = '/concurrency/x-sync/'
  rows.push({ order: 99, group: 'Run it in production', need: 'Run things in parallel', href: x, title: 'Concurrency', libs: [
    { name: 'errgroup', about: 'Run several things at once, wait for all of them, get the first error.', own: false, untested: false, href: `${x}#errgroup-a-waitgroup-that-knows-about-errors` },
    { name: 'semaphore', about: 'Limit how much runs at once, when some jobs are heavier than others.', own: false, untested: false, href: `${x}#semaphore-limits-by-weight-with-a-context` },
    { name: 'singleflight', about: 'When fifty callers ask for the same thing, do the work once.', own: false, untested: false, href: `${x}#singleflight-one-call-for-many-callers` },
    { name: 'rate', about: 'A token bucket: no more than N calls a second.', own: false, untested: false, href: `${x}#rate-a-token-bucket` },
  ] })
  for (const m of more) {
    // A job with no comparison page is named by its slug in a library page's `lib.job`.
    const libs = m.libs.map(l => {
      const page = pages.find(p => p.data.lib!.job === jobSlug(m.need) && p.data.lib!.name === l.name)
      return { name: l.name, about: l.about, own: !!page, untested: !page && l.url.startsWith('http'), href: page ? `/${page.id}/` : l.url }
    })
    const job = rows.find(r => r.need === m.need)
    if (job) job.libs.push(...libs)
    else rows.push({ order: (m as { order?: number }).order ?? 100, group: m.group, need: m.need, href: '', title: m.need, libs })
  }
  const at = (g: string) => (GROUPS.indexOf(g) + 1 || GROUPS.length + 1)
  return Map.groupBy(rows.sort((a, b) => at(a.group) - at(b.group)), r => r.group)
}

// Go and AI. The pages are planned here and written one at a time: an entry becomes a link
// as soon as src/content/docs/ai/<id>.mdx exists, and says "Coming" until then.
const AI = [
  { group: 'Write Go with an AI assistant', about: "An assistant's Go usually compiles, passes its own tests and says it's done. The gaps are what nobody told it and what no test checks. Watch it happen, learn to check for it, and learn what to tell it.", pages: [
    ['ai-write-better-go', 'We tried to make an AI write better Go. The code didn\'t change.', 'Thirty recorded sessions, with our Go advice and without it. Then a broken program that our own test gives full marks.', '/articles/ai-write-better-go/'],
    ['review', 'Seven things to check in a diff an AI wrote', 'Every first reply made the same two promises and no test touched either. Seven habits, each settled by a real run.'],
    ['guardrails', 'Ten bugs, and the guards that caught them', 'I planted ten bugs and ran every guard on all of them. go vet and staticcheck caught none. Here is what did.'],
    ['starter', 'The Go project that says no for itself', 'Delete a mutex and go test stays green; task check goes red. Linters, -race, CI and AGENTS.md, with runs of it refusing a race, a dropped error and a messy file.'],
    ['briefing', "What to tell an assistant that the code can't show", 'All six sessions limited by IP because nobody said callers send an X-API-Key. Which sentences change the code, which change nothing, and a template.'],
    ['learning', 'Learning Go without outsourcing it', 'How to use an assistant and still be the one who understands the code: predict, ask why, check with go doc and -race, plus what two studies found.'],
    ['checklist', 'The one-page checklist', 'Before you ask, while you read the diff, before you merge. One printed page, and every line links to the run that earned it.'],
    ['field-test', 'The same code scored 1 and 10', 'Twelve hidden checks: 1 of 12 as the steering left it, 10 with one setting changed and not a byte of code, and why the plan-first miss is our own fault.'],
  ] },
  { group: 'Build AI things in Go', ordered: true, about: 'One project in five pages. gohelp is an assistant that lives in your Go repo, and each page gives it one more ability: call a model, use tools, use your own tools, search your docs, talk. Read them in order, or start from any page with the snapshot it gives you.', pages: [
    ['first-call', 'Your first model call dies mid-sentence', "A timeout that kills a healthy answer, a retry loop that hammers a recovering server, a Ctrl-C that waits three seconds: build the client that doesn't."],
    ['coding-agent', 'A coding agent is a for loop', 'The whole agent is a 42-line loop, with a script standing in for the model. Then a symlink leaks a diary, an approved command never returns, and a cat overflows the context window.', '/articles/coding-agent-is-a-for-loop/'],
    ['mcp-server', 'Write an MCP server, then break it five ways', 'A tool for an assistant, in Go. The first draft worked, then handed over a file it was never given.'],
    ['rag', 'Search your own docs, and prove it works', 'Keyword search answered a question about a local dependency with a paragraph on project layout. Embeddings, chunks, Postgres, and a 52-question exam.'],
    ['voice-agent', '200 milliseconds: a voice agent in Go', 'On average people answer a yes/no question about 200 ms after it ends. Our first voice agent took 5.5 seconds, then talked over the caller. A pretend call (scripted caller, stand-in model, a hum for a voice), real timing code, and where the rest went.', '/articles/voice-agent-in-go/'],
  ] },
]

export async function getAiGroups() {
  const docs = await getCollection('docs', d => !d.data.draft && !d.data.read?.soon)
  const byId = new Map(docs.map(d => [d.id, d]))
  return AI.map(g => ({
    group: g.group,
    about: g.about,
    ordered: !!(g as any).ordered,
    pages: g.pages.map(([id, title, dek, elsewhere]) => {
      const doc = byId.get(elsewhere ? elsewhere.replace(/^\/|\/$/g, '') : `ai/${id}`)
      return { id, title, dek, build: pathById.get(id)?.build, href: doc ? (elsewhere ?? `/ai/${id}/`) : undefined, time: doc ? `${approx(minutes(doc.body ?? ''))} read` : '' }
    }),
  }))
}
