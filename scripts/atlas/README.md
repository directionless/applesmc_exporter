# Key atlas

How [docs/mbp13_2-keys.md](../../docs/mbp13_2-keys.md) was made, and how to
make one for another machine. Python 3 standard library only.

## Record

1. `make build`, then on the machine (Linux: as root, with the exporter
   service stopped):

   ```
   scripts/smc-session run1 3600 2
   ```

   Every key that decodes, every 2 s, into `run1/smc.tsv`, plus full
   `-dump`s.
2. From another shell, note each thing you do as you do it:

   ```
   scripts/smc-session mark run1 charger in, bottom right
   ```

   Times from the system's own logs beat typed ones where there are any
   (macOS: `log show` for USB attach; the lid switch `MSLD` itself).
3. `touch run1/stop` when done.

Load: `yes > /dev/null &` per thread for CPU; on macOS
`swiftc -O -o gpuload scripts/gpuload.swift && ./gpuload 240` for GPU.
Step one thing at a time, 30-90 s each, with a rest between.

## Look

```
python3 scripts/atlas/windows.py run1/smc.tsv run1/events 3
```

prints each key's median per step, for the keys a step moved.

## Keep

The raw dumps hold the USB-C adapter's serial. Pack them for `dumps/`
(serial blanked) along with a trimmed recording:

```
python3 scripts/atlas/trim.py run1/smc.tsv dumps/mbp-what-date.tsv
cp run1/events dumps/mbp-what-date.events
python3 scripts/atlas/dumpseries.py dumps/mbp-what-date.dumps.tsv run1/dump-*.txt
```

## Classify

Write what you've established to `docs/<machine>-findings.tsv`
(`key<TAB>finding`; `D?VR` covers D1VR-D4VR), then run `atlas.py` over
the dumps and recordings (`--help`), and `gen.py` to fill the generated
part of the key document between its `<!-- atlas:begin -->` and
`<!-- atlas:end -->` markers. [`mbp13_2`](mbp13_2) does both for the 13,2.

The published names come from files you fetch into one directory, `SRC`:

```
mkdir -p src && cd src
for f in iStat.txt SMCKeys.txt SMCSensorKeys.txt; do
	curl -fsSLO https://raw.githubusercontent.com/acidanthera/VirtualSMC/master/Docs/$f
done
curl -fsSLO https://raw.githubusercontent.com/exelban/stats/master/Modules/Sensors/values.swift
```

(the 13,2 document used them as of 2026-12-10). SMCKeys.txt asks that
anyone using it publish what they find; the documents here are that.
