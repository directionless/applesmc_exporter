"""atlas.py: classify every SMC key of one machine from its dumps and recordings.

    python3 scripts/atlas/atlas.py --model MacBookPro13,2 --sources SRC \\
        --findings docs/mbp13_2-findings.tsv \\
        --dumps dumps/mbp13_2-macos-2026-12-10.txt dumps/mbp13_2-*.dumps.tsv \\
        --rec hot=dumps/mbp13_2-hot-2026-12-11.tsv@cpu,gpu,cpu_temp,sys ... \\
        --out docs/mbp13_2-atlas.tsv

Inputs:
  --dumps     -dump files, or dumpseries.py series; the first one listed
              defines the keys (and should be complete).
  --rec       NAME=PATH[@DRIVERS]: a -sample recording. DRIVERS are the
              ones that stepped during it (cpu, gpu, dc_in, batt_i,
              cpu_temp, sys); a key's correlation with a driver is only
              taken from recordings where that driver stepped, so a slow
              drift doesn't pass for a relation.
  --findings  key<TAB>finding lines: what we established. A key may be a
              family with ? for one character (D?VR).
  --sources   a directory with any of: iStat.txt, SMCKeys.txt and
              SMCSensorKeys.txt (acidanthera/VirtualSMC, Docs/), values.swift
              (exelban/stats, Modules/Sensors/). Missing ones are skipped.

Classes: confirmed (a finding), moves-named / moves-unknown (changed in a
recording or between dumps; named = some source names it), flat-named /
flat-unknown (never changed). Prints the counts."""
import argparse, collections, glob, os, re, statistics as st

DRIVERS = {'cpu': ['PCPC'], 'gpu': ['PCPG'], 'dc_in': ['PDTR', 'PD0R'], 'batt_i': ['B0AC'],
           'cpu_temp': ['TC0F'], 'sys': ['PSTR']}
NUMERIC = re.compile(r'^(flt|ui8|ui16|ui32|si8|si16|sp[0-9a-f]{2}|fp[0-9a-f]{2})$')


def pattern(k):
    return re.compile('^' + ''.join('.' if c in '?%' else re.escape(c) for c in k) + '$')


def read_dumps(paths):
    keys, vals = {}, collections.defaultdict(set)
    for path in paths:
        for line in open(path):
            p = line.rstrip('\n').split('\t')
            if path.endswith('.dumps.tsv'):
                p = p[1:]  # the series' time column
            if len(p) < 5 or not p[0].isdigit():
                continue
            keys.setdefault(p[1], (p[2].strip(), p[3]))
            vals[p[1]].add(p[4])
    return keys, vals


def read_sources(src, model, keys):
    pub = collections.defaultdict(dict)

    def add(source, k, says):
        says = says.strip()
        if not says:
            return
        if any(c in k for c in '?%'):
            for kk in keys:
                if pattern(k).match(kk):
                    pub[kk].setdefault(source, says)
        else:
            pub[k].setdefault(source, says)

    def lines(name):
        path = os.path.join(src, name)
        return open(path).read().split('\n') if os.path.exists(path) else []

    ls = lines('SMCKeys.txt')
    for i, line in enumerate(ls):
        m = re.match(r'^\[(.{4})\] type', line)
        if m:
            for j in range(i + 1, min(i + 4, len(ls))):
                if ls[j].strip() and not ls[j].startswith('['):
                    add('vsmc', m.group(1), ls[j])
                    break
    for line in lines('SMCSensorKeys.txt'):
        m = re.match(r'^\[(.{4})\] type \[.{4}\] \S+ len \[ *\d+\]: (.*?)(?: \(\1\))?$', line)
        if m:
            add('apple', m.group(1), m.group(2))
    inside = False
    for line in lines('iStat.txt'):
        if line.startswith('Dumping '):
            inside = line.split()[1] == model
        m = re.match(r'^Key (.{4}) low .*?high \S+\s+(.*)$', line)
        if inside and m:
            add('istat', m.group(1), m.group(2))
    for m in re.finditer(r'Sensor\(key: "([^"]*)", name: "([^"]*)"', '\n'.join(lines('values.swift'))):
        add('stats', m.group(1), m.group(2))
    return pub


def corr(a, b):
    pr = [(x, y) for x, y in zip(a, b) if x is not None and y is not None]
    if len(pr) < 20:
        return 0
    xs, ys = zip(*pr)
    mx, my = st.mean(xs), st.mean(ys)
    sx = sum((x - mx) ** 2 for x in xs)
    sy = sum((y - my) ** 2 for y in ys)
    if not sx or not sy:
        return 0
    return sum((x - mx) * (y - my) for x, y in pr) / (sx * sy) ** .5


def read_recordings(specs):
    moves, follows, rng, seen = collections.defaultdict(list), collections.defaultdict(dict), {}, set()
    for spec in specs:
        name, rest = spec.split('=', 1)
        path, _, drv = rest.partition('@')
        stepped = set(drv.split(',')) if drv else set()
        rows = [l.rstrip('\n').split('\t') for l in open(path)]
        h = rows[0]
        cols = {k: [None if j >= len(r) or r[j] == 'NA' else float(r[j]) for r in rows[1:]]
                for j, k in enumerate(h) if j}
        dcols = {d: next((cols[k] for k in ks if k in cols), None) for d, ks in DRIVERS.items() if d in stepped}
        for k, v in cols.items():
            seen.add(k)
            vv = [x for x in v if x is not None]
            if not vv:
                continue
            lo, hi = min(vv), max(vv)
            old = rng.get(k, (lo, hi))
            rng[k] = (min(lo, old[0]), max(hi, old[1]))
            if hi == lo:
                continue
            moves[k].append(name)
            for d, dv in dcols.items():
                if dv is not None and dv is not v:
                    c = corr(v, dv)
                    if abs(c) > abs(follows[k].get(d, 0)):
                        follows[k][d] = c
    return moves, follows, rng, seen


def read_findings(path):
    exact, families = {}, []
    if not path:
        return exact, families
    for line in open(path):
        if line.strip() and not line.startswith('#'):
            k, says = line.rstrip('\n').split('\t', 1)
            if '?' in k:
                families.append((pattern(k), k, says))
            else:
                exact[k] = says
    return exact, families


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--model', required=True)
    ap.add_argument('--sources', default='')
    ap.add_argument('--findings', default='')
    ap.add_argument('--dumps', nargs='+', required=True)
    ap.add_argument('--rec', nargs='*', default=[])
    ap.add_argument('--out', required=True)
    a = ap.parse_args()
    dumps = [p for d in a.dumps for p in sorted(glob.glob(d)) or [d]]
    keys, vals = read_dumps(dumps)
    pub = read_sources(a.sources, a.model, keys) if a.sources else {}
    moves, follows, rng, seen = read_recordings(a.rec)
    exact, families = read_findings(a.findings)
    counts = collections.Counter()
    with open(a.out, 'w') as out:
        out.write(f'# {a.model} key atlas: every key, its class, our finding, and what sources name it. Made by scripts/atlas/atlas.py.\n')
        out.write('key\ttype\tlen\tclass\tfamily\tfinding\tmoves_in\tfollows\trange\tistat\tapple\tvsmc\tstats\n')
        for k, (t, n) in keys.items():
            p = pub.get(k, {})
            fam = next(((name, says) for pat, name, says in families if pat.match(k)), ('', ''))
            finding = exact.get(k, fam[1])
            mv = moves.get(k, [])
            changed = bool(mv) or len(vals[k]) > 1
            fl = sorted(((d, c) for d, c in follows.get(k, {}).items() if abs(c) >= .8), key=lambda x: -abs(x[1]))
            if finding:
                c = 'confirmed'
            elif changed:
                c = 'moves-named' if p else 'moves-unknown'
            else:
                c = 'flat-named' if p else 'flat-unknown'
            counts[c] += 1
            where = ', '.join(mv) + (('; ' if mv else '') + 'dumps' if len(vals[k]) > 1 else '')
            out.write('\t'.join([k, t, n, c, fam[0] if k not in exact else '', finding, where,
                                 ' '.join(f'{d}{c:+.2f}' for d, c in fl),
                                 f'{rng[k][0]:g}..{rng[k][1]:g}' if k in rng else '',
                                 p.get('istat', ''), p.get('apple', ''), p.get('vsmc', ''), p.get('stats', '')]) + '\n')
    print(dict(counts), 'of', len(keys))


if __name__ == '__main__':
    main()
