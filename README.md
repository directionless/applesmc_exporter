# applesmc_exporter

> [!NOTE]
> This project, code and documentation alike, was generated with an LLM.
> It has been tested only as far as the status note below says.
> Caveat emptor: check it yourself before you rely on it.


A Prometheus exporter for the power readings of Intel Macs running Linux:
power in from the charger, its voltage and current, total system power,
and the power into the CPU, read from the Apple SMC at scrape time. Also
what the charger offers, its input limits and port, whether the lid is
closed and the display on, and whether the SMC is holding the CPU back
for heat, for Macs run as headless servers.

**A stopgap.** Linux's `applesmc` driver exposes the SMC's temperatures,
fans and fan speeds through hwmon, which node-exporter already collects,
but not its power, voltage and current keys. Those are reachable only
through the driver's raw key interface. The right fix is a kernel patch
that adds them as hwmon channels; until then, this reads them directly.
It supplements hwmon and doesn't repeat what hwmon has.

Written for MacBookPro14,3 (15", 2017) running Proxmox; see
[Machines](#machines) for what was checked where. Other Intel Macs have
different keys; `-dump` shows what yours has.

## Running it

On Linux it must run as root: reading a key means writing its index to
`key_at_index`, which only root can do. On macOS it needs no root.

```
applesmc_exporter [-listen :9111] [-smc-path /sys/devices/platform/applesmc.768] [-debug]
applesmc_exporter -dump
applesmc_exporter -sample 2s [-count N] [KEY ...]
applesmc_exporter -version
```

- `-listen`: address for `/metrics` and `/healthz` (default `:9111`).
- `-smc-path`: the applesmc device's sysfs directory. Empty means the
  platform's own service: on macOS (built with cgo, as `make build` does
  there) that's AppleSMC through IOKit, needs no root, and is the default.
  That's how keys get checked against macOS's own labelled numbers
  (`powermetrics`, `ioreg`).
- `-dump`: print every SMC key, tab-separated: index, name, type, length,
  data in hex, and the decoded value when the type has a decoder. For
  finding out what a machine has. A running exporter moves the driver's
  selected index too: rows it disturbs show `error: key_at_index moved`,
  so stop the service first for a clean dump.
- `-sample`: read the named keys (default: every key that decodes) at
  this interval and print a TSV row each time, a unix-ms column first;
  `-count` stops after that many rows. For watching keys while you do
  things to the machine; `scripts/smc-session` wraps it (see
  [scripts/atlas](scripts/atlas/README.md)). Like `-dump`, it collides
  with a running exporter on Linux.
- `-debug`: log every HTTP request in full.

At startup it scans every key once, to learn where each one is, and exits
with an error if the SMC directory is missing or it can't write
`key_at_index`.

### Install from a release

Each release has a linux/amd64 binary and a `SHA256SUMS` file. Pin both
by URL and checksum:

```
v=v0.1.0
curl -fsSLO https://github.com/directionless/applesmc_exporter/releases/download/$v/applesmc_exporter_${v}_linux_amd64
curl -fsSLO https://github.com/directionless/applesmc_exporter/releases/download/$v/SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS
```

Releases carry GitHub build provenance:
`gh attestation verify applesmc_exporter_${v}_linux_amd64 -R directionless/applesmc_exporter`.

## Metrics

- The keys below, as gauges, labelled with the SMC `key`. A key this
  machine doesn't have (the 11,5 has no `AC-W` or `LDSD`) is left out for
  good, named once in the startup log.
- `applesmc_scrape_success`: 1 when every key was read this scrape, else 0.
- `applesmc_scrape_duration_seconds`: how long the SMC reads took.
- `service_build_info` and `service_last_activity_timestamp_seconds{activity="read"}`
  (set when a scrape reads every key), and the Go and process metrics.

A key that can't be read, has an unexpected type, or decodes to NaN is
left out of that scrape, never reported as 0: 0 is a real reading (DC in
is 0 W on battery).

### Example: a big charger on a small cable

macbook3 had run on a 140 W charger for months, yet
`applesmc_ac_input_limit_watts` read 55.2, the same as the hosts on 61 W
chargers. The charger keys showed why (stop the exporter first, on Linux):

```
applesmc_exporter -sample 1s AC-W ACIC ACPW D1IR D2IR D3IR D4IR
```

At the port in use (`AC-W`), the charger offered 3000 mA (`D2IR`). A USB-C
cable carries more than 3 A only if it's marked as a 5 A cable, and this
one wasn't. On a 5 A cable the offer went to 4700 mA and the limit to
79.5 W (4184 mA, the 14,3's own cap). Nothing else on the machine shows
this. Both are exported now: for a 14,3, `applesmc_ac_input_limit_watts
< 79` says the limit is low, and `max by (instance)
(applesmc_charger_offer_amps) <= 3` says why: the cable or the charger
offers no more than 3 A. (With one charger attached, the port in use is
the only one offering anything.)

Under CPU load alone it made no difference: heat held macbook3 at
57-58 W either way. A machine held by its charger instead (macbook1, at
97% of its limit, its die cooling) shows as
`applesmc_power_watts{measure="dc_in"} / applesmc_ac_input_limit_watts`
staying near 1.

## Keys, and why we believe them

Every key is in [`pkg/keys/keys.go`](pkg/keys/keys.go) with the published
sources that name it and the checks made on the hardware. A key goes in
only with a source and a check, or, when nobody has published it, checks
on more than one machine; those keys say so. This section is generated
from that table.

<!-- keys:begin -->
| Key | Type | Means | Series |
|---|---|---|---|
| `PDTR` | `flt` | power in from the charger (DC in) | `applesmc_power_watts{key="PDTR",measure="dc_in"}` |
| `PSTR` | `sp87` | total power the system draws | `applesmc_power_watts{key="PSTR",measure="system"}` |
| `VD0R` | `flt` | voltage in from the charger | `applesmc_dc_in_volts{key="VD0R"}` |
| `ID0R` | `flt` | current in from the charger | `applesmc_dc_in_amps{key="ID0R"}` |
| `PC0R` | `flt` | power into the CPU package's regulators | `applesmc_power_watts{key="PC0R",measure="cpu_input"}` |
| `ACIC` | `ui16` | the charger input current limit (the SMC gives mA) | `applesmc_ac_input_limit_amps{key="ACIC"}` |
| `ACPW` | `ui32` | the charger input power limit (the SMC gives mW) | `applesmc_ac_input_limit_watts{key="ACPW"}` |
| `AC-W` | `si8` | the USB-C port the charger is in (-1 on battery) | `applesmc_ac_port{key="AC-W"}` |
| `MSLD` | `ui8` | the lid is closed (1) or open (0) | `applesmc_lid_closed{key="MSLD"}` |
| `LDSD` | `ui8` | the built-in display's state (3 on, 0 off) | `applesmc_display_state{key="LDSD"}` |
| `MSTc` | `ui8` | how hard the SMC is limiting the CPU for heat (0 not at all) | `applesmc_cpu_limit_level{key="MSTc"}` |
| `D1VR` | `ui16` | the voltage the charger on a USB-C port offers (the SMC gives mV) | `applesmc_charger_offer_volts{key="D1VR",port="1"}` |
| `D2VR` | `ui16` | the voltage the charger on a USB-C port offers (the SMC gives mV) | `applesmc_charger_offer_volts{key="D2VR",port="2"}` |
| `D3VR` | `ui16` | the voltage the charger on a USB-C port offers (the SMC gives mV) | `applesmc_charger_offer_volts{key="D3VR",port="3"}` |
| `D4VR` | `ui16` | the voltage the charger on a USB-C port offers (the SMC gives mV) | `applesmc_charger_offer_volts{key="D4VR",port="4"}` |
| `D1IR` | `ui16` | the current the charger on a USB-C port offers (the SMC gives mA) | `applesmc_charger_offer_amps{key="D1IR",port="1"}` |
| `D2IR` | `ui16` | the current the charger on a USB-C port offers (the SMC gives mA) | `applesmc_charger_offer_amps{key="D2IR",port="2"}` |
| `D3IR` | `ui16` | the current the charger on a USB-C port offers (the SMC gives mA) | `applesmc_charger_offer_amps{key="D3IR",port="3"}` |
| `D4IR` | `ui16` | the current the charger on a USB-C port offers (the SMC gives mA) | `applesmc_charger_offer_amps{key="D4IR",port="4"}` |

### `PDTR`: power in from the charger (DC in)

Published:

- iStat's sensor list for MacBookPro14,3 (acidanthera/VirtualSMC, Docs/iStat.txt): "DC In"
- acidanthera/VirtualSMC, Docs/SMCKeys.txt: "DC-In total power in Watts"
- acidanthera/VirtualSMC, Docs/SMCSensorKeys.txt: "DC In rail power (ID0R * VD0R) (Watts)"
- Stats app (exelban/stats, Modules/Sensors/values.swift), as a power sensor: "DC In"

Checked:

- 2026-12-09, macbook1-3: type flt (little-endian float32)
- 2026-12-09, macbook1-3: VD0R × ID0R matches PDTR (macbook1: 19.124 V × 1.418 A = 27.1 W against PDTR 27.03 W; 19.172 V × 1.472 A = 28.2 W against 28.29 W)
- 2026-12-11, macbook1-4 (13,3, 14,3, 11,5), 5 minutes unplugged: 0 on battery on all four, back to 22-30 W on the charger

Not yet checked:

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
- 2026-12-10, MacBookPro13,2 on macOS (sp78 there): on the charger with the battery idle it equals DC in (PD0R, that model's PDTR) one second later (correlation 0.973 at a 1 s lag, 0.92 at none), as "Delayed 1 Second" says
- 2026-12-10, MacBookPro13,2: on battery it stays up while DC in drops to about 0, and matches the battery's discharge power (PPBR, and B0AV × B0AC within 1-2%)
- 2026-12-11, macbook1-4: on the charger with the battery full, within 0.2 W of PDTR at every load step from 22 to 64 W
- 2026-12-11, macbook1-4, 5 minutes unplugged: stays up on battery (22.5-27.6 W) and equals the battery's discharge, B0AV × B0AC (= power_supply's voltage × current), within 0.1 W on all four
- 2026-12-11, MacBookPro13,2 charging from 86%: PSTR 10.2 W + the battery's charge power (B0AP, = B0AV × B0AC) 15.2 W = 97.7% of DC in (26.0 W): what the system draws, charging excluded

Not yet checked:

- Accuracy against a power meter.
- While charging on the hosts (checked on 13,2 only).

### `VD0R`: voltage in from the charger

Published:

- iStat's sensor list for MacBookPro14,3 (acidanthera/VirtualSMC, Docs/iStat.txt): "DC In"
- Stats app (exelban/stats, Modules/Sensors/values.swift), as a voltage sensor: "DC In"

Checked:

- 2026-12-09, macbook1-3: type flt (little-endian float32)
- 2026-12-09, macbook1-3: VD0R × ID0R matches PDTR (macbook1: 19.124 V × 1.418 A = 27.1 W against PDTR 27.03 W; 19.172 V × 1.472 A = 28.2 W against 28.29 W)
- 2026-12-09, macbook1: 19.1 V, inside the charger port's USB-PD voltage range (D2VM-D2VX 18.7-21 V, D3VM-D3VX 19-21 V)
- 2026-12-11, macbook1-4, 5 minutes unplugged: 0 on battery on all four (0.00007 V on the 11,5)

Not yet checked:

- Accuracy against a USB-C power meter.

### `ID0R`: current in from the charger

Published:

- iStat's sensor list for MacBookPro14,3 (acidanthera/VirtualSMC, Docs/iStat.txt): "DC In"
- acidanthera/VirtualSMC, Docs/SMCSensorKeys.txt: "DC In rail current. (Amps)"
- Stats app (exelban/stats, Modules/Sensors/values.swift), as a current sensor: "DC In"

Checked:

- 2026-12-09, macbook1-3: type flt (little-endian float32)
- 2026-12-09, macbook1-3: VD0R × ID0R matches PDTR (macbook1: 19.124 V × 1.418 A = 27.1 W against PDTR 27.03 W; 19.172 V × 1.472 A = 28.2 W against 28.29 W)
- 2026-12-11, macbook1-4, 5 minutes unplugged: 0.0001-0.003 A on battery

Not yet checked:

- Accuracy against a USB-C power meter.

### `PC0R`: power into the CPU package's regulators

Published:

- iStat's sensor list for MacBookPro14,3 (acidanthera/VirtualSMC, Docs/iStat.txt): "CPU Computing Highside"
- iStat's sensor list for MacBookPro13,2 (acidanthera/VirtualSMC, Docs/iStat.txt): "CPU Highside (PBUS)"

Checked:

- 2026-12-10, MacBookPro13,2 on macOS: = VP0R × IC0R (the 12.8 V internal bus × CPU current; median ratio 1.0000)
- 2026-12-10, MacBookPro13,2: 1.15-1.25 × PCPT (package power, = powermetrics') at every CPU and GPU load step; the excess is regulator loss, which RAPL can't see
- 2026-12-11, macbook1-4: type flt; 1.07-1.29 × the RAPL package power (intel-rapl:0) at every load step from 10 to 43 W; the ratio is highest at idle

Not yet checked:

- VP0R × IC0R on 14,3 (IC0R wasn't recorded there).
- Whether it covers the CPU package alone or other loads on the same regulators; GPU load wasn't tried on the hosts.

### `ACIC`: the charger input current limit (the SMC gives mA)

Published: nothing found; the checks below are the only evidence.

Checked:

- 2026-12-10, MacBookPro13,2 on macOS, the 87 W adapter in each port and the 45 W in two: about 96.8% of the adapter's offered current (D?IR at the port in use), capped at 2904 mA (45 W, 2.25 A offered: 2176 mA; 87 W, 4.3 A: 2904); 0 on battery
- 2026-12-11, macbook1-3 (13,3, 14,3), each on an adapter offering 20 V 3 A: 2904 mA on the charger, 0 for the 5 minutes unplugged, 2904 again on it
- 2026-12-11, macbook3 (14,3), its 140 W adapter: offered 3000 mA through one cable (2904 mA, as above) and 4700 mA through a 5 A cable, giving 4184 mA: below 96.8% of the offer, so the 14,3 caps it, as the 13,2 caps it at 2904
- 2026-12-11, macbook4 (11,5, MagSafe 2, 85 W adapter): 4096 mA on the charger, 0 unplugged, 4096 again on it

Not yet checked:

- Whether the SMC holds DC in to it (see ACPW).

### `ACPW`: the charger input power limit (the SMC gives mW)

Published: nothing found; the checks below are the only evidence.

Checked:

- 2026-12-10, MacBookPro13,2 on macOS, the 87 W adapter in each port and the 45 W in two: ACIC × the port's lowest voltage (D?VM: 2904 mA × 19 V = 55176, 2176 × 19 = 41344), lower for a few seconds after plugging in (13794 = 2904 × 4.75 V, before the adapter went up from 5 V); 0 on battery
- 2026-12-11, macbook1-3: 55176 mW (= 2904 mA × 19 V) on the charger, 0 for the 5 minutes unplugged, 55176 again on it (macbook1 read 13794 mW for a moment first, as on the 13,2)
- 2026-12-11, macbook3: 79496 mW (= 4184 mA × 19 V) once its 140 W adapter was on a 5 A cable, up from 55176 on a 3 A one
- 2026-12-11, macbook4 (11,5): 85000 mW on its 85 W adapter, 0 unplugged, 85000 again on it
- 2026-12-11, macbook1 (13,3), 5 minutes with all CPUs busy: DC in held at 53-54 W (median 53.6, 97% of 55.2) while the die cooled from 97.4 to 93.5 °C with the fans below their maximum and MSTc at 0: held back by power, not heat, and the only limit near it is ACPW

Not yet checked:

- That ACPW is what held macbook1: the test is a 5 A cable, as on macbook3, and DC in rising past 55 W.
- Why macbook3 drew 56.9 W against 55.2 W on its 3 A cable (2026-12-11, at 100 °C, held by heat): either the hold isn't exact or DC in and ACPW are measured differently.

### `AC-W`: the USB-C port the charger is in (-1 on battery)

Published:

- acidanthera/VirtualSMC, Docs/SMCKeys.txt: "AC adapter winner port"

Checked:

- 2026-12-10, MacBookPro13,2 on macOS: the charger moved through all four ports, and AC-W followed it (1 top left, 2 bottom left, 3 top right, 4 bottom right); with two adapters, the one offering more; -1 on battery
- 2026-12-11, macbook1-3: the port whose adapter voltage (D?VR) is non-zero (3, 3 and 2); -1 for the 5 minutes unplugged, the same port again after
- 2026-12-11, macbook4 (11,5, MagSafe 2): no AC-W key, so no series there

Not yet checked:

- Moving the charger between ports on the hosts while recording (macbook1 was dumped in two ports, 2026-12-09, but AC-W wasn't compared).

### `MSLD`: the lid is closed (1) or open (0)

Published: nothing found; the checks below are the only evidence.

Checked:

- 2026-12-11, MacBookPro13,2 on macOS: 0 with the lid open, 1 from closing it until it slept, 0 when it was opened again
- 2026-12-11, macbook1-4 (13,3, 14,3, 11,5): 1 on all four, lids closed
- 2026-12-11, macbook3 (14,3) and macbook4 (11,5): 0 with the lid opened

Not yet checked:

- Closing and opening the lid while recording on the hosts (only a dump each way so far), and opening the lid on macbook1 and macbook2.

### `LDSD`: the built-in display's state (3 on, 0 off)

Published: nothing found; the checks below are the only evidence.

Checked:

- 2026-12-11, MacBookPro13,2 on macOS: 3 with the display on, 0 from closing the lid until it slept, 3 when it was opened again
- 2026-12-11, macbook1-3 (13,3, 14,3): 0 with the lids closed
- 2026-12-11, macbook3 (14,3): 3 with the lid opened
- 2026-12-11, macbook4 (11,5): no LDSD key, so no series there

Not yet checked:

- Whether Linux blanking the console with the lid open (bl_power, DPMS) moves it.

### `MSTc`: how hard the SMC is limiting the CPU for heat (0 not at all)

Published:

- acidanthera/VirtualSMC, Docs/SMCSensorKeys.txt: "CPU Plimit"

Checked:

- 2026-12-11, MacBookPro13,2 on macOS, CPU and GPU at full load: 0 for the first 56 s, then between 1 and 6 with the die at 93-95 °C, rising and falling, until the load stopped
- 2026-12-11, macbook1-4: 0 in every dump (idle), and on macbook4 (11,5) once with the die at 97 °C
- 2026-12-11, macbook3 (14,3), all 8 CPUs busy for 5 minutes: 0 through 40 s at 100.9 °C with the fans at full speed and Linux counting 100-300 thermal-throttle events a second; then 0 to 31 in 25 s, held at 31 until the load stopped, 0 by the first sample after. At 31 the CPU dropped to about 40 W for a second every few seconds, the die eased to 98 °C, and Linux's throttle counts all but stopped: the SMC had taken over
- 2026-12-11, macbook4 (11,5), the same run: 0 until about 25 s after the die reached 100 °C with the fans at their maximum (6158 rpm), then 0 to 29 in about 20 s, held at 29 until the load stopped, 0 within 15 s after. At 29 the CPU fell to 800 MHz for stretches; Linux's throttle counts kept climbing throughout, about 400 a second
- 2026-12-11, macbook1 (13,3), the same run: 0 throughout; it never reached its thermal limit (the die peaked at 97.4 °C and cooled to 93.5 °C with the fans below their maximum), held back by power instead (see ACPW)

Not yet checked:

- What each level does; the scale differs by model.
- The 13,3 at its thermal limit: on a 3 A cable it never got there.
- How the SMC limits the CPU: the RAPL power limits (PL1 100 W, PL2 125 W) didn't change.

### `D1VR`, `D2VR`, `D3VR`, `D4VR`: the voltage the charger on a USB-C port offers (the SMC gives mV)

Published:

- acidanthera/VirtualSMC, Docs/SMCKeys.txt, for D2VR-D4VR (D1VR isn't listed): "AC port voltage (in mV)"

Checked:

- 2026-12-10, MacBookPro13,2 on macOS, four adapters, one and two at a time, in each port: each port reads its attached adapter's USB-PD offer, in use or not (20 V, with 2.25 A from the 45 W adapter, 3 A from the 61 W, 4.3 A from the 87 W, 4.7 A from the 140 W); 5 V 3 A for a moment after attaching; 0 with no adapter
- 2026-12-11, MacBookPro13,2: a USB stick in three ports and a bus-powered USB-C display left every port's offer unchanged: a device the Mac powers doesn't set it
- 2026-12-11, macbook1-3 (13,3, 14,3): 20 V 3 A at the port in use (AC-W), 0 at the other three; all 0 for the 5 minutes unplugged, back after
- 2026-12-11, macbook3 (14,3): its 140 W adapter offered 3000 mA through one cable and 4700 mA through a 5 A cable: the offer is what the adapter and the cable together allow
- 2026-12-11, macbook4 (11,5, MagSafe 2): no such keys, so no series there

Not yet checked:

- Two adapters at once on the hosts.
- Which physical port each number is on the 15" models (on the 13,2: 1 top left, 2 bottom left, 3 top right, 4 bottom right).

### `D1IR`, `D2IR`, `D3IR`, `D4IR`: the current the charger on a USB-C port offers (the SMC gives mA)

Published:

- acidanthera/VirtualSMC, Docs/SMCKeys.txt, for D2IR-D4IR (D1IR isn't listed): "AC port current (in mA)"

Checked:

- 2026-12-10, MacBookPro13,2 on macOS, four adapters, one and two at a time, in each port: each port reads its attached adapter's USB-PD offer, in use or not (20 V, with 2.25 A from the 45 W adapter, 3 A from the 61 W, 4.3 A from the 87 W, 4.7 A from the 140 W); 5 V 3 A for a moment after attaching; 0 with no adapter
- 2026-12-11, MacBookPro13,2: a USB stick in three ports and a bus-powered USB-C display left every port's offer unchanged: a device the Mac powers doesn't set it
- 2026-12-11, macbook1-3 (13,3, 14,3): 20 V 3 A at the port in use (AC-W), 0 at the other three; all 0 for the 5 minutes unplugged, back after
- 2026-12-11, macbook3 (14,3): its 140 W adapter offered 3000 mA through one cable and 4700 mA through a 5 A cable: the offer is what the adapter and the cable together allow
- 2026-12-11, macbook4 (11,5, MagSafe 2): no such keys, so no series there

Not yet checked:

- Two adapters at once on the hosts.
- Which physical port each number is on the 15" models (on the 13,2: 1 top left, 2 bottom left, 3 top right, 4 bottom right).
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
| `spXY` | 2 | big-endian signed, X integer and Y fraction bits (hex digits): `sp87` is int16 / 128, `sp78` int16 / 256 |
| `fpXY` | 2 | the same, unsigned: `fpe2` (fan rpm) is uint16 / 4 |
| `ui8`, `ui16`, `ui32` | 1, 2, 4 | big-endian unsigned |
| `si8`, `si16` | 1, 2 | big-endian signed |

`flt` is little-endian while the integer types are big-endian; both were
checked against values on the MacBooks.

## Machines

Where the evidence comes from. The raw readings are in [`dumps/`](dumps/).

| Host | Model | OS | What ran |
|---|---|---|---|
| macbook1 | MacBookPro13,3 (15", 2016) | Proxmox, Linux | the exporter, `-dump`, charger moved between ports, `rapl-check`, `unplug-check` |
| macbook2, macbook3 | MacBookPro14,3 (15", 2017) | Proxmox, Linux | the exporter, `-dump` (macbook3 lid closed and open), `rapl-check`, `unplug-check` |
| macbook4 | MacBookPro11,5 (15", mid 2015) | Proxmox, Linux | `-dump` lid closed and open, `rapl-check`, `unplug-check` |
| (a spare) | MacBookPro13,2 (13", 2016) | macOS 12.7.6 | `-dump`, keys against `powermetrics` and `ioreg` under CPU, GPU and charger changes, four adapters (45-140 W) in each port, discharge and charging, USB devices, a heat pack, sleep; every key classified in [docs/mbp13_2-keys.md](docs/mbp13_2-keys.md) |

The same key can have a different type on another model (`PSTR` is `sp87`
on the hosts and `sp78` on the 13,2), and names differ (the 13,2's DC in
is `PD0R`, not `PDTR`). The exporter checks each key's type when it reads.

## Other findings

Known, but not exported, because something else already has them or
they aren't understood well enough. For the 13,2, every key and what's
known of it is in [docs/mbp13_2-keys.md](docs/mbp13_2-keys.md).

- `PCPT` and `PCPC` are the RAPL package and core power
  (`/sys/class/powercap/intel-rapl:0`, `:0:0`), within 0.16 W on all four
  hosts; node-exporter's rapl collector reads those. `PCPG` is the
  integrated GPU's share (checked on the 13,2 under GPU load).
- `PPBR` = `VP0R` × `IPBR` is the battery's discharge plus 0.4-1.4 W on
  battery (the 13,2 and all four hosts), and a steady 1.4-4.7 W (by host)
  on the charger, whether the battery is full or charging at 15 W. Not
  battery power; unexplained, so not exported.
- Battery (13,2, charging from 86%): `B0AP` (flt) is battery power in
  watts, positive charging and negative discharging, = `B0AV` × `B0AC`
  (mV, signed mA). `CHBI` is the charge current asked for (mA), `CHNC` /
  `BNCR` the reason it isn't charging (24 when Optimized Battery Charging
  held it; ioreg's NotChargingReason), `BQCC` counts charge passed (mAh).
  On the charger, `PSTR` excludes charging: `PSTR` + `B0AP` = 97.7% of DC
  in. On the hosts `B0AC`, `B0AV` and `B0RM` equal power_supply's
  current, voltage and charge exactly (unplugged, 2026-12-11), so
  node-exporter has them already; `B0AP` matches their product on the
  14,3 and 13,3 but runs 1.2 W low on the 11,5.
- `TC0F` is the CPU die temperature macOS reports (`powermetrics`,
  correlation 0.999); `TC0P` is a slow proximity sensor, 9-19 °C below the
  die. Temperatures and fans come through hwmon already; the fan labels
  "Left side" / "Right side" are from `F0ID` / `F1ID`.
- USB-C (13,2): `D1`-`D4` are the ports (top left, bottom left, top right,
  bottom right). `D?in` / `D?is` are the adapter's name and serial
  (`D?in` decodes to text, such as "140W USB-C Power Adapter"). `D?VM` /
  `D?VX` are the adapter's lowest and highest voltage.
- Lid (13,2, macbook3, macbook4): `NOPB` reads 128 while the lid is
  closed and 0 open, like `MSLD`, but nothing names it. `LDSB` is the
  brightness macOS sets (0-255); on Linux it stays 0 with the screen on,
  so it isn't exported. `CLWK` (time since wake) is stuck on the hosts, at
  0 or 65535.
- `MSTi` ("2nd GPU Plimit") went 0 → 1 on the 13,2 at its thermal limit,
  and 0 → 15 on macbook3 alongside `MSTc` under CPU load alone, with the
  discrete GPU idle: not understood, so not exported.
- Five minutes of full CPU load (`dumps/rapl-macbook*-140w-*`,
  `*-sustained-*`): macbook3 (14,3) and macbook4 (11,5) were held by
  heat, at 100 °C with the fans at full speed, at 57-58 W and 64-70 W,
  well under their input limits (79.5 W, 85 W). macbook1 (13,3) was held
  by power instead: 53.6 W, 97% of its 55.2 W input limit, with the die
  cooling and the fans below their maximum.

`scripts/unplug-check` (Linux, root) records the charger, battery and
power keys next to power_supply while the charger is unplugged and
plugged back in, prompting for each and watching the charge.
`scripts/rapl-check` (Linux, root) records the power, voltage and
temperature keys next to RAPL at 1 Hz while stepping CPU load, for
checking keys on a new model, then holds full load for 5 minutes with the
charger limit, `MSTc` / `MSTi` and the kernel's throttle counts,
frequency and power limits, to see what limits the machine. `scripts/redact-dump` blanks the adapter
serials in a `-dump` before it's shared. `scripts/smc-session` and
`scripts/atlas/` record every key through a session of tests and classify
them; [scripts/atlas](scripts/atlas/README.md) has the workflow.

## Adding a key

1. Add a row to `All` in `pkg/keys/keys.go`, with its sources, the checks
   that confirm it, and what's still unchecked. A key in a unit other than
   the metric's (mA, mW) gets a `Scale`.
2. `go test ./pkg/keys -update` regenerates the section above.
3. `make check`.

## Developing

`make help` lists the targets. `make hooks` once per clone; `make check`
is what CI runs. Releases: `make release-patch` from a clean `main` that
matches `origin/main`; the tag's workflow builds, attests and publishes.
