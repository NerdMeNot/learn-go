#!/usr/bin/env python3
"""golab: a tiny stdio MCP server that lets an assistant run `go test|vet|run|build` safely.

Nothing the assistant writes ever runs on the host. Every call runs inside a throwaway Docker
container made from the runner image, with:

    --network none                no network at all (not even DNS)
    --memory/--cpus/--pids-limit  hard resource limits
    --read-only root, --cap-drop ALL, --security-opt no-new-privileges, non-root user
    -v <workdir>:/src:ro          the temp working copy, read-only; it is copied to a tmpfs
                                  scratch dir inside the container and the command runs there,
                                  so a build or a test can never write back to the host
    timeout inside + a hard kill from here

The only host path the container can see is GOLAB_WORKDIR (the recorder's temp copy).
Environment: GOLAB_WORKDIR (required, absolute), GOLAB_IMAGE (default learngo-runner:dev).
No credentials are read, passed or set.
"""
import json
import os
import re
import shlex
import subprocess
import sys
import uuid

IMAGE = os.environ.get('GOLAB_IMAGE', 'learngo-runner:dev')
WORKDIR = os.environ.get('GOLAB_WORKDIR', '')
MAX_OUT = 12000
ARG_OK = re.compile(r'^[A-Za-z0-9_./:=,+@%^$*-]+$')   # no spaces, quotes, ;, |, &, <, >, `, (, )
FORBIDDEN_FLAGS = ('-exec', '-toolexec', '-overlay', '-modfile', '-pkgdir', '-o')
TOOLS = {
    'go_test': ('test', 120, 'Run `go test` on the project (e.g. args "./..." or "-race -run TestX ./...").'),
    'go_vet': ('vet', 120, 'Run `go vet` on the project (e.g. args "./...").'),
    'go_run': ('run', 60, 'Run `go run` on the project (e.g. args "."). Killed after timeout_seconds (default 20, max 60), so a server that never exits is stopped and reported.'),
    'go_build': ('build', 120, 'Run `go build` on the project (e.g. args "./..."). The binary is thrown away.'),
}


def schema(name):
    props = {'args': {'type': 'string', 'description': 'Arguments after the go subcommand, space separated. Default "./...". Example: "-race -count=1 ./..."'}}
    if name == 'go_run':
        props['timeout_seconds'] = {'type': 'integer', 'description': 'Seconds before the program is killed (default 20, max 60).'}
    return {'type': 'object', 'properties': props}


def tool_list():
    return [{'name': n, 'description': d + ' Runs inside a network-less container; only the project folder is visible.',
             'inputSchema': schema(n)} for n, (_, _, d) in TOOLS.items()]


def validate_args(raw, default):
    raw = (raw or '').strip() or default
    try:
        args = shlex.split(raw)
    except ValueError as e:
        raise ValueError('cannot parse args: %s' % e)
    for a in args:
        if not ARG_OK.match(a):
            raise ValueError('argument %r has characters that are not allowed' % a)
        if '..' in a.split('/'):
            raise ValueError('argument %r may not contain a .. path part' % a)
        if a.split('=')[0] in FORBIDDEN_FLAGS:
            raise ValueError('flag %r is not allowed' % a)
        if a.startswith('/'):
            raise ValueError('absolute paths are not allowed: %r' % a)
    return args


def docker_env():
    """Only what the docker CLI needs to find its daemon. Nothing else is handed on."""
    keep = ('PATH', 'HOME', 'USER', 'DOCKER_HOST', 'DOCKER_CONTEXT', 'DOCKER_CONFIG')
    return {k: os.environ[k] for k in keep if k in os.environ}


def docker_argv(name, sub, args, secs):
    # go run: build once first (not counted against the run timeout), so a cold build cache on a busy
    # machine is not mistaken for a program that never exits.
    warm = 'timeout -k 3 110 go build -o /dev/null ./... >/dev/null 2>&1 || true; ' if sub == 'run' else ''
    return ['docker', 'run', '--rm', '--name', name,
            '--network', 'none',
            '--memory', '1g', '--memory-swap', '1g', '--cpus', '2', '--pids-limit', '512',
            '--read-only', '--cap-drop', 'ALL', '--security-opt', 'no-new-privileges',
            '--user', '1000:1000',
            '--tmpfs', '/tmp:rw,exec,nosuid,size=700m',
            '-e', 'HOME=/tmp/home', '-e', 'GOCACHE=/tmp/gocache', '-e', 'GOPATH=/tmp/gopath',
            '-e', 'GOPROXY=off', '-e', 'GOTOOLCHAIN=local', '-e', 'GOFLAGS=-mod=mod', '-e', 'GOMAXPROCS=2',
            '-v', WORKDIR + ':/src:ro',
            '--entrypoint', 'sh', IMAGE,
            '-c', 'set -e; mkdir -p /tmp/home /tmp/w; cp -a /src/. /tmp/w/; cd /tmp/w; ' + warm + 'exec timeout -k 3 "$@"',
            'sh', str(secs), 'go', sub] + args


def run_tool(name, arguments):
    if not WORKDIR or not os.path.isabs(WORKDIR) or not os.path.isdir(WORKDIR):
        return 'golab: GOLAB_WORKDIR is not set to an existing absolute directory', True
    sub, secs, _ = TOOLS[name]
    default = '.' if name == 'go_run' else './...'
    args = validate_args(arguments.get('args'), default)
    if name == 'go_run':
        secs = max(1, min(int(arguments.get('timeout_seconds') or 20), 60))
    cname = 'golab-' + uuid.uuid4().hex[:12]
    argv = docker_argv(cname, sub, args, secs)
    try:
        p = subprocess.run(argv, capture_output=True, text=True, timeout=secs + (150 if sub == 'run' else 40), env=docker_env())
        out, code = (p.stdout or '') + (p.stderr or ''), p.returncode
    except subprocess.TimeoutExpired as e:
        subprocess.run(['docker', 'rm', '-f', cname], capture_output=True, env=docker_env())
        out, code = 'golab: hard timeout; the container was killed', 124
    if len(out) > MAX_OUT:
        out = out[:MAX_OUT // 2] + '\n... [output truncated] ...\n' + out[-MAX_OUT // 2:]
    if code == 124 and name == 'go_run' and 'hard timeout' not in out:
        out += '\n[go run was stopped after %d seconds (timeout)]' % secs
    text = '$ go %s %s\n%s\n[exit status %d]' % (sub, ' '.join(args), out.rstrip(), code)
    return text, False


def reply(id_, result=None, error=None):
    m = {'jsonrpc': '2.0', 'id': id_}
    if error:
        m['error'] = error
    else:
        m['result'] = result
    sys.stdout.write(json.dumps(m) + '\n')
    sys.stdout.flush()


def main():
    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue
        try:
            req = json.loads(line)
        except ValueError:
            continue
        method, id_ = req.get('method'), req.get('id')
        if method == 'initialize':
            ver = (req.get('params') or {}).get('protocolVersion') or '2024-11-05'
            reply(id_, {'protocolVersion': ver, 'capabilities': {'tools': {}},
                        'serverInfo': {'name': 'golab', 'version': '1.0'}})
        elif method == 'tools/list':
            reply(id_, {'tools': tool_list()})
        elif method == 'tools/call':
            p = req.get('params') or {}
            name = p.get('name')
            if name not in TOOLS:
                reply(id_, error={'code': -32602, 'message': 'unknown tool %r' % name})
                continue
            try:
                text, err = run_tool(name, p.get('arguments') or {})
            except ValueError as e:
                text, err = 'golab: ' + str(e), True
            reply(id_, {'content': [{'type': 'text', 'text': text}], 'isError': err})
        elif method == 'ping':
            reply(id_, {})
        elif id_ is not None:
            reply(id_, error={'code': -32601, 'message': 'method not found'})


if __name__ == '__main__':
    main()
