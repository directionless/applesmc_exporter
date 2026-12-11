"""gen.py ATLAS DOC: write an atlas into a key document, between its markers.

    python3 scripts/atlas/gen.py docs/mbp13_2-atlas.tsv docs/mbp13_2-keys.md

Replaces what's between <!-- atlas:begin --> and <!-- atlas:end --> in DOC
with the counts, the findings (grouped, one row per ? family), the keys a
source names that always read 0, and the keys that changed with no finding.
The rest of DOC is hand-written and left alone."""
import collections, sys

BEGIN, END = '<!-- atlas:begin -->\n', '<!-- atlas:end -->'
GROUPS = ['Power, voltage, current', 'Battery and charging', 'USB-C ports', 'Temperatures', 'Fans',
          'Display, lid, sleep, limits', 'Other']
SOURCES = (('istat', 'iStat'), ('apple', 'Apple libSMC'), ('vsmc', 'VirtualSMC'), ('stats', 'Stats'))


def group(k):
    if k[0] == 'D' and k[1] in '1234?' or k[:2] == 'AC':
        return 'USB-C ports'
    if k[0] in 'PIV':
        return 'Power, voltage, current'
    if k[0] == 'B' or k[:2] == 'CH':
        return 'Battery and charging'
    if k[0] == 'T':
        return 'Temperatures'
    if k[0] == 'F':
        return 'Fans'
    if k[:2] in ('LD', 'DP', 'MS', 'CL', 'NO', 'EV'):
        return 'Display, lid, sleep, limits'
    return 'Other'


def cell(s):
    return s.replace('|', '\\|')


def main():
    atlas, doc = sys.argv[1:3]
    lines = [l.rstrip('\n').split('\t') for l in open(atlas) if not l.startswith('# ')]
    h, rows = lines[0], [dict(zip(lines[0], r)) for r in lines[1:]]

    def pub(r):
        return next((f'{r[s]} ({lab})' for s, lab in SOURCES if r[s]), '')

    cls = collections.Counter(r['class'] for r in rows)
    moved = cls['moves-named'] + cls['moves-unknown']
    md = [f'Of its {len(rows)} keys: {cls["confirmed"]} have a finding below; {moved} more changed during '
          f'the tests without one ({cls["moves-unknown"]} with no published name either); the other '
          f'{len(rows) - cls["confirmed"] - moved} never changed (limits, settings, constants, and rails that '
          f'read 0).\n', '## Findings\n']
    shown = collections.OrderedDict()
    for r in rows:
        if r['class'] == 'confirmed':
            shown.setdefault(r['family'] or r['key'], r)
    for g in GROUPS:
        items = [(k, r) for k, r in shown.items() if group(k) == g]
        if not items:
            continue
        md += [f'### {g}\n', '| Key | Type | Finding | Published as |', '|---|---|---|---|']
        md += [f'| `{k}` | `{r["type"]}` | {cell(r["finding"])} | {cell(pub(r))} |' for k, r in sorted(items)]
        md.append('')
    zero = [r for r in rows if r['class'] == 'flat-named' and r['range'] == '0..0' and r['istat']]
    if zero:
        md += ['## Named, but always 0\n',
               f'iStat lists {len(zero)} sensors for this model that read exactly 0 in every recording:\n',
               ', '.join(f'`{r["key"]}` {r["istat"]}' for r in zero) + '.\n']
    md += ['## Changed, meaning unknown\n',
           'Where they changed (recordings, or "dumps": between full dumps), and the load they follow '
           '(r of 0.8 or more, in recordings where that load stepped). Changing strings are left out.\n',
           '| Key | Type | Range | Changed in | Follows | Published as |', '|---|---|---|---|---|---|']
    for r in rows:
        if r['class'] in ('moves-unknown', 'moves-named') and r['type'] != 'ch8*':
            md.append(f'| `{r["key"]}` | `{r["type"]}` | {r["range"]} | {r["moves_in"]} | {r["follows"]} | {cell(pub(r))} |')
    text = open(doc).read()
    before, rest = text.split(BEGIN, 1)
    _, after = rest.split(END, 1)
    open(doc, 'w').write(before + BEGIN + '\n'.join(md) + '\n' + END + after)


if __name__ == '__main__':
    main()
