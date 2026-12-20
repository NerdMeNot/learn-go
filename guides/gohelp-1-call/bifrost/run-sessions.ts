/**
 * Runs the bf-* sessions of guide gohelp-1-call, the ones that need the Bifrost binary, offline.
 *
 *   guides/gohelp-1-call/bifrost/fetch.sh                           # once, with network
 *   cd website && bun ../guides/gohelp-1-call/bifrost/run-sessions.ts [session-name ...]
 *
 * `bun run extract` cannot run these: its container has no network-less mount for guides/.bifrost. So this
 * does the same job the extract would, with two differences: the container runs with `--network none`, and
 * guides/.bifrost (the gateway binary, the Go modules, the price sheets) is mounted read-only at /opt/bifrost, and
 * guides/gohelp (the spine) read-only at /opt/gohelp, from which the bf-mcp session builds page 3's godoc-mcp.
 * The result goes into the same run cache under the same key (a hash of the runner and the session's files and
 * steps), so the next `bun run extract --only guide:gohelp-1-call` finds these sessions already run.
 */
import { createHash } from 'node:crypto'
import { existsSync, readFileSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { loadGuides } from '../../../website/scripts/guides.ts'

const REPO = resolve(import.meta.dir, '../../..')
const RUNNER_DIR = join(REPO, 'tools', 'runner')
const sha = (s: string) => createHash('sha256').update(s).digest('hex').slice(0, 16)
// the same two lines as website/scripts/extract.ts
const dockerfile = readFileSync(join(RUNNER_DIR, 'Dockerfile'), 'utf8').split('\n').filter(l => !/^\s*#/.test(l)).join('\n')
const runPy = readFileSync(join(RUNNER_DIR, 'run.py'), 'utf8').split('\n').filter(l => !l.includes('hash-exempt')).join('\n')
const RUNNER_HASH = sha(dockerfile + runPy)

const bifrost = join(REPO, 'guides', '.bifrost')
if (!existsSync(join(bifrost, 'bifrost-http'))) { console.error('run guides/gohelp-1-call/bifrost/fetch.sh first'); process.exit(1) }

const want = process.argv.slice(2)
const [guide] = loadGuides(join(REPO, 'guides'), s => sha(RUNNER_HASH + s), id => id === 'gohelp-1-call')
const jobs = Object.entries(guide.jobs).filter(([n]) => n.startsWith('bf-') && (!want.length || want.includes(n))).map(([, { dir, ...j }]) => j)
console.log(`running ${jobs.length} sessions with --network none`)

const p = Bun.spawn(['docker', 'run', '-i', '--rm', '--network', 'none', '--platform', 'linux/arm64', '--security-opt', 'seccomp=unconfined',
  '-v', `${join(RUNNER_DIR, 'run.py')}:/opt/runner/run.py:ro`, '-v', `${bifrost}:/opt/bifrost:ro`, '-v', `${join(REPO, 'guides', 'gohelp')}:/opt/gohelp:ro`, 'learngo-runner:dev'],
  { stdin: new Blob([JSON.stringify(jobs)]), stdout: 'pipe', stderr: 'inherit' })
const text = await new Response(p.stdout).text()
if ((await p.exited) !== 0) throw new Error('runner failed')

const cacheFile = join(REPO, 'website', 'src', 'data', 'guides', 'gohelp-1-call.runs.json')
const cache = existsSync(cacheFile) ? JSON.parse(readFileSync(cacheFile, 'utf8')) : {}
for (const r of JSON.parse(text) as any[]) cache[r.key] = r
writeFileSync(cacheFile, JSON.stringify(Object.fromEntries(Object.entries(cache).sort(([a], [b]) => a < b ? -1 : 1)), null, 1) + '\n')
console.log('cache updated:', cacheFile)
