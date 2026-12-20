// The "Build AI things in Go" shelf, in the order we suggest reading it, and what each page is for.
// One place feeds the shelf, the box at the top of each page and the "next" link at the end of it.
// Every line here must stay true to what the page does: check it when a page changes.
export interface PathStep {
  id: string
  href: string
  title: string
  build: string      // what gohelp can do at the end of this page
  learn: string[]    // what you can do afterwards, plain words
  before: string     // what to bring
}

// gohelp is the one project behind all five pages: an assistant that lives in your Go repo.
// Each page adds one ability and ends with a snapshot (guides/gohelp/stepN) you can run.
export const AI_PATH: PathStep[] = [
  {
    id: 'first-call', href: '/ai/first-call/', title: 'Your first model call dies mid-sentence',
    build: 'stream an answer: gohelp ask "question", written with nothing but net/http (run here against a stand-in server, not the real API).',
    learn: [
      'Watch a healthy stream get killed by a timeout, then see what is actually on the wire',
      'Set timeouts that do not cut the answer off in the middle of a sentence',
      'Retry the failures worth retrying, cancel cleanly on Ctrl-C, and print what the call cost',
    ],
    before: 'Go that makes an HTTP request. Nothing else: gohelp starts here, empty.',
  },
  {
    id: 'coding-agent', href: '/articles/coding-agent-is-a-for-loop/', title: 'A coding agent is a for loop',
    build: 'read your repo, run its tests after asking, and fix a failing one.',
    learn: [
      'Give a model tools and run the loop that lets it use them',
      'Keep file access inside one folder and put a timeout on commands',
      'Make it ask before it runs anything',
    ],
    before: 'gohelp from the page before (you can start from its snapshot).',
  },
  {
    id: 'mcp-server', href: '/ai/mcp-server/', title: 'Write an MCP server, then break it five ways',
    build: 'look up real go doc output through an MCP server you wrote, and see how the same server plugs into Claude Code.',
    learn: [
      'Read and write the protocol by hand, and watch a first draft that works leak, hang and break',
      'Avoid the traps that hang or break a server',
      'Test it without starting a process, and plug it into an assistant',
    ],
    before: 'gohelp with its tool loop (the page before).',
  },
  {
    id: 'rag', href: '/ai/rag/', title: 'Search your own docs, and prove it works',
    build: 'answer from your documentation, and find out with 52 questions whether its search is any good.',
    learn: [
      'Turn text into embeddings and split documents into chunks',
      'Store vectors in Postgres with pgvector',
      'Score a search by recall and rank, and spot a score that flatters it',
    ],
    before: 'gohelp with its tools (the page before). Go and basic SQL.',
  },
  {
    id: 'voice-agent', href: '/articles/voice-agent-in-go/', title: '200 milliseconds: a voice agent in Go',
    build: 'take a phone call: it decides when you have finished, starts answering early and stops when you interrupt (with a stand-in voice and a simulated line).',
    learn: [
      'See audio as numbers arriving fifty times a second',
      'Decide when the caller has finished talking, and start before the last step is done',
      'Stop talking when interrupted',
    ],
    before: 'gohelp from the page before. Goroutines and channels. This page is about timing more than about the model.',
  },
]

export const pathById = new Map(AI_PATH.map((s, i) => [s.id, { ...s, n: i + 1, next: AI_PATH[i + 1] }]))
