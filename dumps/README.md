# Dumps

Raw readings behind the evidence in `pkg/keys`, the README and
`docs/mbp13_2-keys.md`. Hostnames and models are as the README's
"Machines" table gives them. Serials are blanked (`scripts/redact-dump`,
`scripts/atlas/dumpseries.py`); nothing else is changed.

Formats: `.txt` is a `-dump`; `.tsv` a `-sample`-style recording (a
unix-ms column, then each key's decoded value; trimmed to the keys that
changed); `.events` the unix-seconds times of what was done during it;
`.dumps.tsv` a series of `-dump`s (unix seconds in front; the first dump
complete, then only the rows that changed).

- `mbp13_2-macos-2026-12-10.txt`: every key of a MacBookPro13,2 on macOS
  12.7.6, from `applesmc_exporter -dump` (IOKit), the 87W adapter attached.
- `macbook1-2026-12-09-charger-port{2,3}.txt`: the AC*, D*, ID*, PD* and
  VD* keys of macbook1 (MacBookPro13,3, Linux), charger in one USB-C port,
  then moved to another. Space-separated index, name, type, data; no length
  or decoded column.
- `macbook{1..4}-2026-12-11.txt`: every key of each host (Linux,
  applesmc), from `applesmc_exporter -dump` with the exporter stopped, on
  the charger, lid closed. Rows reading `input/output error` are keys the
  driver can't read (most are zero-length).
- `macbook{3,4}-lidopen-2026-12-11.txt`: the same, later, with the lid
  open. macbook4 was on battery in its dump (`ACEN` 0, `PDTR` 0).
- `macbook3-cable-2026-12-11.tsv`: `-sample 1s AC-W ACIC ACPW D1IR D2IR
  D3IR D4IR` on macbook3 (its 140 W adapter) as its USB-C cable was swapped
  for a 5 A one; the rows the user kept, before and after.
- `rapl-macbook{1..4}-2026-12-11.tsv`: `scripts/rapl-check` runs (power,
  voltage and temperature keys, raw bytes, next to the RAPL energy
  counters, at 1 Hz while stepping CPU load). The hosts were Kubernetes
  nodes in service, so idle includes their pods.
- `rapl-macbook3-140w-2026-12-11.tsv`: the extended `scripts/rapl-check`
  on macbook3, its 140 W adapter on a 5 A cable (79.5 W input limit):
  load steps 0, 1, 2, 4, then all 8 CPUs for 5 minutes and 2 minutes'
  cooldown, with `MSTc`, `MSTi`, `ACIC`, `ACPW` and the kernel's throttle
  counts, frequency and RAPL limits. A Kubernetes node in service.
- `rapl-macbook{1,4}-sustained-2026-12-11.tsv`: the same run on macbook1
  (3 A, 55.2 W input limit) and macbook4 (85 W MagSafe). Named apart from
  the morning's `rapl-macbook{1,4}-2026-12-11.tsv`, the earlier script.
- `mbp13_2-battery-2026-12-11.tsv` and `.events`: the 13,2 on macOS at
  1 Hz, decoded values, a unix-ms column first; the 76 of 231 recorded keys
  that changed. On battery from 89%, a brightness and disk sweep, plugged
  in at 86%, not charging (Optimized Battery Charging) until "Charge to
  Full Now", then charging. `.events` has the unix time of each step.
- `mbp13_2-hands-2026-12-11.tsv` and `.events`: the 13,2 at 0.5 Hz, the
  161 of 616 numeric keys that changed: a USB 3 stick in D1, D2, D3; audio;
  screen brightness; keyboard backlight; camera; a heat pack on the palm
  rests, trackpad and underside; the lid closed until it slept. Times are
  from the user's messages, a few seconds late, except the USB times (from
  the kernel log) and the lid times (from MSLD and the gap while asleep).
- `mbp13_2-hot-2026-12-11.tsv` and `.events`: the same keys at 0.5 Hz
  through 4 minutes of full CPU and GPU load and the cooldown: the fans,
  the thermal limits.
- `mbp13_2-cpusteps-2026-12-10.tsv`, `mbp13_2-ports-2026-12-10.tsv`,
  `mbp13_2-adapters1-2026-12-10.tsv`, `mbp13_2-adapters2-2026-12-10.tsv`
  and `.events`: the 13,2's first recordings, about 200 keys at 1 Hz with
  20 s CPU load steps: on the 87W; unplugged and the charger moved
  through every port; the 140W with the 61W; the 87W with the Anker 45W
  (the sequence is in the history of TODO.md, up to commit 4082151).
- `mbp13_2-thermal-2026-12-10.tsv` and `.events`: 55 power and
  temperature keys through idle, CPU, GPU and both, 90 s each.
- `mbp13_2-idle-2026-12-11.tsv`: four minutes idle, every key.
- `mbp13_2-2026-12-10.dumps.tsv`, `mbp13_2-idle-2026-12-11.dumps.tsv`,
  `mbp13_2-hands-2026-12-11.dumps.tsv`, `mbp13_2-hot-2026-12-11.dumps.tsv`:
  the full dumps taken around and during those sessions.
- `mbp13_2-display-2026-12-11.tsv`, `.events`, `.dumps.tsv`: a bus-powered
  USB-C display (2560 x 1600, DisplayPort) attached to D2 for two minutes,
  then detached with the internal screen held on: system power about 7 W
  lower without it, though no key measures a port's output.
- `unplug-macbook{1..4}-2026-12-11.tsv`, `.ps.tsv`, `.events`:
  `scripts/unplug-check` on each host: about 45 charger, battery and power
  keys and Linux's power_supply at 1 Hz, 60 s on the charger, 5 minutes
  unplugged, 2 minutes back on it. The hosts were Kubernetes nodes in
  service. `scripts/atlas/unplug.py` summarises them.
