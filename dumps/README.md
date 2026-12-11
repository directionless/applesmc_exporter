# Dumps

Raw readings behind the evidence in `pkg/keys` and the README. Hostnames
and models are as the README's "Machines" table gives them. Serials are
blanked with `scripts/redact-dump`; nothing else is changed.

- `mbp13_2-macos-2026-12-10.txt`: every key of a MacBookPro13,2 on macOS
  12.7.6, from `applesmc_exporter -dump` (IOKit), the 87W adapter attached.
- `macbook1-2026-12-09-charger-port{2,3}.txt`: the AC*, D*, ID*, PD* and
  VD* keys of macbook1 (MacBookPro13,3, Linux), charger in one USB-C port,
  then moved to another. Space-separated index, name, type, data; no length
  or decoded column.
- `rapl-macbook{1..4}-2026-12-11.tsv`: `scripts/rapl-check` runs (power,
  voltage and temperature keys, raw bytes, next to the RAPL energy
  counters, at 1 Hz while stepping CPU load). The hosts were Kubernetes
  nodes in service, so idle includes their pods.
- `mbp13_2-battery-2026-12-11.tsv` and `.events`: the 13,2 on macOS at
  1 Hz, decoded values, a unix-ms column first; the 76 of 231 recorded keys
  that changed. On battery from 89%, a brightness and disk sweep, plugged
  in at 86%, not charging (Optimized Battery Charging) until "Charge to
  Full Now", then charging. `.events` has the unix time of each step.
