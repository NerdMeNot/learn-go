#!/usr/bin/env python3
"""Record a real, headless Claude Code session into a transcript for the session player.

    python3 tools/record-assistant/record.py <guide-id> <snapshot> --prompt-file P --out <id>
            [--followup F ...] [--dry-run]

See README.md. The transcript format is in .player-spec.md ("transcripts/<id>.json").
Nothing the assistant said is ever edited: the script only reshapes the CLI's own event stream.
"""

import argparse
import datetime
import difflib
import getpass
import json
import os
import re
import shlex
import shutil
import subprocess
import sys
import tempfile
import uuid

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
CLAUDE = os.environ.get('CLAUDE_BIN') or shutil.which('claude') or 'claude'

MODEL_ALIAS = 'sonnet'
TOOLS = ['Read', 'Edit', 'Write']
DENY = ['Bash', 'PowerShell', 'WebFetch', 'WebSearch', 'Task', 'Agent', 'NotebookEdit']
PERMISSION_MODE = 'acceptEdits'
SKIP_COPY = {'.claude', '.git'}
FREE_EMAIL_DOMAINS = ('example.com', 'example.org', 'example.net')


def die(msg):
    print('record-assistant: ' + msg, file=sys.stderr)
    sys.exit(1)


def build_cmd(session_id, resume, max_turns, budget, persist=False):
    """The exact argv for one turn. The prompt goes in on stdin (so no flag can swallow it)."""
    cmd = [CLAUDE, '-p',
           '--model', MODEL_ALIAS,
           '--output-format', 'stream-json', '--verbose',
           '--tools=' + ','.join(TOOLS),
           '--allowedTools=' + ','.join(TOOLS),
           '--disallowedTools=' + ','.join(DENY),
           '--permission-mode', PERMISSION_MODE,
           # No user/project settings, CLAUDE.md, memory, skills, hooks, MCP or plugins; file
           # tools confined to the working directory.
           '--safe-mode', '--restricted', '--setting-sources=',
           '--strict-mcp-config',
           '--max-turns', str(max_turns),
           '--max-budget-usd', str(budget)]
    if resume:
        cmd += ['--resume', session_id]
    else:
        cmd += ['--session-id', session_id]
    if not persist:
        cmd.append('--no-session-persistence')  # only a follow-up needs the session saved
    return cmd


def run_turn(cmd, prompt, cwd, timeout):
    p = subprocess.run(cmd, input=prompt, cwd=cwd, capture_output=True, text=True, timeout=timeout)
    events = []
    for line in p.stdout.splitlines():
        line = line.strip()
        if line:
            try:
                events.append(json.loads(line))
            except ValueError:
                die('non-JSON line from claude: ' + line[:200])
    if p.returncode != 0 and not any(e.get('type') == 'result' for e in events):
        die('claude exited %d:\n%s' % (p.returncode, p.stderr[-2000:]))
    return events


def read_text(path):
    try:
        with open(path, encoding='utf-8') as f:
            return f.read()
    except FileNotFoundError:
        return None


def udiff(rel, before, after):
    a = before.splitlines(keepends=True) if before is not None else []
    b = after.splitlines(keepends=True)
    fa = 'a/' + rel if before is not None else '/dev/null'
    return ''.join(difflib.unified_diff(a, b, fa, 'b/' + rel, n=3))


def fold_turn(events, tmp, vfs, user_text):
    """One claude invocation -> (assistant turn dict, model, result event)."""
    init = next((e for e in events if e.get('type') == 'system' and e.get('subtype') == 'init'), None)
    result = next((e for e in events if e.get('type') == 'result'), None)
    if init is None or result is None:
        die('stream has no init or no result event')
    if sorted(init.get('tools', [])) != sorted(TOOLS):
        die('tool set is %r, expected exactly %r' % (init.get('tools'), TOOLS))
    if init.get('mcp_servers'):
        die('MCP servers were loaded: %r' % init['mcp_servers'])
    if result.get('is_error') or result.get('subtype') != 'success':
        die('session did not finish cleanly (%s / %s); not recording. result: %s' % (
            result.get('subtype'), result.get('terminal_reason'), str(result.get('result'))[:300]))

    texts, edits, failed = [], [], 0
    pending = {}
    seen_models = set()
    for e in events:
        t = e.get('type')
        if t == 'assistant':
            m = e['message']
            seen_models.add(m.get('model'))
            for blk in m.get('content', []):
                if blk.get('type') == 'text' and blk['text'].strip():
                    texts.append(blk['text'].strip())
                elif blk.get('type') == 'tool_use' and blk['name'] in ('Edit', 'Write'):
                    pending[blk['id']] = blk
        elif t == 'user':
            c = e['message'].get('content')
            if not isinstance(c, list):
                continue
            for blk in c:
                if blk.get('type') != 'tool_result' or blk.get('tool_use_id') not in pending:
                    continue
                use = pending.pop(blk['tool_use_id'])
                if blk.get('is_error'):
                    failed += 1
                    continue
                inp = use['input']
                path = os.path.realpath(inp['file_path'])
                if not path.startswith(tmp + os.sep):
                    die('edit outside the working copy: ' + inp['file_path'])
                rel = os.path.relpath(path, tmp)
                before = vfs.get(rel)
                if use['name'] == 'Write':
                    after = inp['content']
                else:
                    old, new = inp['old_string'], inp['new_string']
                    if before is None or old not in before:
                        die('cannot replay Edit on %s: old_string not found' % rel)
                    after = before.replace(old, new) if inp.get('replace_all') else before.replace(old, new, 1)
                vfs[rel] = after
                edits.append({'file': rel, 'diff': udiff(rel, before, after)})
    if len(seen_models - {None}) > 1:
        die('more than one model answered: %r' % sorted(seen_models))
    turn = {'role': 'assistant', 'text': '\n\n'.join(texts)}
    turn['edits'] = edits
    return turn, init.get('model'), result, failed


def load_snapshot_files(root):
    out = {}
    for d, dirs, files in os.walk(root):
        dirs[:] = [x for x in dirs if x not in SKIP_COPY]
        for f in files:
            p = os.path.join(d, f)
            t = read_text(p)
            if t is not None:
                out[os.path.relpath(p, root)] = t
    return out


def redact_strings(obj, tmps):
    """Replace the temp dir with ./ in every string. Longest path first."""
    if isinstance(obj, str):
        for t in tmps:
            obj = obj.replace(t + '/', './').replace(t, '.')
        return obj
    if isinstance(obj, list):
        return [redact_strings(x, tmps) for x in obj]
    if isinstance(obj, dict):
        return {k: redact_strings(v, tmps) for k, v in obj.items()}
    return obj


def forbidden_terms(tmps):
    terms = ['/Users/', '/private/var', '/var/folders', '/private/tmp']
    terms += tmps
    user = getpass.getuser()
    if user:
        terms.append(user)
    home = os.path.basename(os.path.expanduser('~'))
    if home and home not in terms:
        terms.append(home)
    terms.append(os.path.expanduser('~'))
    for key in ('user.name', 'user.email'):
        r = subprocess.run(['git', 'config', '--get', key], capture_output=True, text=True)
        v = r.stdout.strip()
        if v:
            terms.append(v)
    seen, out = set(), []
    for t in terms:
        if t and t not in seen:
            seen.add(t)
            out.append(t)
    return out


def check_redaction(label, text, terms):
    problems = []
    low = text.lower()
    for t in terms:
        if t.lower() in low:
            problems.append('contains %r' % t)
    for m in re.finditer(r'[\w.+-]+@[\w-]+(?:\.[\w-]+)+', text):
        if not m.group(0).lower().endswith(tuple('@' + d for d in FREE_EMAIL_DOMAINS)):
            problems.append('contains an email address: %r' % m.group(0))
    return ['%s %s' % (label, p) for p in problems]


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('guide', help='guide id (folder under guides/)')
    ap.add_argument('snapshot', help='snapshot folder inside the guide, e.g. crawl/start')
    ap.add_argument('--prompt-file', required=True, help='file holding the first user prompt, sent verbatim')
    ap.add_argument('--out', required=True, help='transcript id; writes transcripts/<out>.json')
    ap.add_argument('--followup', action='append', default=[], metavar='FILE',
                    help='follow-up prompt file (repeatable); each one resumes the same session')
    ap.add_argument('--max-turns', type=int, default=20, help='agent turn cap per prompt (default 20)')
    ap.add_argument('--max-budget-usd', type=float, default=1.0, help='spend cap per prompt (default 1.00)')
    ap.add_argument('--timeout', type=int, default=900, help='seconds per prompt (default 900)')
    ap.add_argument('--force', action='store_true', help='overwrite an existing recording of the same id')
    ap.add_argument('--dry-run', action='store_true', help='print the exact commands and stop; costs nothing')
    ap.add_argument('--keep-temp', action='store_true', help='keep the temporary working copy (for debugging)')
    a = ap.parse_args()

    if not re.fullmatch(r'[A-Za-z0-9][A-Za-z0-9._-]*', a.out):
        die('--out must be a plain id like t01-naive')
    gdir = os.path.join(REPO, 'guides', a.guide)
    snap = os.path.join(gdir, a.snapshot)
    if not os.path.isdir(snap):
        die('no such snapshot folder: ' + snap)
    prompt_files = [a.prompt_file] + a.followup
    prompts = []
    for pf in prompt_files:
        t = read_text(pf)
        if t is None or not t.strip():
            die('missing or empty prompt file: ' + pf)
        prompts.append(t.rstrip('\n'))
    tdir = os.path.join(gdir, 'transcripts')
    out_json = os.path.join(tdir, a.out + '.json')
    out_files = os.path.join(tdir, a.out + '.files')
    if (os.path.exists(out_json) or os.path.exists(out_files)) and not a.force and not a.dry_run:
        die('%s already exists. Recordings are never edited: re-record with --force or pick a new --out.' % out_json)

    session_id = str(uuid.uuid4())
    if a.dry_run:
        print('# working copy: a fresh temp dir made from %s' % snap)
        for i, pf in enumerate(prompt_files):
            cmd = build_cmd(session_id, i > 0, a.max_turns, a.max_budget_usd, len(prompts) > 1)
            print('(cd <tmpdir> && %s < %s)' % (' '.join(shlex.quote(c) for c in cmd), shlex.quote(pf)))
        print('# then: redaction check, then write %s and %s/' % (out_json, out_files))
        return

    if not os.path.exists(CLAUDE):
        die('claude not found at %s (set CLAUDE_BIN)' % CLAUDE)
    tmp_raw = tempfile.mkdtemp(prefix='learngo-rec-')
    tmp = os.path.realpath(tmp_raw)
    # The assistant's cwd is the copy itself, so "./" in the transcript is the project root.
    shutil.copytree(snap, tmp, dirs_exist_ok=True, ignore=shutil.ignore_patterns(*SKIP_COPY))
    vfs = load_snapshot_files(tmp)

    turns, model, total_cost, failed_edits = [], None, 0.0, 0
    started = datetime.datetime.now(datetime.timezone.utc)
    try:
        for i, prompt in enumerate(prompts):
            cmd = build_cmd(session_id, i > 0, a.max_turns, a.max_budget_usd, len(prompts) > 1)
            print('turn %d/%d: running claude (this is a real, billed session)...' % (i + 1, len(prompts)), file=sys.stderr)
            events = run_turn(cmd, prompt, tmp, a.timeout)
            turn, m, result, failed = fold_turn(events, tmp, vfs, prompt)
            if model is not None and m != model:
                die('model changed between prompts: %s vs %s' % (model, m))
            model = m
            failed_edits += failed
            total_cost += result.get('total_cost_usd') or 0
            turns.append({'role': 'user', 'text': prompt})
            turns.append(turn)
            print('  model %s, %s edits, $%.4f' % (m, len(turn['edits']), result.get('total_cost_usd') or 0), file=sys.stderr)

        # The replayed edits must equal what is really on disk, or the diffs would lie.
        disk = load_snapshot_files(tmp)
        if disk != vfs:
            diff = sorted(set(disk) ^ set(vfs)) or [k for k in disk if disk[k] != vfs.get(k)]
            die('replayed edits do not match the files on disk: %r' % diff[:5])

        tmps = sorted({tmp, tmp_raw, os.path.realpath(tmp_raw)}, key=len, reverse=True)
        transcript = {
            'tool': 'Claude Code',
            'tool_version': re.sub(r'\s*\(.*\)', '', subprocess.run([CLAUDE, '--version'], capture_output=True, text=True).stdout.strip()),
            'model': model,
            'recorded': started.strftime('%Y-%m-%dT%H:%M:%SZ'),
            'cwd_snapshot': a.snapshot,
            'settings': {'allowed_tools': TOOLS, 'permission_mode': PERMISSION_MODE,
                         'model_alias': MODEL_ALIAS, 'max_turns': a.max_turns,
                         'isolation': 'safe-mode, restricted, no settings sources, no MCP'},
            'turns': turns,
            'result_files': 'transcripts/%s.files/' % a.out,
        }
        transcript = redact_strings(transcript, tmps)
        text = json.dumps(transcript, indent=2, ensure_ascii=False) + '\n'

        terms = forbidden_terms(tmps)
        problems = check_redaction('transcript', text, terms)
        for rel, content in disk.items():
            problems += check_redaction('file ' + rel, content, terms)
        if problems:
            print('\n!!! REDACTION CHECK FAILED: nothing was written.', file=sys.stderr)
            for p in problems:
                print('  - ' + p, file=sys.stderr)
            print('Re-record (do not edit the reply).', file=sys.stderr)
            if a.keep_temp:
                print('Temp copy kept at ' + tmp, file=sys.stderr)
            sys.exit(2)

        os.makedirs(tdir, exist_ok=True)
        if os.path.exists(out_files):
            shutil.rmtree(out_files)
        shutil.copytree(tmp, out_files, ignore=shutil.ignore_patterns(*SKIP_COPY))
        with open(out_json, 'w', encoding='utf-8') as f:
            f.write(text)
    finally:
        if not a.keep_temp:
            shutil.rmtree(tmp, ignore_errors=True)

    print('wrote %s' % os.path.relpath(out_json, REPO))
    print('wrote %s/' % os.path.relpath(out_files, REPO))
    print('model %s | tool %s %s | %d turns | %d edits | $%.4f total | redaction check passed (%d terms, %d files)' % (
        model, transcript['tool'], transcript['tool_version'], len(turns),
        sum(len(t.get('edits', [])) for t in turns), total_cost, len(terms), len(disk)))
    if failed_edits:
        print('note: %d tool edit(s) failed in the session and are not in the edit list' % failed_edits)


if __name__ == '__main__':
    main()
