"""unplug.py PREFIX...: summarise unplug-check runs.

    python3 scripts/atlas/unplug.py unplug-data/unplug-macbook2-20261211-111626

For each run, the median of every SMC key and power_supply field on the
charger before the unplug, on battery, and on the charger after (skipping
10 s after each change), then the checks: DC in about 0 on battery, PSTR
against the battery's discharge, B0AC and B0AV against power_supply."""
import statistics as st, sys


def num(v):
    try:
        return float(v)
    except ValueError:
        return None


def summarise(prefix):
    r = [l.rstrip('\n').split('\t') for l in open(prefix + '.tsv')]
    h, rows = r[0], r[1:]
    ps = [l.rstrip('\n').split('\t') for l in open(prefix + '.ps.tsv')]
    ph, psr = ps[0], ps[1:]
    ev = [l.rstrip('\n').split(' ', 1) for l in open(prefix + '.events')]
    start = ev[0][1]
    t_un = next(int(t) for t, e in ev if e.startswith('unplugged'))
    t_pl = next(int(t) for t, e in ev if e.startswith('plugged in'))
    t0, t1 = int(rows[0][0]) // 1000, int(rows[-1][0]) // 1000
    wins = [('AC before', t0 + 5, t_un - 2), ('battery', t_un + 10, t_pl - 2), ('AC after', t_pl + 10, t1)]
    out = {}
    for name, a, b in wins:
        m = {}
        for j, k in enumerate(h[1:], 1):
            v = [num(x[j]) for x in rows if a <= int(x[0]) // 1000 < b and j < len(x) and num(x[j]) is not None]
            m[k] = st.median(v) if v else None
        for j, k in enumerate(ph[1:], 1):
            v = [num(x[j]) for x in psr if a <= int(x[0]) < b and num(x[j]) is not None]
            m['ps.' + k] = st.median(v) if v else None
        out[name] = m
    return start, wins, out


for prefix in sys.argv[1:]:
    start, wins, out = summarise(prefix)
    print(f'== {prefix}\n   {start[:80]}')
    keys = list(out['AC before'])
    print(f'   {"key":14}' + ''.join(f'{n:>12}' for n, _, _ in wins))
    for k in keys:
        vals = [out[n][k] for n, _, _ in wins]
        if all(v is None for v in vals):
            continue
        print(f'   {k:14}' + ''.join(f'{v:12.4g}' if v is not None else '           -' for v in vals))
