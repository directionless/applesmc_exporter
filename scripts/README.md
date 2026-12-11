# scripts

- `smc-session`: record every key during an experiment, with marks
  (see [atlas/README.md](atlas/README.md)).
- `unplug-check`: Linux, as root: unplug-and-replug check against
  `power_supply`.
- `rapl-check`: Linux, as root: CPU power keys against RAPL, stepping CPU
  load and then holding it for 5 minutes, with the charger limit, `MSTc` /
  `MSTi` and the kernel's throttle counts, frequency and power limits, to
  see what limits the machine under load.
- `redact-dump`: blank the adapter serial (`D?is`) in a `-dump`.
- `gpuload.swift`: macOS Metal load: `swiftc -O -o gpuload scripts/gpuload.swift`.
- `smc-keyinfo.c`: macOS: print SMCKeys.txt-style header lines (type,
  length, attribute byte) for keys: `cc -o smc-keyinfo scripts/smc-keyinfo.c
  -framework IOKit && ./smc-keyinfo ACIC D1LR`. Read-only. Used for the
  header lines proposed to VirtualSMC's SMCKeys.txt.
- `brightness.c`: macOS: print or set the built-in display's brightness
  (0-1): `cc -o brightness scripts/brightness.c -framework IOKit
  -framework ApplicationServices`. Used to step `LDSB`.
- `atlas/`: classify every key of a machine.
- `guard`: the commit guard (no large files, no home paths).
