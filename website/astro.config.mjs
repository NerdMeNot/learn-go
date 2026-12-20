// Learn Go (even with all your past baggage) — learninggo.nerdmenot.in
//
// The same engine as the sister Rust site: Starlight owns `src/content/docs/**` for what it
// does well (sidebar, search, keyboard nav, heading anchors, a11y), lessons are pages built
// from src/data (src/pages/learn/[id].astro), and the landing page is a plain Astro route.
import { defineConfig } from 'astro/config'
import starlight from '@astrojs/starlight'
import sitemap from '@astrojs/sitemap'
import { execFileSync } from 'node:child_process'
import { readFileSync, readdirSync, existsSync } from 'node:fs'

// Lessons are pages built from src/data, so the sidebar for them is built here from the
// index the extract script writes. Only lessons that exist appear.
const lessons = JSON.parse(readFileSync(new URL('./src/data/lessons.json', import.meta.url), 'utf8'))
const PARTS = [
  ['syntax', 'Syntax'], ['data', 'Data'], ['behaviour', 'Behaviour'], ['conventions', 'Conventions'], ['concurrency', 'Concurrency'], ['concurrency-depth', 'Concurrency in depth'],
]
// Pages that are written in batches: a sidebar entry appears once its file exists.
const docPages = (dir, ids) => ids.filter(id => existsSync(new URL(`./src/content/docs/${dir}/${id}.mdx`, import.meta.url))).map(id => ({ slug: `${dir}/${id}` }))
// A page about one library (`lib:` in its frontmatter) sits under its job in the sidebar.
const LIB_DIR = new URL('./src/content/docs/libraries/', import.meta.url)
const libraryPages = readdirSync(LIB_DIR).filter(f => f.endsWith('.mdx')).flatMap(f => {
  const m = readFileSync(new URL(f, LIB_DIR), 'utf8').match(/^lib:\n  name: .*\n  job: "([^"]+)"/m)
  return m ? [{ job: m[1], slug: `libraries/${f.slice(0, -4)}` }] : []
})
const libraryLinks = ids => {
  const nested = docPages('libraries', ids).flatMap(page => {
    const own = libraryPages.filter(p => `libraries/${p.job}` === page.slug).map(p => ({ slug: p.slug }))
    return own.length ? [page, { label: 'One by one', items: own }] : [page]
  })
  // Pages for a job that has no comparison page. HTTP routers are what people look for first.
  const web = libraryPages.filter(p => p.job === 'serve-an-http-api').map(p => ({ slug: p.slug }))
  const rest = libraryPages.filter(p => !ids.includes(p.job) && p.job !== 'serve-an-http-api').map(p => ({ slug: p.slug }))
  const own = [...nested, { label: 'Serve an HTTP API', items: web }]
  return rest.length ? [...own, { label: 'More libraries', items: rest }] : own
}
const lessonLinks = part =>
  lessons.filter(l => l.part === part).map(l => ({ label: `${l.order}. ${l.title}`, link: `/learn/${l.id}/` }))

// <lastmod> for the sitemap: when the files a page is built from last changed in git.
// A lesson is its whole folder (prose and programs); a guide page is its .mdx file. Pages
// with no single source (the home page, the error index) are left without one.
const SITE = 'https://learninggo.nerdmenot.in'
const REPO = new URL('..', import.meta.url).pathname
const gitDate = path => {
  try { return execFileSync('git', ['log', '-1', '--format=%cI', '--', path], { cwd: REPO, encoding: 'utf8' }).trim() || undefined }
  catch { return undefined }
}
const lessonDirs = Object.fromEntries(lessons.map(l => [l.id, l.dir]))
const sourceOf = url => {
  const path = new URL(url).pathname.replace(/^\/|\/$/g, '')
  const lesson = path.match(/^learn\/([^/]+)$/)
  if (lesson) return lessonDirs[lesson[1]] && `lessons/${lessonDirs[lesson[1]]}`
  for (const ext of ['mdx', 'md']) {
    const f = `website/src/content/docs/${path}.${ext}`
    if (path && existsSync(REPO + f)) return f
  }
}

export default defineConfig({
  site: SITE,
  // Two long reads changed their addresses when their titles stopped saying things that were no longer true.
  redirects: {
    '/articles/coding-agent-in-400-lines': '/articles/coding-agent-is-a-for-loop/',
    '/articles/voice-agent-livekit': '/articles/voice-agent-in-go/',
  },
  // Lesson pages import lessons/*/lesson.mdx from outside website/.
  vite: { server: { fs: { allow: ['..'] } } },
  integrations: [
    // Starlight adds a plain sitemap when there is none; this one adds <lastmod>.
    sitemap({
      // Pages that exist but are not part of the site (they carry a noindex meta tag too):
      // long reads that haven't been written yet.
      filter(page) {
        const src = sourceOf(page)
        return !(src?.includes('/articles/') && /^  soon: true$/m.test(readFileSync(REPO + src, 'utf8')))
      },
      serialize(item) {
        const src = sourceOf(item.url)
        const lastmod = src && gitDate(src)
        return lastmod ? { ...item, lastmod } : item
      },
    }),
    starlight({
      title: 'Learn Go',
      description:
        'Go for people who already know another language. Every lesson puts a Go program next ' +
        'to the same program in Python, TypeScript, Ruby, PHP, Java, Kotlin, C#, C or C++, then ' +
        'runs the code that looks fine and shows what really happens.',
      favicon: '/icon.svg',
      routeMiddleware: './src/routeData.ts',
      customCss: ['./src/styles/fonts.css', './src/styles/theme.css', './src/styles/sections.css', './src/styles/lesson.css', './src/styles/motion.css', './src/styles/print.css'],
      components: {
        Head: './src/components/Head.astro',
        PageTitle: './src/components/PageTitle.astro',
        ThemeSelect: './src/components/ThemeSelect.astro',
        Header: './src/components/Header.astro',
        Footer: './src/components/Footer.astro',
        PageSidebar: './src/components/PageSidebar.astro',
        Sidebar: './src/components/Sidebar.astro',
      },
      // A light code theme in light mode, dark in dark.
      expressiveCode: {
        themes: ['github-dark', 'github-light'],
        styleOverrides: {
          borderRadius: '8px',
          codeFontFamily: 'var(--lr-mono)',
        },
      },
      // TODO: add `social` and `editLink` once the GitHub repo exists.
      lastUpdated: true,
      pagination: true,
      head: [
        // The same card for every page unless a page names its own: shared links get a picture.
        // design/social-card.html renders it (sh design/render.sh); re-run after the final logo.
        { tag: 'meta', attrs: { property: 'og:image', content: 'https://learninggo.nerdmenot.in/social-card.png' } },
        { tag: 'meta', attrs: { property: 'og:image:width', content: '1200' } },
        { tag: 'meta', attrs: { property: 'og:image:height', content: '630' } },
        { tag: 'meta', attrs: { name: 'twitter:image', content: 'https://learninggo.nerdmenot.in/social-card.png' } },
        // Fonts are served from /fonts (src/styles/fonts.css). The three faces every page
        // paints with are preloaded so a page change never swaps them in late.
        ...['atkinson-hyperlegible-normal-400', 'bricolage-grotesque-normal-600', 'fredoka-normal-600'].map(f => ({
          tag: 'link',
          attrs: { rel: 'preload', as: 'font', type: 'font/woff2', href: `/fonts/${f}.woff2`, crossorigin: true },
        })),
      ],
      sidebar: [
        {
          label: 'Start here',
          collapsed: true,
          items: [
            ...docPages('start', ['why-go', 'how-go-thinks', 'errors-and-returns', 'first-project', 'modules']),
            { label: 'Reading Go errors', link: '/errors/' },
          ],
        },
        // The daily game: five real programs, guess what each does when it runs.
        {
          label: 'Learn Go',
          items: PARTS.map(([id, label]) => ({
            label,
            // Only the part you are in is open; Starlight opens a collapsed group that holds the current page.
            collapsed: true,
            // Guide pages that belong with a part's lessons come after them.
            items: [...lessonLinks(id), ...(id === 'concurrency-depth' ? docPages('concurrency', ['x-sync']) : [])],
          })).filter(g => g.items.length > 0),
        },
        { label: 'Standard library', collapsed: true, items: [...docPages('std', ['tour']), ...lessonLinks('std')] },
        { label: 'Testing', collapsed: true, items: lessonLinks('testing') },
        { label: 'Performance and memory', collapsed: true, items: lessonLinks('performance') },
        // Long reads and Libraries are not part of the course sidebar: see src/routeData.ts.
        { label: 'Long reads', items: docPages('articles', ['crawler-that-wouldnt-stop', 'job-queue-kill-9', 'thundering-herd', 'finding-the-slow-line']) },
        { label: 'Go with AI', items: docPages('ai', ['review', 'guardrails', 'starter', 'briefing', 'learning', 'checklist', 'field-test', 'first-call', 'mcp-server', 'rag']) },
        { label: 'Tooling', collapsed: true, items: docPages('tooling', ['go-command', 'go-tool', 'generate', 'taskfile', 'database-workflow']) },
        // The Libraries section: the index page, then the categories in the order of its table.
        // `concurrency` is a slot for a page of its own; the index links /concurrency/x-sync/ meanwhile.
        {
          label: 'Libraries',
          collapsed: true,
          items: [
            ...libraryLinks(['how-we-pick',
              'databases', 'cli-config', 'logging-observability', 'testing', 'http-clients', 'messaging-rpc', 'caching',
              'serialization', 'binary-formats', 'dependency-injection', 'concurrency', 'data-pipelines', 'validation', 'time-scheduling',
              'security', 'auth-tokens', 'tui',
            ]),
          ],
        },
        { label: 'Go for your language', collapsed: true, items: docPages('for', ['python', 'typescript', 'ruby', 'php', 'java', 'kotlin', 'csharp', 'c', 'cpp']) },
        { label: 'Checkpoints', collapsed: true, items: docPages('checkpoints', ['syntax', 'data', 'behaviour', 'concurrency', 'std']) },
        { label: 'Cheat sheets', collapsed: true, items: docPages('cheatsheets', ['syntax']) },
      ].filter(g => !g.items || g.items.length > 0),
    }),
  ],
})
