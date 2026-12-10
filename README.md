# applesmc_exporter

A Prometheus exporter for the power readings of Intel Macs running Linux:
power in from the charger, its voltage and current, and total system
power, read from the Apple SMC at scrape time.

**A stopgap.** Linux's `applesmc` driver exposes the SMC's temperatures,
fans and fan speeds through hwmon, which node-exporter already collects,
but not its power, voltage and current keys. Those are reachable only
through the driver's raw key interface. The right fix is a kernel patch
that adds them as hwmon channels; until then, this reads them directly.
It supplements hwmon and doesn't repeat what hwmon has.

Written for and checked on MacBookPro14,3 (15", 2017) running Proxmox 7
(kernel 5.13). Other Intel Macs have different keys; `-dump` shows what
yours has.

## Running it

It must run as root: reading a key means writing its index to
`key_at_index`, which only root can do.

```
applesmc_exporter [-listen :9111] [-smc-path /sys/devices/platform/applesmc.768] [-debug]
applesmc_exporter -dump
applesmc_exporter -version
```

- `-listen`: address for `/metrics` and `/healthz` (default `:9111`).
- `-smc-path`: the applesmc device's sysfs directory. Empty means the
  platform's own service: on macOS (built with cgo, as `make build` does
  there) that's AppleSMC through IOKit, needs no root, and is the default.
  That's how keys get checked against macOS's own labelled numbers
  (`powermetrics`, `ioreg`); see TODO.md.
- `-dump`: print every SMC key, tab-separated: index, name, type, length,
  data in hex, and the decoded value when the type has a decoder. For
  finding out what a machine has. A running exporter moves the driver's
  selected index too: rows it disturbs show `error: key_at_index moved`,
  so stop the service first for a clean dump.
- `-debug`: log every HTTP request in full.

At startup it scans every key once, to learn where each one is, and exits
with an error if the SMC directory is missing or it can't write
`key_at_index`.

### Install from a release

Each release has a linux/amd64 binary and a `SHA256SUMS` file. Pin both
by URL and checksum:

```
v=v0.0.1
curl -fsSLO https://github.com/directionless/applesmc_exporter/releases/download/$v/applesmc_exporter_${v}_linux_amd64
curl -fsSLO https://github.com/directionless/applesmc_exporter/releases/download/$v/SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS
```

Releases carry GitHub build provenance:
`gh attestation verify applesmc_exporter_${v}_linux_amd64 -R directionless/applesmc_exporter`.

## Metrics

- The keys below, as gauges, labelled with the SMC `key`.
- `applesmc_scrape_success`: 1 when every key was read this scrape, else 0.
- `applesmc_scrape_duration_seconds`: how long the SMC reads took.
- `service_build_info` and `service_last_activity_timestamp_seconds{activity="read"}`
  (set when a scrape reads every key), and the Go and process metrics.

A key that can't be read, has an unexpected type, or decodes to NaN is
left out of that scrape, never reported as 0: 0 is a real reading (DC in
is 0 W on battery).

## Keys, and why we believe them

Every key is in [`pkg/keys/keys.go`](pkg/keys/keys.go) with the published
sources that name it and the checks made on the hardware. A key goes in
only with both. This section is generated from that table.

<!-- keys:begin -->
| Key | Type | Means | Series |
|---|---|---|---|
| `PDTR` | `flt` | power in from the charger (DC in) | `applesmc_power_watts{key="PDTR",measure="dc_in"}` |
| `PSTR` | `sp87` | total power the system draws | `applesmc_power_watts{key="PSTR",measure="system"}` |
| `VD0R` | `flt` | voltage in from the charger | `applesmc_dc_in_volts{key="VD0R"}` |
| `ID0R` | `flt` | current in from the charger | `applesmc_dc_in_amps{key="ID0R"}` |

### `PDTR`: power in from the charger (DC in)

Published:

- iStat's sensor list for MacBookPro14,3 (acidanthera/VirtualSMC, Docs/iStat.txt): "DC In"
- acidanthera/VirtualSMC, Docs/SMCKeys.txt: "DC-In total power in Watts"
- acidanthera/VirtualSMC, Docs/SMCSensorKeys.txt: "DC In rail power (ID0R * VD0R) (Watts)"
- Stats app (exelban/stats, Modules/Sensors/values.swift), as a power sensor: "DC In"

Checked:

- 2026-12-09, macbook1-3: type flt (little-endian float32)
- 2026-12-09, macbook1-3: VD0R × ID0R matches PDTR (macbook1: 19.124 V × 1.418 A = 27.1 W against PDTR 27.03 W; 19.172 V × 1.472 A = 28.2 W against 28.29 W)

Not yet checked:

- On battery it should read about 0.
- Accuracy against a USB-C power meter.

### `PSTR`: total power the system draws

Published:

- iStat's sensor list for MacBookPro14,3 (acidanthera/VirtualSMC, Docs/iStat.txt): "System Total"
- acidanthera/VirtualSMC, Docs/SMCKeys.txt: "System Total Power Consumed (Delayed 1 Second) in watts"
- acidanthera/VirtualSMC, Docs/SMCSensorKeys.txt: "System Total Power Consumed (Delayed 1 Second) (Watts)"
- Stats app (exelban/stats, Modules/Sensors/values.swift), as a power sensor: "System Total"

Checked:

- 2026-12-09, macbook1-3: type sp87 (big-endian signed, 7 integer and 8 fraction bits: int16 / 128)
- 2026-12-09: on the charger it read below PDTR in the same sample (26.79 W against 31.11 W), as system draw would: DC in less battery charging and conversion losses

Not yet checked:

- On battery it should stay up while PDTR drops to about 0.
- Accuracy against a power meter or the battery's discharge power.
- Of the four keys, this one rests most on the published sources.

### `VD0R`: voltage in from the charger

Published:

- iStat's sensor list for MacBookPro14,3 (acidanthera/VirtualSMC, Docs/iStat.txt): "DC In"
- Stats app (exelban/stats, Modules/Sensors/values.swift), as a voltage sensor: "DC In"

Checked:

- 2026-12-09, macbook1-3: type flt (little-endian float32)
- 2026-12-09, macbook1-3: VD0R × ID0R matches PDTR (macbook1: 19.124 V × 1.418 A = 27.1 W against PDTR 27.03 W; 19.172 V × 1.472 A = 28.2 W against 28.29 W)
- 2026-12-09, macbook1: 19.1 V, inside the charger port's USB-PD voltage range (D2VM-D2VX 18.7-21 V, D3VM-D3VX 19-21 V)

Not yet checked:

- On battery it should read about 0.
- Accuracy against a USB-C power meter.

### `ID0R`: current in from the charger

Published:

- iStat's sensor list for MacBookPro14,3 (acidanthera/VirtualSMC, Docs/iStat.txt): "DC In"
- acidanthera/VirtualSMC, Docs/SMCSensorKeys.txt: "DC In rail current. (Amps)"
- Stats app (exelban/stats, Modules/Sensors/values.swift), as a current sensor: "DC In"

Checked:

- 2026-12-09, macbook1-3: type flt (little-endian float32)
- 2026-12-09, macbook1-3: VD0R × ID0R matches PDTR (macbook1: 19.124 V × 1.418 A = 27.1 W against PDTR 27.03 W; 19.172 V × 1.472 A = 28.2 W against 28.29 W)

Not yet checked:

- On battery it should read about 0.
- Accuracy against a USB-C power meter.
<!-- keys:end -->

## Reading the SMC

The driver (`drivers/hwmon/applesmc.c`) has no lookup by name. In
`/sys/devices/platform/applesmc.768`, `key_count` is the number of keys;
writing an index to `key_at_index` selects one, and `key_at_index_name`,
`key_at_index_type` and `key_at_index_data` (raw bytes) then answer for
it. Indexes differ between machines (PDTR was at 646, 607 and 655 on three
MacBooks of the same model), and a first full scan of 862-911 keys took
0.8-1.6 s, so the exporter caches each key's index, checks the name at
that index on every read, and rescans when it doesn't match.

The selected index is one global in the driver, with no lock. The
exporter serializes its own reads, and reads each key's name again after
its data: if something else moved the index in between, that key is left
out of the scrape rather than read as another key's value.

Types, as `key_at_index_type` names them:

| Type | Bytes | Decoding |
|---|---|---|
| `flt` | 4 | little-endian float32 |
| `sp87` | 2 | big-endian signed, int16 / 128 |
| `sp78` | 2 | big-endian signed, int16 / 256 |
| `ui8`, `ui16`, `ui32` | 1, 2, 4 | big-endian unsigned |
| `si8`, `si16` | 1, 2 | big-endian signed |

`flt` is little-endian while the integer types are big-endian; both were
checked against values on the MacBooks.

## Adding a key

1. Add a row to `All` in `pkg/keys/keys.go`, with its sources, the checks
   that confirm it, and what's still unchecked.
2. `go test ./pkg/keys -update` regenerates the section above.
3. `make check`.

## Developing

`make help` lists the targets. `make hooks` once per clone; `make check`
is what CI runs. Releases: `make release-patch` from a clean `main` that
matches `origin/main`; the tag's workflow builds, attests and publishes.
