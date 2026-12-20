"""Re-run the libraries' health tables that came back incomplete.

    GITHUB_TOKEN=$(gh auth token) python3 scripts/refresh-health.py

A health table is a `varies` step, so a re-run keeps the committed table even when it says
`unknown` (GitHub's unauthenticated rate limit ran out). This finds every guide whose health
table has `unknown` in it, removes that session's committed output and its cached run, and
re-runs those guides with the token from the environment. Run it with a token, or the tables
come back unknown again.
"""

import glob
import json
import os
import subprocess
import sys

if not os.environ.get('GITHUB_TOKEN'):
    sys.exit('set GITHUB_TOKEN first: GITHUB_TOKEN=$(gh auth token) python3 scripts/refresh-health.py')

incomplete = lambda out: 'ARCHIVED' in (out or '') and ' unknown ' in (out or '')
todo = []
for path in sorted(glob.glob('src/data/guides/*.json')):
    if path.endswith('.runs.json'):
        continue
    data = json.load(open(path))
    stale = [n for n, steps in data.get('sessions', {}).items() if any(incomplete(s.get('out')) for s in steps)]
    if not stale:
        continue
    runs_path = path[:-5] + '.runs.json'
    runs = json.load(open(runs_path))
    dropped = [k for k, v in runs.items() if any(incomplete(s.get('out')) for s in v.get('steps', []))]
    for k in dropped:
        del runs[k]
    for n in stale:
        del data['sessions'][n]
    for p, d in ((path, data), (runs_path, runs)):
        with open(p, 'w') as f:
            json.dump(d, f, indent=1)
            f.write('\n')
    gid = os.path.basename(path)[:-5]
    todo.append(gid)
    print(f'{gid}: re-running {", ".join(stale)}')

for gid in todo:
    subprocess.run(['bun', 'run', 'extract', '--only', f'guide:{gid}'], check=True)
left = [p for p in glob.glob('src/data/guides/*.json') if not p.endswith('.runs.json')
        and any(incomplete(s.get('out')) for st in json.load(open(p)).get('sessions', {}).values() for s in st)]
print('still incomplete:', ', '.join(left) if left else 'none')
