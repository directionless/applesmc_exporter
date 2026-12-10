# TODO: key discovery (after v0.1.0)

Goal: export every SMC key we have good grounds to understand, nothing we
don't. Each new key = one table row + one test line, plus its evidence.

## Plan agreed 2026-12-09

- Run Claude on one MacBook with the released binary (`-dump`), via sudo
  for that binary only (it needs root; the host is a hypervisor).
- Sources of meaning: public key lists (macOS Stats app, VirtualSMC key
  docs, smcFanControl). They disagree and aren't model-specific: hints
  only.
- Evidence on the hardware:
  - Arithmetic: P = V × I within a sensor family (PDTR = VD0R × ID0R
    already holds).
  - Compare with what Linux already reads: RAPL
    (`/sys/class/powercap/intel-rapl`) vs P* CPU/package keys;
    `/sys/class/power_supply` vs B*; hwmon temps.
  - Load changes, dumps before/during/after: idle, CPU stress, GPU, disk.
    Unplugging: one host at a time, under a minute (see the 2026-10-19
    low-battery incident in the homelab repo).
- Output: an evidence table (key, type, proposed metric, source, check
  that confirms it), then a release with the confirmed keys.

## Per USB-C port readings: first look (macbook1, 2026-12-09)

Data: `smcdata-macbook1-2026-12-09-a.txt` (charger in port 2) and `-b.txt`
(charger moved to port 3). Keys starting D*, VD*, ID*, PD*, AC*.

- Yes, per-port key families exist: `D1xx`..`D4xx` (four ports), same
  suffixes each: CA CD CR Cd IC IR JA JB JD JR JS LR VC VM VR VX + strings.
- Only the charger's port has non-zero `D?VR/VX/VM/IR` (moved 2 → 3).
  Big-endian ui16, mV and mA:
  - a, port 2: VR 21000, VX 21000, VM 18700, IR 2630
  - b, port 3: VR 20000, VX 21000, VM 19000, IR 3000
- VirtualSMC Docs/SMCKeys.txt names these: D?VR "AC port voltage (in mV)"
  ("Should be 0 when detached"), D?VM minimal, D?VX maximum voltage, D?IR
  "AC port current (in mA)", AC-W "AC adapter winner port" (the active
  adapter's port index). D?JA, ACPW, ACIC, ACDI: in no source found.
  Also worth a look: PPBR (Stats "Battery" power; iStat on 14,3 "Battery
  Current"), PC0C (CPU core power), PHPC (heatpipe power).
- `D?IR` is not the measured current (ID0R was 1.42 / 1.47 A), so these
  look like the USB-PD contract (offered/requested V and A), not sensors.
  Guess, needs a check (macOS `ioreg` AdapterDetails would settle it).
- `AC-W` (si8) = 2 then 3: the charger's port number. Two samples.
- `ACIC` = `ACDI` (ui16 mA) 2544 → 2904, and `ACPW` (ui32 mW) 47572 →
  55176 = `ACIC` × `D?VM` exactly in both: an input power limit/budget?
- `AC-h` 7 → 8: counter, maybe attach events. `AC-I` 110 → 121: unknown.
- Only one measured DC-in (`VD0R`/`ID0R`/`PDTR`); no per-port sensors.
  `VD0r`/`ID0r` (lower-case, ui16) look like raw ADC counts behind them.
- The charger is the shared multi-port one, so contract changes (2.63 →
  3 A) may come from it rebalancing, not from the port. Repeat with one
  port at a time, and a single-port charger, before trusting.
- `D1JA/JB` = 15000, `D2-4 JA/JB` = 7500 in both: per-port power budget
  in mW? Port 1 different.
- `DT0A/B/C` sp78 temps aren't T* keys, so hwmon doesn't export them.

## macOS as a reference

These MacBooks run Proxmox, and the user's own Mac is Apple Silicon (a
different SMC with different keys), so macOS cross-checks need an Intel
Mac on macOS, ideally the same model (e.g. one MacBook booted from an
external macOS disk for an afternoon). There: `powermetrics` (Apple's,
labelled CPU/GPU/package power), `ioreg -rn AppleSmartBattery` (adapter
watts/volts/amps, battery current, per-port USB-PD info), the `smc` CLI
from smcFanControl and the Stats app (raw keys with names). Compare those
labelled numbers with the raw keys read at the same moment.

## macOS reference: MacBookPro13,2 (2026-12-10)

A 13" 2016 (i5-6267U, SMC 2.37f25) on macOS 12.7.6, 87W Apple USB-C
adapter, battery full and not charging. **Not the hosts' model (14,3)**:
key names differ (`PD0R` here, `PDTR` there; `PSTR` is `sp78` here, `sp87`
there), so these are "holds on 13,2" findings and hints for 14,3, to be
checked there. `-dump` now runs on macOS (IOKit, no root);
`smcdata-mbp13_2-macos-2026-12-10.txt` is a full dump.

Method: a light sampler (about 200 keys at 1 Hz, about 1 W of overhead; a full
`-dump` spins the SMC driver for 3 s and adds about 13 W, which is useless for load
work) alongside `powermetrics -i 1000`, with CPU load stepped 0/1/2/4
`yes` every 20 s. Plus `ioreg -rn AppleSmartBattery`.

Confirmed here:

- `PD0R` = `VD0R` × `ID0R` (median ratio 1.0000): DC in, as `PDTR` on 14,3.
- `PSTR` = `PD0R` one second later (corr 0.92 at lag 0, 0.973 at lag 1),
  on the charger with the battery idle: "System Total (Delayed 1 Second)".
- `PCPT` (sp78) = powermetrics "Intel energy model derived package power"
  per load step: 2.14/2.11, 15.43/15.51, 15.05/15.15, 15.37/15.84, 2.19/2.17
  W. That's the RAPL package counter, so **on the hosts check PCPT against
  `/sys/class/powercap/intel-rapl:0`**. `PCPC` (about 0.8-0.85 of PCPT) then
  looks like RAPL cores (`intel-rapl:0:0`), `PCPG` like GT/uncore
  (`intel-rapl:0:1`); powermetrics doesn't split them on Intel, so RAPL is
  the check.
- `PC0R` = `VP0R` × `IC0R` (median 1.0000), about 1.15 × PCPT under load: CPU
  regulator input power on the 12.8 V bus (`VP0R`), losses included.
  `PZ0G` copies `PC0R`.
- `PPBR` = `VP0R` × `IPBR` (median 1.0000). **On battery it is the
  battery's discharge power**: 26-28 W, within 1-2% of `B0AV` × `B0AC` and
  of ioreg Voltage × Amperage (-2416 mA × 11.017 V = 26.6 W against PPBR
  26.7-27.0), and equal to PSTR. On the charger with the battery full it
  sits at 1.6-1.8 W while `B0AC` is 0 and ioreg Amperage 0: unexplained,
  maybe an offset or charger-path flow; not the backlight (unchanged from 0
  to full brightness). Stats' name, "Battery", fits the battery half.
- On battery (2026-12-10, about 2.5 min in total): PD0R/VD0R/ID0R drop to about 0
  within a second, PSTR stays up and tracks PPBR. `VP0R` becomes the
  battery voltage (about 11.0 V = `B0AV`); on the charger it's the 12.8 V bus.
  `B0AC` (si16 mA, negative = discharge) and `B0AV` are live (1 Hz), while
  ioreg's Amperage/Voltage update about once a minute.
- `VCAC` 0.60-0.65 V idle, 1.035 V loaded: CPU core voltage, probably.
- USB-C: charger port `D3VR` 20000 / `D3IR` 4300 = ioreg AdapterDetails
  Voltage 20000 / Current 4300 (86 W). **`D?VR`/`D?IR` are the adapter's
  contract, not measurements** (ID0R about 1.4 A), non-zero only on the charger's
  port and zeroed about 1 s before VD0R drops at unplug. `D?in/is/im/ii/if/ih` are
  the adapter's name/serial/maker/model/fw/hw strings (on all four ports).
- Port map, settled with one adapter at a time called out as it went in
  (87W, 61W, 140W, Anker 45W): **`D1` top left, `D2` bottom left, `D3` top
  right, `D4` bottom right**: D1/D2 left, D3/D4 right, one USB-C controller
  per side (ioreg shows two with two ports each). The first pass's map
  (D3 top left, D4 top right, D2 bottom right) was misread or misremembered.
  **`AC-W` = -1 on battery.** `ACEN` 1 on AC, 0 on battery.
- Two adapters (140W on D3, 61W on D4; and later 87W on D3 with the
  Anker 45W on D1, same result): each port's `D?VR`/`D?IR` shows its
  own adapter's offer (D4: 20000 / 3000), in use or not. **`AC-W` picks the
  bigger one**: unplug the 140W and AC-W goes 3 → 4 within a second; plug
  it back and AC-W returns to 3 (D3 offers 3000 for a second, then 4700).
  `D?LR` is the port's state: 0 in use, 2 attached but not in use (D4 with
  both in), 1 nothing; after the 140W came back, D4 read 0 too, so
  maybe 0 just means "sourcing" and 2 something else. `AC-p` 0 with one
  adapter, 2 with two, 3 after the replug: unknown.
- The `D?in/is/...` strings are the adapter in use, copied to all four
  ports (all said 140W with the 61W also in). ioreg's AdapterDetails is
  also not live: it said 140W / 94 W throughout, including the 25 s when
  only the 61W was attached.
- `AC-I` is a counter, not the adapter current (4301 → 4351 over the run,
  stepping at each plug event; macbook1's 110 → 121 fits). The 4301 vs
  4300 mA match was a coincidence.
- `ACIC`=`ACDI` (mA) and `ACPW` (mW) are the live input current/power
  limit: **about 96.8% of the adapter's offered current, capped at 3 A**, and ACPW
  = ACIC × `D?VM` (19 V). 61W (3000 mA, macbook1-b) → 2904; 87W (4300),
  140W (4700) → 2904, the cap; Anker 45W (2250) → 2176 / 41344. 0 on
  battery; for about a second after each attach a 5 V-stage value (ACPW/ACIC
  = 4.75 V: 2320/11020, 1424/6764, 2904/13794). The 3 A cap fits this
  model's own 61W-class (20 V / 3 A) rating; 14,3 ships 87W, so expect a
  different cap there.
- PPBR on AC holds at 1.70-1.78 W with every adapter, the 45W included
  (which carried up to 29 W of PD0R with `B0AC` at 0 throughout), and is not
  added on top on battery (there it matches battery power). Unexplained.
  ioreg's battery Amperage is no help: it updates about once a minute and showed
  -164 and -1125 mA left over from brief unplugs while `B0AC` read 0.
- Battery: `B0AV` = ioreg Voltage, `B0FC` = MaxCapacity, `B0RM` =
  CurrentCapacity, `B0DC` = DesignCapacity, `B0CT` = CycleCount. All in
  power_supply already.
- `DT0A/B/C` = 80/85/115 constant: thresholds, not readings.

Still open:

- PPBR's 1.7 W on the charger with a full battery.
- GPU load for PCPG (or do it on a host against RAPL).
- Everything above on 14,3: PCPT/PCPC/PCPG against RAPL needs no hands;
  battery and port checks follow the same recipe (record at 1 Hz, act,
  read the transitions).

## Asked for by the homelab overview dashboard

It curates TC0P, TG0P and the two hwmon temps labelled "Left side" /
"Right side" from node-exporter's applesmc hwmon data. Evidence for what
those T* keys mean (sources + checks, as for the power keys) would ground
them; this exporter still won't export temps.

## Open

- Naming for new families: the `applesmc_power_watts{key,measure}` pattern
  extends to P*; volts/amps beyond DC-in need names (e.g.
  `applesmc_volts{key,measure}`). Decide with the evidence in hand.
- Battery B* keys: only if they add something power_supply doesn't.
