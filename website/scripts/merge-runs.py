"""Resolve a merge conflict in a run cache (src/data/runs.json or guides/*.runs.json).

    python3 scripts/merge-runs.py src/data/runs.json

A run cache maps a key (a hash of image, language, mode and code) to that run's result, so two
branches that ran different programs never disagree about a key: the right merge is the union
of both sides. Run it during a conflicted merge (it reads git's "ours" and "theirs" stages),
then run `bun run extract` so stale keys are dropped and the data is rewritten.
"""

import json
import subprocess
import sys

path = sys.argv[1]
rel = subprocess.run(['git', 'ls-files', '--full-name', path], capture_output=True, text=True, check=True).stdout.splitlines()[0]


def stage(n):
    out = subprocess.run(['git', 'show', f':{n}:{rel}'], capture_output=True, text=True, check=True).stdout
    return json.loads(out)


ours, theirs = stage(2), stage(3)
merged = {**theirs, **ours}
clash = [k for k in ours if k in theirs and ours[k] != theirs[k]]
for k in clash:
    # Same key, different result: only timing fields should differ; keep ours, but say so.
    print(f'note: {k} differs between branches; kept this branch\'s result')
with open(path, 'w') as f:
    json.dump(dict(sorted(merged.items())), f, indent=1)
    f.write('\n')
print(f'{path}: {len(ours)} + {len(theirs)} -> {len(merged)} entries')
