"""windows.py REC EVENTS [SETTLE]: each key's median in each window between events.

    python3 scripts/atlas/windows.py session/smc.tsv session/events 3

EVENTS lines are "unix-seconds label"; a window runs from one event (plus
SETTLE seconds, default 3) to the next, the last one 40 s. Prints the keys
whose medians differ between windows by more than three times their noise
in the first ten samples: what a step moved."""
import statistics as st, sys

rec, evf = sys.argv[1:3]
settle = float(sys.argv[3]) if len(sys.argv) > 3 else 3
ev = [(int(l.split()[0]), l.split(None, 1)[1].strip()) for l in open(evf) if l.strip()]
rows = [l.rstrip('\n').split('\t') for l in open(rec)]
h, rows = rows[0], rows[1:]
t = [int(r[0]) / 1000 for r in rows]
wins = [(e + settle, ev[i + 1][0] if i + 1 < len(ev) else e + 40, label) for i, (e, label) in enumerate(ev)]
print('windows:', ' | '.join(w[2] for w in wins))
for j, k in enumerate(h):
    if not j:
        continue
    meds = []
    for a, b, _ in wins:
        v = [float(r[j]) for r, tt in zip(rows, t) if a <= tt < b and r[j] != 'NA']
        meds.append(st.median(v) if v else None)
    m = [x for x in meds if x is not None]
    if len(m) < 2 or max(m) == min(m):
        continue
    allv = [float(r[j]) for r in rows if r[j] != 'NA']
    noise = st.pstdev(allv[:10]) if len(allv) > 10 else 0
    if max(m) - min(m) > 3 * noise + 1e-9:
        print(f'{k:5}', ' '.join(f'{x:9.4g}' if x is not None else '        -' for x in meds))
