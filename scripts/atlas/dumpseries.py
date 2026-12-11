"""dumpseries.py OUT DUMP...: pack -dump files into one series, serials blanked.

    python3 scripts/atlas/dumpseries.py dumps/mbp-what-date.dumps.tsv session/dump-*.txt

Each line is a -dump line with the dump's time (unix seconds, from a
dump-<unix>.txt name, else the file's position) in front. The first dump
is complete; after it, only rows that differ from the dump before. The
USB-C adapter serial (D1is-D4is) is blanked, as scripts/redact-dump does."""
import re, sys

SERIAL = re.compile(r'^D[0-9]is$')


def rows(path):
    for line in open(path):
        p = line.rstrip('\n').split('\t')
        if len(p) < 5:
            continue
        if SERIAL.match(p[1]) and re.search('[1-9a-f]', p[4]):
            p[4] = '0' * len(p[4])
            p[5:] = ['redacted']
        yield p[1], '\t'.join(p)


out, prev = open(sys.argv[1], 'w'), {}
for n, path in enumerate(sorted(sys.argv[2:])):
    m = re.search(r'dump-(\d+)\.txt$', path)
    t = m.group(1) if m else str(n)
    cur = dict(rows(path))
    for k, line in cur.items():
        if prev.get(k) != line:
            out.write(f'{t}\t{line}\n')
    prev = cur
