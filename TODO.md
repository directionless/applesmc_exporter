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

Names: iStat's MacBookPro13,2 section (VirtualSMC Docs/iStat.txt) agrees
with every power finding above: PC0R "CPU Highside (PBUS)", PCPT "CPU
Package Total", PCPC "CPU Package Core", PCPG "CPU Package GPU", PPBR
"Battery (BMON)", VP0R "PBus", VCAC "CPU IA Core", VCGC "Intel GPU",
PD0R "USBC/MPM Input". For 14,3 it names PDTR "DC In", PPBR "Battery
Current", IPBR "PBus", PC0R "CPU Computing Highside", TG0P "GPU Proximity"
and TG0D "Radeon GPU Die" (14,3 has a Radeon; 13,2 has no TG* keys).

GPU and thermal run (2026-12-10, 13,2): phases idle / 4×`yes` / idle /
Metal compute loop (GPU 99% busy) / idle / both / idle, 90 s each, 1 Hz,
powermetrics alongside. Steady values (last 20 s of each phase):

| key | idle | CPU | GPU | both | reading |
|---|---|---|---|---|---|
| PCPT | 1.99 | 16.15 | 6.79 | 21.48 | = powermetrics package 2.18 / 16.02 / 6.80 / 21.43 W |
| PCPC | 1.13 | 13.03 | 1.25 | 12.98 | cores: blind to GPU load |
| PCPG | 0.10 | 0.10 | 4.54 | 5.12 | GPU: blind to CPU load |
| PC0R | 2.73 | 18.67 | 8.33 | 25.15 | CPU+GPU input, about 1.15-1.25 × PCPT |
| VCGC | 0.04 | 0.03 | 0.78 | 0.76 | GPU volts |
| VCAC | 0.62 | 1.03 | 0.77 | 1.03 | CPU core volts |
| TC0F | 49.9 | 75.2 | 52.4 | 83.5 | = powermetrics "CPU die temperature" 49.7 / 75.4 / 52.4 / 83.6 (corr 0.999) |
| TC0E | 48.1 | 72.5 | 50.1 | 81.3 | the same, about 2 °C lower (corr 0.998) |
| TC1C/TC2C | 42 | 73 | 48 | 82 | per-core; TCMX/TCXC about their max |
| TCGC | 43.3 | 63.6 | 50.6 | 73.2 | GPU (on die: heats with the CPU too) |
| TCSA | 39.4 | 65.4 | 45.6 | 74.0 | system agent |
| TPCD | 39.1 | 58.4 | 45.0 | 66.1 | chipset die; follows the CPU (Skylake-U has it on package) |
| TC0P | 40.5 | 57.1 | 45.8 | 64.3 | CPU proximity: about 2/3 of a step in about 45 s, against a few s on the die |
| TM0P | 39.7 | 49.0 | 42.6 | 53.3 | memory proximity, slow (about 55 s) |
| Th1H / Th2H | 39.0 | 49.4 / 45.5 | 40.9 / 42.0 | 52.5 / 49.7 | fin stacks right / left |
| TaRC / TaLC | 29.1 / 31.3 | 30.6 / 31.6 | | 30.7 / 31.9 | airflow right / left: barely move |
| F0Ac / F1Ac | 0 | 0 | 0 | 758 / 815 | fans (fpe2 rpm); only came on with both loads; powermetrics "Fan" 803 |

Also: TH0A/B/C (SSD, NAND) +1-2 °C; TH0a/b/c copy them; TH0R/TH0F = them
- 80. TB0T = TB2T ≈ TBXT (battery, drifts with charge state, not load);
TB1T flat. Ts0P/Ts1P (palm rest) flat; Ts0S/Ts1S +1-1.5 slowly. TA0V flat
15.9 (a constant, not ambient). TW0P, TSDV, TH0x = -127: no sensor.
TCMc 0 at rest, 58-69 under CPU load only: unknown. TCFC (ui16) 32 → 27.5
→ 23.5 as load rises: unknown, maybe a cooling budget.

For the homelab dashboard: TC0P is a proximity sensor (slow, reads about 9-19
°C under the die), not the die; TC0F/TC0E are the die temperature as macOS
reports it, if 14,3 has them. TG0P is the Radeon's proximity sensor on 14,3
(no counterpart here). Which keys are the dashboard's "Left side" /
"Right side"? The fans (F0ID/F1ID name them so), not TaLC/TaRC (airflow)
or Th2H/Th1H (fin stacks), the left/right temperature pairs.

Still open:

- PPBR's 1.7 W on the charger with a full battery.
- Battery and port checks on 14,3 follow the same recipe (record at 1 Hz,
  act, read the transitions). RAPL: done, below.

## RAPL against the SMC on the hosts (2026-12-11)

`scripts/rapl-check` on macbook1-4 (Proxmox, kernel 7.0.2-6-pve; k8s
nodes, not drained, so idle carries pod load). DMI names macbook1
**MacBookPro13,3** (15", 2016), macbook2-3 MacBookPro14,3, macbook4
MacBookPro11,5. The earlier "macbook1-3" checks therefore span 13,3 and
14,3, not one model. Files `rapl-macbook{1..4}.tsv`, kept out of git. Load
0/1/2/4/8 `yes`, 60 s each, then idle; 1 Hz; no rows disturbed.

Steady (last 30 s per phase), RAPL watts from energy_uj deltas:

| host | idle pkg / PCPT | 4× pkg / PCPT | core vs PCPC (idle / 4×) | uncore, PCPG |
|---|---|---|---|---|
| macbook1 13,3 | 11.82 / 11.88 | 32.24 / 32.18 | 9.27 / 9.33, 29.59 / 29.53 | 0, 0 |
| macbook2 14,3 | 14.98 / 14.93 | 35.02 / 35.01 | 10.88 / 10.83, 30.79 / 30.78 | 0, 0 |
| macbook3 14,3 | 10.72 / 10.61 | 37.52 / 37.51 | 6.88 / 6.78, 33.49 / 33.48 | 0, 0 |
| macbook4 11,5 | 9.91 / 9.91 | 43.26 / 43.21 | 2.12 / 2.12, 30.73 / 30.68 | 0, 0 |

- `PCPT` (sp87 here, sp78 on 13,2) = RAPL package (`intel-rapl:0`) within
  0.16 W in every phase on all four; per sample, slope 0.97-0.995, r
  0.975-0.996 at the best lag (same second; macbook1 one row earlier).
- `PCPC` = RAPL core (`intel-rapl:0:0`), the same closeness.
- `PCPG` = 0 with RAPL uncore 0: headless, the iGPU idle. Consistent with
  13,2's GPU-only PCPG, but only checked at zero here.
- So PCPT/PCPC are RAPL as the SMC reads it. node-exporter's rapl
  collector (on by default) has those already, if it can read energy_uj
  (root-only since kernel 5.10); check that before exporting them twice.
- `PC0R` = 1.07-1.29 × PCPT (idle highest): the CPU's input side, VR losses
  included, which RAPL doesn't see. New information; type flt.
- `PPBR` = `VP0R` × `IPBR` here too (macbook4 13.0 V × 0.36 A = 4.7 W). On
  the charger with a full battery it's steady per host: 1.4, 1.8, 2.1,
  4.7 W, rising a little under load. Same puzzle as the 13,2's 1.7 W.
- `PSTR` ≈ `PDTR` (within 0.2 W at steady load, battery full, not charging).
- `VCAC` 0.9-1.0 V idle → 1.1 V loaded; `VCSC` about 0.9 flat; `VCTC` 0.
  11,5 has none of the three.
- Under 4-8× load `TC0F` reaches 100-101 °C on the 14,3s and 11,5 and the
  package drops from 4× to 8× (35.0 → 33.7, 43.3 → 40.1 W): thermal
  throttling. Fans top out at 5927/5490 rpm (14,3) and 6156/5700 (11,5).

## Asked for by the homelab overview dashboard

It curates TC0P, TG0P and two applesmc hwmon series labelled "Left side" /
"Right side" (gathered from elsewhere; unverified). Those labels are the
fans': the driver labels fanN from F?ID, and on the 13,2 F0ID is "Left
side", F1ID "Right side" (speeds F0Ac/F1Ac, fpe2 rpm), so they're fan
speeds, not temperatures. Evidence for what
those T* keys mean (sources + checks, as for the power keys) would ground
them; this exporter still won't export temps.

## Open

- Naming for new families: the `applesmc_power_watts{key,measure}` pattern
  extends to P*; volts/amps beyond DC-in need names (e.g.
  `applesmc_volts{key,measure}`). Decide with the evidence in hand.
- Battery B* keys: only if they add something power_supply doesn't.
