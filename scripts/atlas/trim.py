"""trim.py IN OUT: keep a -sample recording's time column and the keys that changed.

    python3 scripts/atlas/trim.py session/smc.tsv dumps/mbp-what-date.tsv

A recording of every key is mostly constants; this keeps it small enough to
commit (the guard refuses files over 1 MB)."""
import sys

rows = [l.rstrip('\n').split('\t') for l in open(sys.argv[1])]
keep = [0] + [j for j in range(1, len(rows[0])) if len({r[j] for r in rows[1:] if j < len(r)}) > 1]
with open(sys.argv[2], 'w') as f:
    for r in rows:
        if len(r) == len(rows[0]):  # a row cut short by a stop is dropped
            f.write('\t'.join(r[j] for j in keep) + '\n')
print(f'{sys.argv[2]}: {len(keep) - 1} of {len(rows[0]) - 1} keys', file=sys.stderr)
