#!/usr/bin/env python3
"""Record a real, headless Claude Code session WITH the ability to run Go, as a staged session,
and save the full ordered event stream for a replay UI.

Sibling of record.py (which is unchanged). See README.md, section "record_session.py".

  # stage 1 (first prompt), keeps the working copy and the Claude session for later
  python3 tools/record-assistant/record_session.py <guide> <snapshot> --out <id> --prompt-file P
  # stage 2.. (a human turn decided after reading the real output)
  python3 tools/record-assistant/record_session.py <guide> --continue <id> --followup F
  # a one-shot run (no session kept)
  python3 tools/record-assistant/record_session.py <guide> <snapshot> --out <id> --prompt-file P --finish

Safety: Sonnet only (aborts if the init event's model id is not a Sonnet id or contains "opus").
Tools: Read, Edit, Write plus exactly one MCP server, `golab` (golab_mcp.py), whose four tools run
go test/vet/run/build inside a throwaway network-less Docker container. No Bash. The script aborts
if the init event lists any other tool or server. It never reads, passes or sets a credential.
"""

import argparse
import datetime
import getpass
import json
import os
import re
import shlex
import shutil
import subprocess
import sys
import threading
import time
import uuid

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import record as rec  # noqa: E402  (record.py, unchanged; we reuse its helpers and redaction)

REPO = rec.REPO
CLAUDE = rec.CLAUDE
WORKROOT = os.environ.get('LEARNGO_REC_WORK', os.path.join(os.path.expanduser('~'), '.cache', 'learngo-rec'))
GOLAB = os.path.join(HERE, 'golab_mcp.py')
IMAGE = os.environ.get('GOLAB_IMAGE', 'learngo-runner:dev')
MCP_NAME = 'golab'
MCP_TOOLS = ['mcp__golab__go_build', 'mcp__golab__go_run', 'mcp__golab__go_test', 'mcp__golab__go_vet']
BUILTIN = ['Read', 'Edit', 'Write']
EXPECT_TOOLS = sorted(BUILTIN + MCP_TOOLS)
DENY = ['Bash', 'PowerShell', 'WebFetch', 'WebSearch', 'Task', 'Agent', 'NotebookEdit']
CONTAINER_WORK = '/tmp/w'   # where golab runs the project inside the container; shown as ./


def die(msg, code=1):
    print('record-session: ' + msg, file=sys.stderr)
    sys.exit(code)


def sonnet_ok(model):
    m = (model or '').lower()
    return bool(re.match(r'^claude-[a-z0-9.-]*sonnet', m)) and 'opus' not in m


def build_cmd(session_id, resume, max_turns, budget, persist, mcp_path):
    cmd = [CLAUDE, '-p', '--model', rec.MODEL_ALIAS,
           '--output-format', 'stream-json', '--include-partial-messages', '--verbose',
           '--tools=' + ','.join(BUILTIN),
           '--allowedTools=' + ','.join(BUILTIN + MCP_TOOLS),
           '--disallowedTools=' + ','.join(DENY),
           '--permission-mode', rec.PERMISSION_MODE,
           # --restricted: no code-running built-ins, file tools confined to the working dir, no
           # user/project/local settings. --strict-mcp-config: only the config file given here.
           # (--safe-mode would also switch the MCP server off, so it is not used.)
           '--restricted', '--setting-sources=', '--strict-mcp-config', '--mcp-config', mcp_path,
           '--disable-slash-commands',
           '--max-turns', str(max_turns), '--max-budget-usd', '%.4f' % budget]
    cmd += ['--resume', session_id] if resume else ['--session-id', session_id]
    if not persist:
        cmd.append('--no-session-persistence')
    return cmd


def child_env():
    env = dict(os.environ)          # same as record.py: the CLI finds its own login; we touch no credential
    env['CLAUDE_CODE_DISABLE_CLAUDE_MDS'] = '1'
    env['CLAUDE_CODE_DISABLE_AUTO_MEMORY'] = '1'
    return env


def stream_turn(cmd, prompt, cwd, timeout, rawfile):
    """Run one claude invocation, stamping every stdout line with its arrival time (seconds)."""
    p = subprocess.Popen(cmd, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                         cwd=cwd, text=True, env=child_env(), bufsize=1)
    t0 = time.monotonic()
    killed = []
    timer = threading.Timer(timeout, lambda: (killed.append('timeout'), p.kill()))
    timer.start()
    errbuf = []
    th = threading.Thread(target=lambda: errbuf.append(p.stderr.read()), daemon=True)
    th.start()
    try:
        p.stdin.write(prompt)
        p.stdin.close()
    except BrokenPipeError:
        pass
    events = []
    with open(rawfile, 'w', encoding='utf-8') as raw:
        for line in p.stdout:
            t = time.monotonic() - t0
            line = line.strip()
            if not line:
                continue
            try:
                e = json.loads(line)
            except ValueError:
                die('non-JSON line from claude: ' + line[:200])
            raw.write(json.dumps({'t': round(t, 3), 'e': e}) + '\n')
            events.append((t, e))
            if e.get('type') == 'rate_limit_event':
                st = (e.get('rate_limit_info') or {}).get('status')
                if st not in (None, 'allowed', 'allowed_warning'):
                    killed.append('rate-limit ' + str(st))
                    p.kill()
    p.wait()
    timer.cancel()
    th.join(timeout=5)
    return events, (errbuf[0] if errbuf else ''), p.returncode, killed


def short_tool(name):
    return name.split('__')[-1] if name.startswith('mcp__') else name


def parse_exit(text):
    m = re.findall(r'\[exit status (\d+)\]', text or '')
    return int(m[-1]) if m else None


def fold_stage(events, tmp, vfs, stage, base_T, prompt):
    """Raw (t, event) pairs for ONE prompt -> ordered replay events, transcript turn, run info."""
    init = next((e for _, e in events if e.get('type') == 'system' and e.get('subtype') == 'init'), None)
    result = next((e for _, e in events if e.get('type') == 'result'), None)
    if init is None or result is None:
        die('stream has no init or no result event')
    model = init.get('model')
    if not sonnet_ok(model):
        die('model %r is not a Sonnet id (or mentions opus): aborting' % model, 5)
    if sorted(init.get('tools', [])) != EXPECT_TOOLS:
        die('tool set is %r, expected exactly %r' % (sorted(init.get('tools', [])), EXPECT_TOOLS), 5)
    srv = init.get('mcp_servers') or []
    if len(srv) != 1 or srv[0].get('name') != MCP_NAME or srv[0].get('status') != 'connected':
        die('MCP servers are %r, expected exactly one connected %r' % (srv, MCP_NAME), 5)
    for _, e in events:
        if e.get('type') == 'assistant':
            mm = e['message'].get('model')
            if mm and not sonnet_ok(mm):
                die('an answer came from model %r: aborting' % mm, 5)
    if result.get('is_error') or result.get('subtype') != 'success':
        die('stage did not finish cleanly (%s / %s): %s' % (
            result.get('subtype'), result.get('terminal_reason'), str(result.get('result'))[:300]), 3)

    out = [{'k': 'user', 'stage': stage, 't': 0.0, 'text': prompt}]
    blocks = {}        # (msg_id, index) -> {'t0', 'chunks'}
    seen_in_msg = {}   # msg_id -> number of assistant blocks emitted
    cur_msg = None
    pending = {}       # tool_use id -> {'name','input','t_start','t_end'}
    texts, edits, commands, failed = [], [], [], 0
    for t, e in events:
        ty = e.get('type')
        if ty == 'stream_event':
            ev = e['event']
            et = ev.get('type')
            if et == 'message_start':
                cur_msg = ev['message']['id']
            elif et == 'content_block_start':
                blocks[(cur_msg, ev['index'])] = {'t0': t, 'chunks': []}
            elif et == 'content_block_delta' and ev['delta'].get('type') == 'text_delta':
                b = blocks.get((cur_msg, ev['index']))
                if b is not None:
                    b['chunks'].append([round(t - b['t0'], 3), ev['delta']['text']])
        elif ty == 'assistant':
            m = e['message']
            mid = m.get('id')
            for blk in m.get('content', []):
                idx = seen_in_msg.get(mid, 0)
                seen_in_msg[mid] = idx + 1
                b = blocks.get((mid, idx)) or {'t0': t, 'chunks': []}
                bt = blk.get('type')
                base = {'stage': stage, 't': round(b['t0'], 3), 't_end': round(t, 3)}
                if bt == 'thinking':
                    out.append(dict(base, k='think'))
                elif bt == 'text' and blk['text'].strip():
                    texts.append(blk['text'].strip())
                    out.append(dict(base, k='ai', text=blk['text'], chunks=b['chunks']))
                elif bt == 'tool_use':
                    pending[blk['id']] = {'name': blk['name'], 'input': blk['input'], 't_start': b['t0'], 't_end': t}
                    out.append(dict(base, k='tool', id=blk['id'], name=short_tool(blk['name']), input=blk['input']))
        elif ty == 'user':
            c = e['message'].get('content')
            if not isinstance(c, list):
                continue
            for blk in c:
                if blk.get('type') != 'tool_result' or blk.get('tool_use_id') not in pending:
                    continue
                use = pending.pop(blk['tool_use_id'])
                name, inp = use['name'], use['input']
                body = blk.get('content')
                if isinstance(body, list):
                    body = '\n'.join(x.get('text', '') for x in body if x.get('type') == 'text')
                body = body or ''
                is_err = bool(blk.get('is_error'))
                res = {'k': 'tool_result', 'stage': stage, 't': round(t, 3), 'id': blk['tool_use_id'],
                       'name': short_tool(name), 'is_error': is_err}
                if name.startswith('mcp__golab__'):
                    res['text'] = body
                elif name == 'Read':
                    res['chars'] = len(body)          # file contents are not kept
                else:
                    res['text'] = body[:500]
                out.append(res)
                if name.startswith('mcp__golab__') and not is_err:
                    sub = short_tool(name).replace('go_', '')
                    args = (inp.get('args') or ('.' if sub == 'run' else './...')).strip()
                    code = parse_exit(body)
                    timed_out = 'timeout' in body.lower() and code in (124, 137)
                    verdict = 'run' if sub == 'run' else ('pass' if code == 0 else 'fail')
                    cmd_s = ('go %s %s' % (sub, args)).strip()
                    dur = round(t - use['t_end'], 3)
                    out.append({'k': 'term', 'stage': stage, 't': round(t, 3), 't_start': round(use['t_end'], 3),
                                'dur': dur, 'id': blk['tool_use_id'], 'cmd': cmd_s, 'exit': code,
                                'verdict': verdict, 'timed_out': timed_out, 'out': body})
                    commands.append({'cmd': cmd_s, 'exit': code, 'output': body})
                elif name in ('Edit', 'Write'):
                    if is_err:
                        failed += 1
                        continue
                    path = os.path.realpath(inp['file_path'])
                    if not path.startswith(tmp + os.sep):
                        die('edit outside the working copy: ' + inp['file_path'])
                    relp = os.path.relpath(path, tmp)
                    before = vfs.get(relp)
                    if name == 'Write':
                        after = inp['content']
                    else:
                        old, new = inp['old_string'], inp['new_string']
                        if before is None or old not in before:
                            die('cannot replay Edit on %s: old_string not found' % relp)
                        after = before.replace(old, new) if inp.get('replace_all') else before.replace(old, new, 1)
                    vfs[relp] = after
                    d = rec.udiff(relp, before, after)
                    edits.append({'file': relp, 'diff': d})
                    out.append({'k': 'file', 'stage': stage, 't': round(t, 3), 'id': blk['tool_use_id'],
                                'file': relp, 'op': 'create' if before is None else 'edit', 'diff': d, 'after': after})
    tend = round(max([x.get('t_end', x['t']) for x in out] + [events[-1][0]]), 3)
    out.append({'k': 'turn_end', 'stage': stage, 't': tend, 'cost_usd': result.get('total_cost_usd'),
                'num_turns': result.get('num_turns'), 'duration_ms': result.get('duration_ms'),
                'edits': len(edits), 'commands': len(commands), 'failed_tool_calls': failed})
    for x in out:
        x['T'] = round(base_T + x['t'], 3)
        if 't_end' in x:
            x['T_end'] = round(base_T + x['t_end'], 3)
    turn = {'role': 'assistant', 'text': '\n\n'.join(texts), 'edits': edits, 'commands': commands}
    run = {'stage': stage, 'claude_code_version': init.get('claude_code_version'), 'model': model,
           'session_id': init.get('session_id'), 'cost_usd': result.get('total_cost_usd'),
           'duration_s': tend, 'num_turns': result.get('num_turns')}
    return out, turn, run, tend, failed


def normalise(obj):
    """Container paths -> the same ./ the working copy gets. Applied before the path redaction."""
    if isinstance(obj, str):
        return obj.replace(CONTAINER_WORK + '/', './').replace(CONTAINER_WORK, '.')
    if isinstance(obj, list):
        return [normalise(x) for x in obj]
    if isinstance(obj, dict):
        return {k: normalise(v) for k, v in obj.items()}
    return obj


def load_state(sdir):
    with open(os.path.join(sdir, 'state.json'), encoding='utf-8') as f:
        return json.load(f)


def save_state(sdir, st):
    with open(os.path.join(sdir, 'state.json'), 'w', encoding='utf-8') as f:
        json.dump(st, f, indent=1, ensure_ascii=False)


def docker_check(work):
    r = subprocess.run(['docker', 'image', 'inspect', IMAGE], capture_output=True, text=True)
    if r.returncode != 0:
        die('docker image %s is not available (is Docker running?)' % IMAGE)
    probe = subprocess.run(['docker', 'run', '--rm', '--network', 'none', '-v', work + ':/src:ro', '--entrypoint', 'sh',
                            IMAGE, '-c', 'ls /src | head -20'], capture_output=True, text=True)
    if probe.returncode != 0 or not probe.stdout.strip():
        die('Docker cannot see the working copy %s (empty mount). Use a work root under /Users, e.g. '
            'LEARNGO_REC_WORK=$HOME/.cache/learngo-rec' % work)


def write_outputs(a, st, tmp, tmps, disk):
    """Write transcripts/<id>.json, .events.jsonl, .files/ from the state; redaction scan first."""
    gdir = os.path.join(REPO, 'guides', a.guide)
    tdir = os.path.join(gdir, 'transcripts')
    ident = st['id']
    ev_all = [x for stg in st['stages'] for x in stg['events']]
    meta = {'k': 'meta', 'id': ident, 'guide': a.guide, 'snapshot': st['snapshot'], 'tool': 'Claude Code',
            'recorded': st['started'], 'runs': [s['run'] for s in st['stages']],
            'tools': EXPECT_TOOLS, 'permission_mode': rec.PERMISSION_MODE, 'model_alias': rec.MODEL_ALIAS,
            'execution': 'go test/vet/run/build inside a throwaway docker container (%s), --network none, '
                         'memory and CPU limits, timeout, the working copy mounted read-only' % IMAGE,
            'budget_usd': {'per_turn': st['per_turn_budget'], 'session': st['session_budget'], 'spent': round(st['spent'], 4)},
            'time_note': 't = seconds since that prompt was sent; T = seconds on the active timeline '
                         '(prompts back to back, time the human spent deciding is not included)'}
    turns = []
    for s in st['stages']:
        turns.append({'role': 'user', 'text': s['prompt']})
        turns.append(s['turn'])
    transcript = {'tool': 'Claude Code', 'tool_version': st['stages'][0]['run']['claude_code_version'],
                  'model': st['stages'][0]['run']['model'], 'recorded': st['started'], 'cwd_snapshot': st['snapshot'],
                  'settings': {'allowed_tools': EXPECT_TOOLS, 'permission_mode': rec.PERMISSION_MODE,
                               'model_alias': rec.MODEL_ALIAS, 'max_turns': st['max_turns'],
                               'isolation': 'restricted, no settings sources, one MCP server (golab: go commands in a '
                                            'network-less container), no Bash'},
                  'runs': meta['runs'], 'turns': turns, 'result_files': 'transcripts/%s.files/' % ident,
                  'events_file': 'transcripts/%s.events.jsonl' % ident}
    transcript = rec.redact_strings(normalise(transcript), tmps)
    meta = rec.redact_strings(normalise(meta), tmps)
    lines = [json.dumps(meta, ensure_ascii=False)] + [json.dumps(rec.redact_strings(normalise(x), tmps), ensure_ascii=False) for x in ev_all]
    ev_text = '\n'.join(lines) + '\n'
    tr_text = json.dumps(transcript, indent=2, ensure_ascii=False) + '\n'
    terms = rec.forbidden_terms(tmps)
    problems = rec.check_redaction('transcript', tr_text, terms) + rec.check_redaction('events', ev_text, terms)
    for rel, content in disk.items():
        problems += rec.check_redaction('file ' + rel, content, terms)
    if problems:
        print('\n!!! REDACTION CHECK FAILED: nothing was written.', file=sys.stderr)
        for p in problems[:20]:
            print('  - ' + p, file=sys.stderr)
        die('Re-record (do not edit anything).', 2)
    os.makedirs(tdir, exist_ok=True)
    out_files = os.path.join(tdir, ident + '.files')
    if os.path.exists(out_files):
        shutil.rmtree(out_files)
    shutil.copytree(tmp, out_files, ignore=shutil.ignore_patterns(*rec.SKIP_COPY))
    with open(os.path.join(tdir, ident + '.json'), 'w', encoding='utf-8') as f:
        f.write(tr_text)
    with open(os.path.join(tdir, ident + '.events.jsonl'), 'w', encoding='utf-8') as f:
        f.write(ev_text)
    return len(terms), len(ev_all)


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('guide', help='guide id (folder under guides/)')
    ap.add_argument('snapshot', nargs='?', help='snapshot folder inside the guide (new sessions only)')
    ap.add_argument('--out', help='recording id (new sessions)')
    ap.add_argument('--continue', dest='cont', metavar='ID', help='resume a staged recording and append')
    ap.add_argument('--prompt-file', help='first user prompt (new sessions), sent verbatim')
    ap.add_argument('--followup', action='append', default=[], metavar='FILE', help='later user prompt (repeatable)')
    ap.add_argument('--max-turns', type=int, default=25, help='agent turn cap per prompt (default 25)')
    ap.add_argument('--per-turn-budget', type=float, default=1.0, help='USD cap per prompt (default 1.00)')
    ap.add_argument('--session-budget', type=float, default=3.0, help='USD cap for the whole session (default 3.00)')
    ap.add_argument('--timeout', type=int, default=1200, help='seconds per prompt (default 1200)')
    ap.add_argument('--finish', action='store_true', help='after this stage, delete the working copy and session state')
    ap.add_argument('--discard', metavar='ID', help='delete the staged working copy and state for ID, then exit')
    ap.add_argument('--force', action='store_true', help='overwrite an existing id')
    ap.add_argument('--dry-run', action='store_true')
    a = ap.parse_args()

    if a.discard:
        shutil.rmtree(os.path.join(WORKROOT, a.discard), ignore_errors=True)
        print('discarded staged state for', a.discard)
        return
    ident = a.cont or a.out
    if not ident or not re.fullmatch(r'[A-Za-z0-9][A-Za-z0-9._-]*', ident):
        die('give --out <id> (new) or --continue <id>')
    sdir = os.path.join(WORKROOT, ident)
    work = os.path.join(sdir, 'work')
    gdir = os.path.join(REPO, 'guides', a.guide)
    if not os.path.isdir(gdir):
        die('no such guide: ' + gdir)
    new = a.cont is None
    prompt_files = ([a.prompt_file] if new else []) + a.followup
    if new and not a.prompt_file:
        die('a new session needs --prompt-file')
    if not new and not a.followup and not a.finish:
        die('--continue needs --followup FILE (or --finish)')
    prompts = []
    for pf in prompt_files:
        t = rec.read_text(pf)
        if t is None or not t.strip():
            die('missing or empty prompt file: ' + pf)
        prompts.append(t.rstrip('\n'))

    mcp_path = os.path.join(sdir, 'mcp.json')
    if a.dry_run:
        sid = '<session-uuid>'
        print('# work dir: %s (copy of guides/%s/%s)' % (work, a.guide, a.snapshot))
        print('# mcp config %s: only %s -> python3 %s with GOLAB_WORKDIR=<work dir>' % (mcp_path, MCP_NAME, GOLAB))
        for i, pf in enumerate(prompt_files):
            cmd = build_cmd(sid, (not new) or i > 0, a.max_turns, a.per_turn_budget, not a.finish or len(prompts) > 1, mcp_path)
            print('(cd <work dir> && CLAUDE_CODE_DISABLE_CLAUDE_MDS=1 CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 %s < %s)' % (
                ' '.join(shlex.quote(c) for c in cmd), shlex.quote(pf)))
        return

    if not os.path.exists(CLAUDE):
        die('claude not found at %s (set CLAUDE_BIN)' % CLAUDE)
    if new:
        if not a.snapshot:
            die('a new session needs a snapshot folder')
        snap = os.path.join(gdir, a.snapshot)
        if not os.path.isdir(snap):
            die('no such snapshot folder: ' + snap)
        out_json = os.path.join(gdir, 'transcripts', ident + '.json')
        if (os.path.exists(out_json) or os.path.exists(sdir)) and not a.force:
            die('%s already exists (or a staged state does). Recordings are never edited: use a new --out or --force.' % ident)
        shutil.rmtree(sdir, ignore_errors=True)
        os.makedirs(sdir)
        os.makedirs(WORKROOT, exist_ok=True)
        shutil.copytree(snap, work, ignore=shutil.ignore_patterns(*rec.SKIP_COPY))
        work = os.path.realpath(work)
        st = {'id': ident, 'guide': a.guide, 'snapshot': a.snapshot, 'session_id': str(uuid.uuid4()),
              'started': datetime.datetime.now(datetime.timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ'),
              'spent': 0.0, 'stages': [], 'persist': not (a.finish and len(prompts) == 1),
              'max_turns': a.max_turns, 'per_turn_budget': a.per_turn_budget, 'session_budget': a.session_budget,
              'work': work}
    else:
        if not os.path.isdir(sdir):
            die('no staged state for %r under %s' % (ident, WORKROOT))
        st = load_state(sdir)
        work = st['work']
        if not st['persist']:
            die('that session was recorded as one-shot (--finish); it cannot be continued')
        st['session_budget'] = a.session_budget if '--session-budget' in sys.argv else st['session_budget']
    docker_check(work)
    with open(mcp_path, 'w', encoding='utf-8') as f:
        json.dump({'mcpServers': {MCP_NAME: {'command': 'python3', 'args': [GOLAB],
                                               'env': {'GOLAB_WORKDIR': work, 'GOLAB_IMAGE': IMAGE}}}}, f)

    tmps = sorted({work, os.path.realpath(work), st['work']}, key=len, reverse=True)
    vfs = rec.load_snapshot_files(work)
    total_new_failed = 0
    for pi, prompt in enumerate(prompts):
        remaining = st['session_budget'] - st['spent']
        if remaining <= 0.01:
            save_state(sdir, st)
            die('session budget $%.2f is used up ($%.4f spent): stopping cleanly' % (st['session_budget'], st['spent']), 3)
        budget = min(a.per_turn_budget, remaining)
        stage = len(st['stages']) + 1
        resume = stage > 1
        persist = st['persist']
        cmd = build_cmd(st['session_id'], resume, a.max_turns, budget, persist, mcp_path)
        print('stage %d: running claude (real, billed; this prompt capped at $%.2f, session so far $%.4f of $%.2f)...' % (
            stage, budget, st['spent'], st['session_budget']), file=sys.stderr)
        rawfile = os.path.join(sdir, 'stage-%d.raw.jsonl' % stage)
        events, err, rc, killed = stream_turn(cmd, prompt, work, a.timeout, rawfile)
        cost = 0.0
        for _, e in events:
            if e.get('type') == 'result':
                cost = e.get('total_cost_usd') or 0.0
        # Claude Code reports the running total of the whole (resumed) session in every result, not this stage's share,
        # so the session's spend is the largest total seen. Adding the totals up counted early stages several times.
        st['spent'] = max(st['spent'], cost)
        save_state(sdir, st)
        blob = (err + ' ' + ' '.join(str(e.get('result', '')) for _, e in events if e.get('type') == 'result')).lower()
        if killed or (rc != 0 and any(w in blob for w in ('rate limit', 'rate_limit', 'overloaded', 'authenticat', 'login', 'unauthorized', '401', '429'))):
            die('stopped without retrying: %s. stderr: %s' % (killed or 'rate-limit/auth error', err[-400:]), 4)
        if not any(e.get('type') == 'result' for _, e in events):
            die('claude exited %s with no result. stderr: %s' % (rc, err[-800:]), 4)
        base_T = st['stages'][-1]['end_T'] if st['stages'] else 0.0
        out, turn, run, tend, failed = fold_stage(events, work, vfs, stage, base_T, prompt)
        total_new_failed += failed
        st['stages'].append({'prompt': prompt, 'events': out, 'turn': turn, 'run': run, 'end_T': round(base_T + tend, 3)})
        save_state(sdir, st)
        print('  model %s, claude %s, %d edits, %d commands, $%.4f' % (
            run['model'], run['claude_code_version'], len(turn['edits']), len(turn['commands']), cost), file=sys.stderr)

    disk = rec.load_snapshot_files(work)
    if disk != vfs:
        die('replayed edits do not match the files on disk: %r' % (sorted(set(disk) ^ set(vfs)) or [k for k in disk if disk[k] != vfs.get(k)])[:5], 2)
    nterms, nev = write_outputs(a, st, work, tmps, disk)
    print('wrote guides/%s/transcripts/%s.json, .events.jsonl (%d events), .files/' % (a.guide, ident, nev))
    print('stages %d | model %s | claude %s | $%.4f of $%.2f | redaction check passed (%d terms, %d files)' % (
        len(st['stages']), st['stages'][-1]['run']['model'], st['stages'][-1]['run']['claude_code_version'],
        st['spent'], st['session_budget'], nterms, len(disk)))
    if total_new_failed:
        print('note: %d failed Edit/Write call(s) are in the events but not in the edit list' % total_new_failed)
    if a.finish:
        shutil.rmtree(sdir, ignore_errors=True)
        print('working copy and staged state deleted (--finish)')
    else:
        print('staged: continue with  --continue %s --followup <file>   (then --finish when done)' % ident)


if __name__ == '__main__':
    main()
