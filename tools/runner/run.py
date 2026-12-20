"""Compile and run programs inside the runner image.

    docker run -i --rm learngo-runner < jobs.json > results.json
    docker run --rm learngo-runner versions

A job is {"key", "lang", "mode", "code"} (one file), or {"key", "lang": "go", "mode": "test",
"files": {path: text}} (a package and its tests). For each one this builds the program the
way the page says (go, kotlinc, tsc, javac, dotnet, gcc, g++; Python, Ruby and PHP have no
build step), runs it, and reports what a reader would see in their terminal.

Go programs are built and run the way a reader would: in a module folder made with
`go mod init example`, by `go run .`. The folder is /home/you/example, so a stack trace shows
a path like the one on the reader's own machine, and Go is in /usr/local/go, where its
installer puts it. Every Go program also goes through `gofmt -l` and `go vet`, so the extract
can insist that what the site shows is formatted and vet-clean (or, for a vet gotcha, that
vet really complains).

Programs run under a pseudo-terminal, not a pipe. Through a pipe, C's printf and
Python's print buffer their output, so a crash loses lines a terminal would have shown,
and stdout and stderr come out in the wrong order. A pty gives the terminal's behaviour.

Each program runs twice. If the two runs print different things, the result says so
(`stable: false`): a lesson that shows one run of a racy or map-ordered program has to
say that the output varies, or fix the program.
"""

import json
import os
import pty
import re
import select
import shutil
import signal
import subprocess
import sys
import time

TIMEOUT = 30
JOB = '/tmp/job'
GO_DIR = '/home/you/example'
GO_OLD = 'go1.21.13'
ANSI = re.compile(r'\x1b\[[0-9;?]*[A-Za-z]')
EXIT_STATUS = re.compile(r'\nexit status (\d+)\n?$')


def sh(cmd, cwd, timeout=300, env=None):
    """Run a build step; return (ok, combined output)."""
    p = subprocess.run(cmd, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                       timeout=timeout, env={**os.environ, **(env or {})})
    return p.returncode == 0, p.stdout.decode('utf-8', 'replace')


def run_pty(cmd, cwd, env=None, timeout=None):
    """Run the program as a terminal would. Returns (exit code or None, output, timed out)."""
    limit = timeout or TIMEOUT
    master, slave = pty.openpty()
    start = time.time()
    p = subprocess.Popen(cmd, cwd=cwd, stdin=subprocess.DEVNULL, stdout=slave, stderr=slave,
                         env={**os.environ, 'PYTHONUNBUFFERED': '1', 'NO_COLOR': '1', 'NODE_DISABLE_COLORS': '1',
                              'TERM': 'dumb', **(env or {})},
                         start_new_session=True)
    os.close(slave)
    chunks, timed_out = [], False
    while True:
        if not timed_out and time.time() - start > limit:
            os.killpg(p.pid, signal.SIGKILL)
            timed_out = True
        r, _, _ = select.select([master], [], [], 0.1)
        if r:
            try:
                data = os.read(master, 65536)
            except OSError:
                data = b''
            if not data:
                break
            chunks.append(data)
        elif p.poll() is not None:
            # drain whatever is left
            try:
                while True:
                    data = os.read(master, 65536)
                    if not data:
                        break
                    chunks.append(data)
            except OSError:
                pass
            break
    p.wait()
    os.close(master)
    out = b''.join(chunks).decode('utf-8', 'replace').replace('\r\n', '\n').replace('\r', '\n')
    # A terminal invites colour. The page shows plain text, so drop any escape codes.
    out = ANSI.sub('', out)
    return p.returncode, out, timed_out


def clear_leftovers(path):  # hash-exempt
    """Stop what an earlier session left running in `path`, then remove the folder."""  # hash-exempt
    for _ in range(50):  # hash-exempt
        for pid in filter(str.isdigit, os.listdir('/proc')):  # hash-exempt
            try:  # hash-exempt
                if int(pid) != os.getpid() and os.readlink(f'/proc/{pid}/cwd').startswith(path):  # hash-exempt
                    os.kill(int(pid), signal.SIGKILL)  # hash-exempt
            except OSError:  # hash-exempt
                pass  # hash-exempt
        time.sleep(0.1)  # hash-exempt
        shutil.rmtree(path, ignore_errors=True)  # hash-exempt
        if not os.path.exists(path):  # hash-exempt
            return  # hash-exempt
# hash-exempt
# hash-exempt
def fresh(dirname):
    path = dirname if dirname.startswith('/') else os.path.join(JOB, dirname)
    shutil.rmtree(path, ignore_errors=True)
    # A server an earlier session left behind can still be writing here.  # hash-exempt
    if os.path.exists(path):  # hash-exempt
        clear_leftovers(path)  # hash-exempt
    os.makedirs(path)
    return path


def write(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, 'w') as f:
        f.write(text)


# ---------------------------------------------------------------- Go
# Modes: race (built and run with -race), go121 (the older Go, with `go 1.21` in go.mod),
# vet (staticcheck runs too), test (`go test` on a package and its _test.go file).

def go_job(job):
    t0 = time.time()
    mode = job.get('mode')
    gobin = GO_OLD if mode == 'go121' else 'go'
    race = ['-race'] if mode == 'race' else []
    # The race detector needs cgo; everything else builds without it, as on a machine
    # with no C compiler.
    env = {'CGO_ENABLED': '1' if race else '0', 'GOPROXY': 'off', 'GOFLAGS': '-mod=mod'}
    d = fresh(GO_DIR)
    files = job.get('files') or {'main.go': job['code']}
    for path, text in files.items():
        write(os.path.join(d, path), text)
    if 'go.mod' not in files:
        sh([gobin, 'mod', 'init', 'example'], d, env=env)
    result = {'key': job['key']}
    if mode == 'test':
        compiled, compile_out = sh(['go', 'test', '-c', '-o', '/tmp/test.bin', '.'], d, env=env)
    else:
        compiled, compile_out = sh([gobin, 'build', *race, '-o', '/tmp/prog', '.'], d, env=env)
    result.update(compiled=compiled, compile_out=compile_out)
    _, unformatted = sh(['gofmt', '-l', '.'], d)
    result['gofmt'] = unformatted.split()
    if compiled:
        ok, out = sh([gobin, 'vet', '.'], d, env=env)
        result.update(vet_ok=ok, vet_out=out)
        if mode == 'vet':
            ok, out = sh(['staticcheck', './...'], d, env=env)
            result.update(staticcheck_ok=ok, staticcheck_out=out)
    if compiled and job.get('run', True):
        argv = ['go', 'test'] if mode == 'test' else [gobin, 'run', *race, '.']

        def once():
            code, out, timed_out = run_pty(argv, d, env, job.get('timeout'))
            # `go run` reports the program's own exit status on its last line and exits 1
            # itself; the status the program chose is the one that means something.
            m = EXIT_STATUS.search(out)
            if mode != 'test' and code != 0 and m:
                code = int(m.group(1))
            return code, out, timed_out
        code, out, timed_out = once()
        result.update(exit=code, out=out, timed_out=timed_out)
        if not timed_out and time.time() - t0 < 20:
            code2, out2, _ = once()
            result['stable'] = (code2 == code and out2 == out)
            if not result['stable']:
                result['out_2'] = out2
                result['exit_2'] = code2
    result['seconds'] = round(time.time() - t0, 2)
    return result


def go_test_job(job):  # hash-exempt
    # A test snippet: a package and its _test.go files, run with `go test` and the  hash-exempt
    # snippet's flags (-v, -race, -cover, -bench, -fuzz...). Mode gotest121 uses Go 1.21.13.  hash-exempt
    t0 = time.time()  # hash-exempt
    gobin = GO_OLD if job['mode'] == 'gotest121' else 'go'  # hash-exempt
    args = list(job.get('args') or [])  # hash-exempt
    race = '-race' in args  # hash-exempt
    env = {'CGO_ENABLED': '1' if race else '0', 'GOPROXY': 'off', 'GOFLAGS': '-mod=mod'}  # hash-exempt
    d = fresh(GO_DIR)  # hash-exempt
    files = job['files']  # hash-exempt
    for path, text in files.items():  # hash-exempt
        write(os.path.join(d, path), text)  # hash-exempt
    if 'go.mod' not in files:  # hash-exempt
        sh([gobin, 'mod', 'init', 'example'], d, env=env)  # hash-exempt
    result = {'key': job['key']}  # hash-exempt
    compiled, compile_out = sh([gobin, 'test', '-c', *(['-race'] if race else []), '-o', '/tmp/test.bin', '.'], d, env=env)  # hash-exempt
    result.update(compiled=compiled, compile_out=compile_out)  # hash-exempt
    _, unformatted = sh(['gofmt', '-l', '.'], d)  # hash-exempt
    result['gofmt'] = unformatted.split()  # hash-exempt
    if compiled:  # hash-exempt
        ok, out = sh([gobin, 'vet', '.'], d, env=env)  # hash-exempt
        result.update(vet_ok=ok, vet_out=out)  # hash-exempt
    if compiled:  # hash-exempt
        argv = [gobin, 'test', *args]  # hash-exempt
        def once():  # hash-exempt
            # A fuzz run writes what it finds into testdata/; start each run from the files given.  hash-exempt
            if not any(p.startswith('testdata/fuzz/') for p in files):  # hash-exempt
                shutil.rmtree(os.path.join(d, 'testdata', 'fuzz'), ignore_errors=True)  # hash-exempt
            return run_pty(argv, d, env, job.get('timeout'))  # hash-exempt
        code, out, timed_out = once()  # hash-exempt
        result.update(exit=code, out=out, timed_out=timed_out)  # hash-exempt
        if not timed_out and time.time() - t0 < 20:  # hash-exempt
            code2, out2, _ = once()  # hash-exempt
            result['stable'] = (code2 == code and out2 == out)  # hash-exempt
            if not result['stable']:  # hash-exempt
                result['out_2'] = out2  # hash-exempt
                result['exit_2'] = code2  # hash-exempt
    result['seconds'] = round(time.time() - t0, 2)  # hash-exempt
    return result  # hash-exempt
# ---------------------------------------------------------------- the other languages
# Each returns (compiled, compile output, argv to run, cwd, extra env).

COROUTINES = '/opt/kotlinc/lib/kotlinx-coroutines-core-jvm.jar'  # hash-exempt
def build_kotlin(job):
    d = fresh('kotlin')
    write(f'{d}/Main.kt', job['code'])
    if 'kotlinx.coroutines' in job['code']:  # hash-exempt
        # Kotlin's own concurrency is kotlinx.coroutines, a library that ships with kotlinc  hash-exempt
        # (in its lib/): on the classpath to compile and to run. Programs without it are  hash-exempt
        # built exactly as before.  hash-exempt
        ok, out = sh(['kotlinc', '-cp', COROUTINES, 'Main.kt', '-include-runtime', '-d', 'main.jar'], d)  # hash-exempt
        return ok, out, ['java', '-cp', f'main.jar:{COROUTINES}', 'MainKt'], d, {}  # hash-exempt
    ok, out = sh(['kotlinc', 'Main.kt', '-include-runtime', '-d', 'main.jar'], d)
    return ok, out, ['java', '-jar', 'main.jar'], d, {}


def build_python(job):
    d = fresh('python')
    write(f'{d}/main.py', job['code'])
    return True, '', ['python3', 'main.py'], d, {}


def build_ruby(job):
    d = fresh('ruby')
    write(f'{d}/main.rb', job['code'])
    return True, '', ['ruby', 'main.rb'], d, {}


def build_php(job):
    d = fresh('php')
    write(f'{d}/main.php', job['code'])
    # No php.ini: PHP's built-in defaults, which report every error and warning.
    return True, '', ['php', 'main.php'], d, {}


def build_typescript(job):
    d = fresh('typescript')
    write(f'{d}/main.ts', job['code'])
    # TypeScript 6+ loads no @types by default, and emits ES modules unless told the
    # program is a Node script. These are the flags a Node project's tsconfig sets.
    ok, out = sh(['tsc', '--strict', '--module', 'nodenext', '--types', 'node', 'main.ts'], d)
    return ok, out, ['node', 'main.js'], d, {}


def build_java(job):
    d = fresh('java')
    write(f'{d}/Main.java', job['code'])
    ok, out = sh(['javac', 'Main.java'], d)
    return ok, out, ['java', 'Main'], d, {}


def build_csharp(job):
    # One project, reused: copying a restored project per job costs more than building.
    d = os.path.join(JOB, 'csharp')
    if not os.path.isdir(d):
        shutil.copytree('/opt/templates/csharp', d)
    write(f'{d}/Program.cs', job['code'])
    ok, out = sh(['dotnet', 'build', '--no-restore', '-v', 'q', '-nologo', '-clp:NoSummary'], d)
    # MSBuild prints each diagnostic with the project's absolute path, twice.
    lines, seen = [], set()
    for line in out.splitlines():
        line = line.replace(d + '/', '').strip()
        line = re.sub(r'\s*\[[^\]]*\.csproj\]$', '', line)
        if re.match(r'^Program\.cs\(\d+,\d+\): (error|warning)', line) and line not in seen:
            seen.add(line)
            lines.append(line)
    return ok, '\n'.join(lines) + ('\n' if lines else ''), ['dotnet', 'bin/Debug/net10.0/Program.dll'], d, {}


def build_c_like(job, compiler, std, src):
    d = fresh(job['lang'])
    write(f'{d}/{src}', job['code'])
    mode = job.get('mode')
    if mode == 'asan':
        flags = ['-fsanitize=address', '-g']
    elif mode == 'tsan':
        flags = ['-fsanitize=thread', '-g']
    else:
        flags = ['-Wall', '-Wextra']
    ok, out = sh([compiler, *std, *flags, src, '-o', 'main', '-lpthread'], d)
    env = {'ASAN_OPTIONS': 'detect_leaks=0:color=never', 'TSAN_OPTIONS': 'halt_on_error=0:color=never'} if mode else {}
    # ThreadSanitizer refuses to start under the address-space randomisation newer
    # kernels use; running with it switched off is the documented workaround.
    argv = ['setarch', os.uname().machine, '-R', './main'] if mode == 'tsan' else ['./main']
    return ok, out, argv, d, env


BUILD = {
    'kotlin': build_kotlin,
    'python': build_python,
    'ruby': build_ruby,
    'php': build_php,
    'typescript': build_typescript,
    'java': build_java,
    'csharp': build_csharp,
    'c': lambda j: build_c_like(j, 'gcc', [], 'main.c'),
    'cpp': lambda j: build_c_like(j, 'g++', ['-std=c++20'], 'main.cpp'),
}


# ---------------------------------------------------------------- sessions
# A session is a whole project plus a list of shell commands run in order, the way a
# guide page walks through them: `go mod init`, `go run .`, start a server and `curl` it.
#
# "go: downloading ..." lines depend on what is already in the module cache, so they are
# dropped unless a step says `raw`.
GO_NOISE = re.compile(r'^go: downloading .*$\n?', re.M)
GAUGE = re.compile(r'^##gauge (\w+)=(-?[0-9.]+)$')  # hash-exempt
def run_pty_rec(step, cwd, env):  # hash-exempt
    # A recorded step (`record: true` on its session): the same pty run as run_pty, but the output is kept  # hash-exempt
    # as frames (whole lines, with the ms since the step started), and `##gauge name=value` lines, which  # hash-exempt
    # a program prints when GAUGES=1, become samples in `gauges` and are dropped from the output.  # hash-exempt
    import codecs  # hash-exempt
    master, slave = pty.openpty()  # hash-exempt
    start = time.time()  # hash-exempt
    p = subprocess.Popen(['bash', '-c', step['cmd']], cwd=cwd, stdin=subprocess.DEVNULL, stdout=slave, stderr=slave,  # hash-exempt
                         env={**os.environ, 'PYTHONUNBUFFERED': '1', 'NO_COLOR': '1', 'NODE_DISABLE_COLORS': '1', 'TERM': 'dumb', **env, 'GAUGES': '1'},  # hash-exempt
                         start_new_session=True)  # hash-exempt
    os.close(slave)  # hash-exempt
    dec = codecs.getincrementaldecoder('utf-8')('replace')  # hash-exempt
    st = {'text': '', 'frames': [], 'gauges': {}}  # hash-exempt
    def take(final):  # hash-exempt
        ms = int((time.time() - start) * 1000)  # hash-exempt
        text = st['text']  # hash-exempt
        held = '' if final or not text.endswith('\r') else '\r'  # hash-exempt
        lines = (text[:len(text) - len(held)]).replace('\r\n', '\n').replace('\r', '\n').split('\n')  # hash-exempt
        rest = lines.pop()  # hash-exempt
        out = ''  # hash-exempt
        for line in lines:  # hash-exempt
            line = ANSI.sub('', line)  # hash-exempt
            m = GAUGE.match(line.strip())  # hash-exempt
            if m:  # hash-exempt
                v = float(m.group(2))  # hash-exempt
                st['gauges'].setdefault(m.group(1), []).append([ms, int(v) if v == int(v) else v])  # hash-exempt
            elif step.get('raw'):  # hash-exempt
                out += line + '\n'  # hash-exempt
            else:  # hash-exempt
                out += GO_NOISE.sub('', line + '\n')  # hash-exempt
        if final and rest:  # hash-exempt
            out += ANSI.sub('', rest)  # hash-exempt
            rest = ''  # hash-exempt
        st['text'] = rest + held  # hash-exempt
        if out:  # hash-exempt
            fr = st['frames']  # hash-exempt
            if fr and ms - fr[-1][2] < 40:  # hash-exempt
                fr[-1][1] += out  # hash-exempt
                fr[-1][2] = ms  # hash-exempt
            else:  # hash-exempt
                fr.append([ms, out, ms])  # hash-exempt
    limit, timed_out = step.get('timeout', 300), False  # hash-exempt
    while True:  # hash-exempt
        if not timed_out and time.time() - start > limit:  # hash-exempt
            os.killpg(p.pid, signal.SIGKILL)  # hash-exempt
            timed_out = True  # hash-exempt
        r, _, _ = select.select([master], [], [], 0.05)  # hash-exempt
        if r:  # hash-exempt
            try:  # hash-exempt
                data = os.read(master, 65536)  # hash-exempt
            except OSError:  # hash-exempt
                data = b''  # hash-exempt
            if not data:  # hash-exempt
                break  # hash-exempt
            st['text'] += dec.decode(data)  # hash-exempt
            take(False)  # hash-exempt
        elif p.poll() is not None:  # hash-exempt
            try:  # hash-exempt
                while True:  # hash-exempt
                    data = os.read(master, 65536)  # hash-exempt
                    if not data:  # hash-exempt
                        break  # hash-exempt
                    st['text'] += dec.decode(data)  # hash-exempt
            except OSError:  # hash-exempt
                pass  # hash-exempt
            take(False)  # hash-exempt
            break  # hash-exempt
    p.wait()  # hash-exempt
    os.close(master)  # hash-exempt
    st['text'] += dec.decode(b'', True)  # hash-exempt
    take(True)  # hash-exempt
    frames = [[f[0], f[1]] for f in st['frames']]  # hash-exempt
    return {'cmd': step['cmd'], 'exit': p.returncode, 'out': ''.join(f[1] for f in frames), 'timed_out': timed_out, 'frames': frames, 'gauges': st['gauges']}  # hash-exempt


def run_session(job):
    t0 = time.time()
    d = fresh('session')
    for path, text in job['files'].items():
        write(os.path.join(d, path), text)
    env = {'CGO_ENABLED': '0'}
    background, steps = [], []
    try:
        for step in job['steps']:
            cwd = os.path.join(d, step.get('cwd', '.'))
            if step.get('background'):
                log = open(os.path.join(JOB, f'bg-{len(background)}.log'), 'w+')
                p = subprocess.Popen(['bash', '-c', step['cmd']], cwd=cwd, stdout=log, stderr=subprocess.STDOUT,
                                     env={**os.environ, **env}, start_new_session=True)
                background.append((p, log))
                ready = re.compile(step.get('ready', '.'))
                deadline = time.time() + step.get('timeout', 240)
                while time.time() < deadline:
                    log.seek(0)
                    text = log.read()
                    if ready.search(text) or p.poll() is not None:
                        break
                    time.sleep(0.2)
                log.seek(0)
                out = log.read()
                steps.append({'cmd': step['cmd'], 'exit': p.poll(), 'out': out if step.get('raw') else GO_NOISE.sub('', out)})
                continue
            if job.get('record'):  # hash-exempt
                steps.append(run_pty_rec(step, cwd, env))  # hash-exempt
                continue  # hash-exempt
            code, out, timed_out = run_pty(['bash', '-c', step['cmd']], cwd, env, step.get('timeout', 300))
            if not step.get('raw'):
                out = GO_NOISE.sub('', out)
            steps.append({'cmd': step['cmd'], 'exit': code, 'out': out, 'timed_out': timed_out})
    finally:
        for p, log in background:
            try:
                os.killpg(p.pid, signal.SIGTERM)
            except ProcessLookupError:
                pass
            log.close()
    # Files the session created that the repo should pin (go.sum).
    collected = {}
    for path in job.get('collect', []):
        full = os.path.join(d, path)
        if os.path.isfile(full):
            with open(full) as f:
                collected[path] = f.read()
    return {'key': job['key'], 'steps': steps, 'collected': collected, 'seconds': round(time.time() - t0, 2)}


def run_job(job):
    if job.get('kind') == 'session':
        return run_session(job)
    if job['lang'] == 'go' and job.get('mode') in ('gotest', 'gotest121'):  # hash-exempt
        return go_test_job(job)  # hash-exempt
    if job['lang'] == 'go':
        return go_job(job)
    t0 = time.time()
    compiled, compile_out, argv, cwd, env = BUILD[job['lang']](job)
    result = {'key': job['key'], 'compiled': compiled, 'compile_out': compile_out}
    if compiled and job.get('run', True):
        code, out, timed_out = run_pty(argv, cwd, env, job.get('timeout'))
        result.update(exit=code, out=out, timed_out=timed_out)
        if not timed_out and time.time() - t0 < 20:
            code2, out2, _ = run_pty(argv, cwd, env, job.get('timeout'))
            result['stable'] = (code2 == code and out2 == out)
            if not result['stable']:
                result['out_2'] = out2
                result['exit_2'] = code2
    result['seconds'] = round(time.time() - t0, 2)
    return result


def versions():
    def first(cmd):
        try:
            return subprocess.run(cmd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT).stdout.decode().strip().splitlines()[0]
        except Exception as e:  # noqa: BLE001
            return f'unavailable: {e}'
    return {
        'go': first(['go', 'version']),
        'go_old': first([GO_OLD, 'version']),
        'staticcheck': first(['staticcheck', '-version']),
        'govulncheck': first(['sh', '-c', 'govulncheck -version | grep -i "^scanner"']),
        'python': first(['python3', '--version']),
        'typescript': first(['tsc', '--version']),
        'node': first(['node', '--version']),
        'ruby': first(['ruby', '--version']),
        'php': first(['php', '--version']),
        'java': first(['java', '-version']),
        'kotlin': first(['kotlinc', '-version']),
        'csharp': '.NET ' + first(['dotnet', '--version']),
        'c': first(['gcc', '--version']),
        'cpp': first(['g++', '--version']),
    }


def main():
    if sys.argv[1:] == ['versions']:
        print(json.dumps(versions(), indent=1))
        return
    jobs = json.load(sys.stdin)
    os.makedirs(JOB, exist_ok=True)
    # tsc finds @types/node by walking up from the program's folder.
    if not os.path.exists('/tmp/node_modules'):
        os.symlink('/opt/node/lib/node_modules', '/tmp/node_modules')
    results = []
    for i, job in enumerate(jobs, 1):
        try:
            r = run_job(job)
        except Exception as e:  # noqa: BLE001
            r = {'key': job['key'], 'runner_error': repr(e)}
        results.append(r)
        print(f"[{i}/{len(jobs)}] {job['key']} {r.get('seconds', '?')}s", file=sys.stderr, flush=True)
    json.dump(results, sys.stdout)


if __name__ == '__main__':
    main()
