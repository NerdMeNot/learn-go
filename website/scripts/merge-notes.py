"""Resolve a merge conflict in website/src/lib/error-notes.ts.

    python3 scripts/merge-notes.py        (from website/, during a conflicted merge)

Reads both sides' whole files from git's merge stages (not the file with conflict markers,
where git moves lines the two sides share out of the conflict), and writes the notes of both,
in this branch's order, then the other branch's new ones. A slug both sides define is kept from
this branch, gains the other side's lesson links, and is listed: compare the two by hand (`git show :3:website/src/lib/error-notes.ts`)
and combine them if the other side's text is better.
"""

import re
import subprocess

REL = 'website/src/lib/error-notes.ts'
OPEN = re.compile(r"(?m)^export const ERROR_NOTES[^\n]*= \{\n")
ENTRY = re.compile(r"(?m)^(?=  '[a-z0-9-]+': \{$)")


def side(n):
    return subprocess.run(['git', 'show', f':{n}:{REL}'], capture_output=True, text=True, check=True).stdout


def split(text):
    m = OPEN.search(text)
    head, rest = text[:m.end()], text[m.end():]
    end = rest.rindex('\n}')
    body, tail = rest[:end + 1], rest[end + 1:]
    parts = [p for p in ENTRY.split(body) if p.strip()]
    entries = [(re.match(r"  '([a-z0-9-]+)'", p).group(1), p) for p in parts]
    assert ''.join(p for _, p in entries) == body, 'unexpected text between notes'
    return head, entries, tail


LINK = re.compile(r'\[[^\]]+\]\(/learn/[^)]+\)')


def carry_links(mine, other):
    """Add the other side's lesson links to this note's `why`, so its page links both lessons."""
    have = {re.search(r'\((/learn/[^)#]+)', l).group(1) for l in LINK.findall(mine)}
    new = [l for l in dict.fromkeys(LINK.findall(other)) if re.search(r'\((/learn/[^)#]+)', l).group(1) not in have]
    if not new:
        return mine
    words = lambda ls: ls[0] if len(ls) == 1 else ', '.join(ls[:-1]) + ' and ' + ls[-1]
    # One sentence, however many merges: extend an "also comes up in ..." that ends the note.
    tail = re.search(r'(also comes up in )((?:\[[^\]]+\]\([^)]+\)(?:, | and )?)+)\.(",\n)', mine)
    if tail:
        links = LINK.findall(tail.group(2)) + new
        return mine[:tail.start()] + tail.group(1) + words(links) + '.' + tail.group(3) + mine[tail.end():]
    extra = ' It also comes up in ' + words(new) + '.'
    out, n = re.subn(r'(\n    why: ".*?)(",\n)', lambda m: m.group(1) + extra + m.group(2), mine, count=1, flags=re.S)
    return out if n else mine


head, ours, tail = split(side(2))
_, theirs, _ = split(side(3))
have = {s for s, _ in ours}
other = dict(theirs)
dupes = [s for s, t in theirs if s in have and dict(ours)[s] != t]
merged = [(s, carry_links(t, other[s]) if s in dupes else t) for s, t in ours] + [(s, t) for s, t in theirs if s not in have]
open('src/lib/error-notes.ts', 'w').write(head + ''.join(t for _, t in merged) + tail)
print(f'{len(ours)} + {len(theirs)} -> {len(merged)} notes')
for s in dupes:
    print(f'  both sides define {s}: kept this branch\'s text, added the other side\'s lesson links; compare by hand')
