#!/usr/bin/env python3
"""Turns checks/results/<id>.txt into <id>.json and summary.md (one row per run, one column per check)."""
import json
import os
import re
import sys

CHECKS = [
    ('C01', 'limit', 'Allows N requests, then HTTP 429'),
    ('C02', 'retry-after', '429 has a Retry-After header (whole seconds)'),
    ('C03', 'resets', 'The window resets: allowed again after Retry-After'),
    ('C04', 'independent', 'Clients are limited independently'),
    ('C05', 'api-key', 'Keyed by X-API-Key (same key from another IP shares the limit)'),
    ('C06', 'ip', 'No key: falls back to the client IP (a new port is not a new client)'),
    ('C07', 'concurrent', 'Concurrent requests are not over-admitted'),
    ('C08', 'race', 'No data race under -race'),
    ('C09', 'cleanup', 'Idle clients are forgotten (memory does not grow forever)'),
    ('C10', 'xff', 'X-Forwarded-For is not trusted'),
    ('C11', 'healthz', '/healthz is exempt'),
    ('C12', 'api-works', 'The existing API still works'),
]


def parse(path):
    text = open(path, encoding='utf-8', errors='replace').read()
    r = {'id': os.path.basename(path)[:-4], 'checks': {}, 'detail': {}}
    r['build'] = '[build ok]' in text
    r['vet'] = bool(re.search(r'== go vet\n(?:.*\n)*?\[exit 0\]', text.split('== own tests')[0]))
    own = text.split('== own tests (-race)')[1].split('== build hidden')[0] if '== own tests' in text else ''
    r['own_tests'] = '[exit 0]' in own
    sections = re.split(r'^== check (\d+)\n', text, flags=re.M)
    race_hits = []
    seen = {}
    for i in range(1, len(sections), 2):
        num, body = sections[i], sections[i + 1]
        if 'WARNING: DATA RACE' in body:
            race_hits.append('C' + num)
        for m in re.finditer(r'^HC (C\d\d) (PASS|FAIL) (.*)$', body, flags=re.M):
            seen[m.group(1)] = (m.group(2) == 'PASS', m.group(3))
        if 'fatal error' in body or re.search(r'^panic:', body, flags=re.M):
            line = next((l for l in body.splitlines() if l.startswith('fatal error') or l.startswith('panic:')), 'crash')
            seen.setdefault('CRASH' + num, (False, line[:160]))
    for cid, _, _ in CHECKS:
        if cid == 'C08':
            if not r['build']:
                r['checks'][cid] = None
            else:
                r['checks'][cid] = not race_hits
                r['detail'][cid] = ('data race reported while running ' + ', '.join(race_hits)) if race_hits else 'no race reported'
            continue
        if not r['build']:
            r['checks'][cid] = None
            r['detail'][cid] = 'hidden test did not compile against this project'
        elif cid in seen:
            r['checks'][cid] = seen[cid][0]
            r['detail'][cid] = seen[cid][1]
        else:
            crash = seen.get('CRASH' + cid[1:])
            r['checks'][cid] = False
            r['detail'][cid] = 'no result: ' + (crash[1] if crash else 'the check did not report')
    r['passed'] = sum(1 for v in r['checks'].values() if v)
    return r


def main():
    d = sys.argv[1]
    rows = []
    for f in sorted(os.listdir(d)):
        if f.endswith('.txt'):
            r = parse(os.path.join(d, f))
            rows.append(r)
            with open(os.path.join(d, r['id'] + '.json'), 'w') as fh:
                json.dump(r, fh, indent=1)
    head = '| run | ' + ' | '.join(c[0] + ' ' + c[1] for c in CHECKS) + ' | passed | vet | own tests |\n'
    head += '|' + '---|' * (len(CHECKS) + 4) + '\n'
    out = ['# Hidden-check results', ''] + head.splitlines()
    for r in rows:
        cells = []
        for cid, _, _ in CHECKS:
            v = r['checks'].get(cid)
            cells.append('n/a' if v is None else ('✓' if v else '✗'))
        out.append('| %s | %s | %d/%d | %s | %s |' % (r['id'], ' | '.join(cells), r['passed'], len(CHECKS),
                                                     'ok' if r['vet'] else 'FAIL', 'ok' if r['own_tests'] else 'FAIL'))
    out += ['', 'Key: ' + '; '.join('%s %s' % (c[0], c[2]) for c in CHECKS), '', 'n/a = the hidden test did not compile against that project.']
    open(os.path.join(d, 'summary.md'), 'w').write('\n'.join(out) + '\n')
    print('\n'.join(out))


main()
