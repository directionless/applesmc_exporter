# Keys of a MacBookPro13,2

A 13" 2016 MacBook Pro (i5-6267U, Iris 550 with eDRAM, Touch Bar and T1;
SMC 2.37f25) on macOS 12.7.6, read through IOKit with `applesmc_exporter
-dump` and `-sample`, 2026-12-10 and -11. Not one of the hosts' models:
what holds here is a lead for 14,3, not evidence for it. The recordings
are in [`dumps/`](../dumps/); [`mbp13_2-atlas.tsv`](mbp13_2-atlas.tsv)
has every key with its class and every published name found.

What was done to it: CPU load (0-8 threads), GPU load (a Metal compute
loop), both at once until the fans and thermal limits engaged; four
adapters (45-140 W) one at a time and two at once, in each USB-C port; on
battery, then charging from 86%; screen brightness; disk writes; a USB 3
stick in three ports; a bus-powered USB-C display; the keyboard backlight; the camera; the speakers; a
heat pack on the palm rests, the trackpad and three spots underneath; the
lid closed until it slept, then opened.

Published names are from iStat's sensor list for this model
(acidanthera/VirtualSMC, Docs/iStat.txt), Apple's libSMC sensor
descriptions (Docs/SMCSensorKeys.txt), VirtualSMC's Docs/SMCKeys.txt, and
the Stats app (exelban/stats, Modules/Sensors/values.swift); the first
that names a key is shown. `?` in a key stands for the port number, 1-4.

The section between the markers is generated: change
[`mbp13_2-findings.tsv`](mbp13_2-findings.tsv) and run
`scripts/atlas/mbp13_2` (see [scripts/atlas](../scripts/atlas/README.md)).

<!-- atlas:begin -->
Of its 873 keys: 131 have a finding below; 168 more changed during the tests without one (133 with no published name either); the other 574 never changed (limits, settings, constants, and rails that read 0).

## Findings

### Power, voltage, current

| Key | Type | Finding | Published as |
|---|---|---|---|
| `IBAC` | `sp78` | battery current A, positive discharge | Battery Current (Amps) (Apple libSMC) |
| `IC0R` | `flt` | CPU regulator input current | CPU GPU/VCCIO/MEM (iStat) |
| `ID0R` | `flt` | DC in current | DC In (AMON) (iStat) |
| `ID0r` | `ui16` | raw unfiltered ID0R, ~3 mA/count |  |
| `IPBR` | `flt` | current for PPBR | Battery (BMON) (iStat) |
| `IPBr` | `ui16` | raw unfiltered IPBR |  |
| `PC0R` | `flt` | CPU regulator input power = VP0R x IC0R | CPU Highside (PBUS) (iStat) |
| `PCPC` | `sp78` | CPU core power = RAPL core | CPU Package Core (iStat) |
| `PCPG` | `sp78` | iGPU power (GPU load only) | CPU Package GPU (iStat) |
| `PCPT` | `sp78` | CPU package power = RAPL package | CPU Package Total (iStat) |
| `PD0R` | `flt` | DC in power = VD0R x ID0R (13,2 name for PDTR) | USBC/MPM Input (iStat) |
| `PPBR` | `flt` | VP0R x IPBR; tracks discharge on battery, 1.7 W on AC; unexplained | Battery (BMON) (iStat) |
| `PSTR` | `sp78` | system total power, 1 s delayed, excludes charging | System Total (iStat) |
| `PZ0G` | `flt` | copy of PC0R | Zone 0 average power (Watts) (Apple libSMC) |
| `PZ1G` | `flt` | copy of IPBR | Zone 1 average power (Watts) (Apple libSMC) |
| `VCAC` | `flt` | CPU core voltage | CPU IA Core (iStat) |
| `VCGC` | `flt` | iGPU voltage | Intel GPU (iStat) |
| `VD0R` | `flt` | DC in voltage | DC In (iStat) |
| `VP0R` | `flt` | internal bus voltage (12.8 V on AC, battery V on battery) | PBus (iStat) |

### Battery and charging

| Key | Type | Finding | Published as |
|---|---|---|---|
| `B0AC` | `si16` | battery current mA, signed | Battery Actual current. (A) (Apple libSMC) |
| `B0AP` | `flt` | battery power W, signed |  |
| `B0AV` | `ui16` | battery voltage mV | Battery Actual Voltage. (mV) (Apple libSMC) |
| `B0CT` | `ui16` | cycle count | Battery Cycle Count (VirtualSMC) |
| `B0DC` | `ui16` | design capacity |  |
| `B0FC` | `ui16` | full charge capacity | Battery full charge capacity. (mAh) (Apple libSMC) |
| `B0RM` | `ui16` | remaining capacity | Battery remain capacity. (mAh) (Apple libSMC) |
| `BC1V` | `ui16` | cell 1 voltage, mV | Battery Cell 1 Voltage (VirtualSMC) |
| `BC2V` | `ui16` | cell 2 voltage, mV | Battery Cell 2 Voltage (VirtualSMC) |
| `BC3V` | `ui16` | cell 3 voltage, mV | Battery Cell 3 Voltage (VirtualSMC) |
| `BCMV` | `ui16` | highest of the three cell voltages (BC1V-BC3V), mV |  |
| `BNCR` | `ui8` | copy of CHNC | Battery Not Charging Reason (VirtualSMC) |
| `BPII` | `sp78` | battery current A |  |
| `BQCC` | `si16` | charge passed mAh (ioreg PassedCharge) | Battery Passed Charge (kPassedCharge) (VirtualSMC) |
| `CHBI` | `ui16` | charge current requested mA | Battery charge current. (mAh) (CHBI) // usrsse2: should be mA, not mAh (Apple libSMC) |
| `CHNC` | `ui8` | not-charging reason (ioreg NotChargingReason) |  |

### USB-C ports

| Key | Type | Finding | Published as |
|---|---|---|---|
| `AC-I` | `ui16` | counter, steps at plug events |  |
| `AC-W` | `si8` | port in use, -1 on battery; bigger adapter wins | AC adapter winner port (VirtualSMC) |
| `ACDI` | `ui16` | copy of ACIC |  |
| `ACEN` | `ui8` | 1 on AC, 0 on battery |  |
| `ACIC` | `ui16` | input current limit, ~96.8% of offer, cap 3 A |  |
| `ACPW` | `ui32` | input power limit = ACIC x D?VM |  |
| `D?CA` | `ui16` | attach count: +1 at each plug |  |
| `D?CD` | `ui16` | detach count: +1 at each unplug |  |
| `D?CR` | `ui16` | USB-PD contract count: the charger port went up by 2 across a sleep and wake; a USB device never moved it |  |
| `D?IR` | `ui16` | the attached adapter's offered current, mA: its contract, not a measurement |  |
| `D?JA` | `ui32` | 15000 for 2 s at a USB device's attach, then 7500; 15000 throughout for a bus-powered DisplayPort display |  |
| `D?JB` | `ui32` | power allotted to an attached device, mW: 15000 while one is attached (a USB stick, a bus-powered display), 7500 otherwise |  |
| `D?LR` | `ui8` | power-source state: 0 the adapter powering us, 2 an adapter attached but not chosen, 1 none (a USB device still reads 1) |  |
| `D?VM` | `ui16` | the attached adapter's lowest voltage, mV |  |
| `D?VR` | `ui16` | the attached adapter's offered voltage, mV, in use or not; 0 with none. Ports: D1 top left, D2 bottom left, D3 top right, D4 bottom right |  |
| `D?VX` | `ui16` | the attached adapter's highest voltage, mV |  |

### Temperatures

| Key | Type | Finding | Published as |
|---|---|---|---|
| `TB0T` | `sp78` | battery temp | Battery Temp(TB0T) (Apple libSMC) |
| `TB1T` | `sp78` | battery cell under the left palm rest | Battery Sensor 1 (iStat) |
| `TB2T` | `sp78` | battery temp | Battery Sensor 2 (iStat) |
| `TBXT` | `sp78` | battery temp max | Battery temp (Same as TB0T) (DegC) (Apple libSMC) |
| `TC0E` | `sp78` | CPU die temp, ~2 C under TC0F | CPU PECI Die filtered temp (DegC) (Apple libSMC) |
| `TC0F` | `sp78` | CPU die temp = powermetrics | CPU PECI Die filtered and adjusted temp for fan/power control (DegC) (Apple libSMC) |
| `TC0P` | `sp78` | CPU proximity, slow | CPU Proximity (iStat) |
| `TC1C` | `sp78` | core 1 temp | CPU Digital Core 1 (iStat) |
| `TC2C` | `sp78` | core 2 temp | CPU Digital Core 2 (iStat) |
| `TCFC` | `ui16` | PECI die-temp filter coefficient: 32 steady, drops to 3-4 on a fast rise | CPU PECI die temp filter coeff (Apple libSMC) |
| `TCGC` | `sp78` | GPU temp on die | Intel GPU (iStat) |
| `TCMX` | `sp78` | max of CPU core temps | Max PECI reported temp  (DegC) (Apple libSMC) |
| `TCMc` | `sp78` | eDRAM temp: 0 at idle (powered down), 45-81 C under load | CPU eDRAM Hot Indicator(PECI) (DegC) (Apple libSMC) |
| `TCSA` | `sp78` | system agent temp | CPU System Agent Core (iStat) |
| `TCXC` | `sp78` | max of CPU core temps | CPU Core (PECI) (iStat) |
| `TH0A` | `sp78` | SSD; warms a little under the right rear | SSD Proximity (iStat) |
| `TM0P` | `sp78` | memory proximity, slow | Memory Proximity (iStat) |
| `TPCD` | `sp78` | chipset die temp, follows CPU | Platform Controller Hub Die (iStat) |
| `TTLD` | `sp78` | left Thunderbolt controller die: +4 C with a USB stick in D1/D2, +16 C carrying a display from D2; warms under the left rear | Left Thunderbolt Die (iStat) |
| `TTRD` | `sp78` | right Thunderbolt controller die: warms with a device in D3, and under the right rear | Right Thunderbolt Die (iStat) |
| `TaLC` | `sp78` | airflow left: warms under the left rear | Airflow Left Side (iStat) |
| `TaRC` | `sp78` | airflow right: warms under the right rear | Airflow Right Side (iStat) |
| `Th1H` | `sp78` | fin stack right | Fin Stack Proximity Right (iStat) |
| `Th2H` | `sp78` | fin stack left | Fin Stack Proximity Left (iStat) |
| `Ts0P` | `sp78` | skin near the trackpad: +8 C with heat on the trackpad, +0.4 C from the left palm rest | Palm Rest (iStat) |
| `Ts0S` | `sp78` | synthetic skin, follows Ts0P | Synthetic bottom skin (DegC) (Apple libSMC) |
| `Ts1P` | `sp78` | trackpad (actuator) | Trackpad Actuator (iStat) |
| `Ts1S` | `sp78` | synthetic skin, follows Ts1P | Synthetic Top skin (DegC) (Apple libSMC) |

### Fans

| Key | Type | Finding | Published as |
|---|---|---|---|
| `F0Ac` | `fpe2` | fan 0 rpm (Left side) | Left Fan (iStat) |
| `F0ID` | `{fds` | fan 0 label |  |
| `F0Mn` | `fpe2` | fan 0 min rpm (1250, where the fans start) |  |
| `F0Mx` | `fpe2` | fan 0 max rpm (6336) |  |
| `F0Tg` | `fpe2` | fan 0 target rpm |  |
| `F1Ac` | `fpe2` | fan 1 rpm (Right side) | Right Fan (iStat) |
| `F1ID` | `{fds` | fan 1 label |  |
| `F1Mn` | `fpe2` | fan 1 min rpm |  |
| `F1Mx` | `fpe2` | fan 1 max rpm |  |
| `F1Tg` | `fpe2` | fan 1 target rpm |  |

### Display, lid, sleep, limits

| Key | Type | Finding | Published as |
|---|---|---|---|
| `CLWK` | `ui16` | time since wake, ~100 counts/s, saturates at 65535 | Clock since Wake (VirtualSMC) |
| `DPBR` | `ui16` | display backlight drive, ~5.4 x LDSB, 2-4 s behind |  |
| `EVCT` | `hex_` | event counter: went up at sleep |  |
| `LDSB` | `ui8` | display brightness set, 0-255 |  |
| `LDSD` | `ui8` | display state: 3 on, 0 off |  |
| `MSLD` | `ui8` | lid switch: 1 closed |  |
| `MSTc` | `ui8` | CPU thermal limit level: 0, then 2-5 with the die at 93-95 C | CPU Plimit (Apple libSMC) |
| `MSTi` | `ui8` | GPU limit: flickered to 1 at the thermal limit | 2nd GPU Plimit (Apple libSMC) |
| `NOPB` | `ui8` | unknown: 0, 128 while the lid was closed |  |

### Other

| Key | Type | Finding | Published as |
|---|---|---|---|
| `DT0A` | `sp78` | threshold 80 |  |
| `DT0B` | `sp78` | threshold 85 |  |
| `DT0C` | `sp78` | threshold 115 |  |

## Changed, meaning unknown

Where they changed (recordings, or "dumps": between full dumps), and the load they follow (r of 0.8 or more, in recordings where that load stepped). Changing strings are left out.

| Key | Type | Range | Changed in | Follows | Published as |
|---|---|---|---|---|---|
| `AC-h` | `ui8` | 239..255 | ports, adapters1, adapters2, battery, hands; dumps |  |  |
| `AC-l` | `ui8` | 225..226 | hands; dumps |  |  |
| `AC-p` | `ui8` | 2..5 | adapters1, adapters2; dumps |  |  |
| `AC-s` | `ui16` | 0..5 | ports, adapters2; dumps |  |  |
| `AC-t` | `ui16` | 8..19 | ports, adapters1, adapters2; dumps |  |  |
| `ADC0` | `ui16` | 38..1422 | idle, hands, hot, display; dumps | gpu+0.97 sys+0.97 cpu+0.92 |  |
| `ADC1` | `ui16` | 2910..2918 | idle, hands, hot, display; dumps |  |  |
| `ADC2` | `ui16` | 16..21 | idle, hands, hot, display; dumps |  |  |
| `ADC3` | `ui16` | 34..754 | idle, hands, hot, display; dumps | gpu+0.97 sys+0.96 cpu+0.92 |  |
| `ADC4` | `ui16` | 3541..3606 | idle, hands, hot, display; dumps | gpu-0.95 sys-0.95 cpu-0.89 |  |
| `ADC5` | `ui16` | 1608..1718 | idle, hands, hot, display; dumps | cpu_temp-0.94 |  |
| `ADC6` | `ui16` | 10..14 | idle, hands, hot, display; dumps |  |  |
| `ADC7` | `ui16` | 5..9 | idle, hands, hot, display; dumps |  |  |
| `ADC8` | `ui16` | 9..14 | idle, hands, hot, display; dumps |  |  |
| `ADC9` | `ui16` | 1..9 | idle, hands, hot, display; dumps | gpu+0.85 sys+0.82 |  |
| `ADCa` | `ui16` | 4..9 | idle, hands, hot, display; dumps |  |  |
| `ADCb` | `ui16` | 4..8 | idle, hands, hot, display; dumps |  |  |
| `ADCc` | `ui16` | 24..716 | idle, hands, hot, display; dumps | gpu+0.97 sys+0.97 cpu+0.91 |  |
| `ADCd` | `ui16` | 11..16 | idle, hands, hot, display; dumps |  |  |
| `ADCe` | `ui16` | 0..1 | hot |  |  |
| `ADCf` | `ui16` | 5..10 | idle, hands, hot, display; dumps |  |  |
| `ADCg` | `ui16` | 12..19 | idle, hands, hot, display; dumps |  |  |
| `ADCh` | `ui16` | 0..4 | idle, hands, hot, display; dumps |  |  |
| `ADCi` | `ui16` | 5..16 | idle, hands, hot, display; dumps |  |  |
| `ADCj` | `ui16` | 1..12 | idle, hands, hot, display; dumps |  |  |
| `ADCk` | `ui16` | 802..1454 | idle, hands, hot, display; dumps | cpu+0.87 |  |
| `ADCl` | `ui16` | 0..1408 | idle, hands, hot, display; dumps | gpu+0.98 sys+0.96 cpu+0.83 |  |
| `ADCm` | `ui16` | 4..764 | idle, hands, hot, display; dumps | gpu+0.98 sys+0.95 cpu+0.83 |  |
| `ADCn` | `ui16` | 5..9 | idle, hands, hot, display; dumps |  |  |
| `B0FG` | `hex_` |  | dumps |  |  |
| `B0OS` | `hex_` |  | dumps |  | Battery Extended Operation Status (kBExtendedOperationStatusCmd) (VirtualSMC) |
| `B0RI` | `ui16` | 0..3667 | hands; dumps |  |  |
| `B0St` | `hex_` |  | dumps |  | Battery Status (VirtualSMC) |
| `B0TF` | `ui16` | 0..65535 | battery, idle, hands; dumps | dc_in-0.83 | Battery Average Time to Full (VirtualSMC) |
| `BBIF` | `ui8` | 0..74 | ports, adapters2, battery |  |  |
| `BDD1` | `ui8` | 13..26 | ports, battery, idle, hands; dumps |  |  |
| `BDD2` | `ui8` | 12..26 | ports, battery, idle, hands; dumps |  |  |
| `BDD3` | `ui8` | 12..26 | ports, battery, idle, hands; dumps |  |  |
| `BFWC` | `ui16` |  | dumps |  |  |
| `BIMX` | `ui16` | 4394..6659 | cpusteps, ports, adapters1, adapters2, battery, idle, hands, hot, display; dumps |  |  |
| `BL0A` | `hex_` |  | dumps |  |  |
| `BL0B` | `hex_` |  | dumps |  |  |
| `BLTO` | `ui32` |  | dumps |  |  |
| `BQD1` | `ui16` |  | dumps |  | Battery Cell 1 Depth of Discharge (kDOD0) (VirtualSMC) |
| `BQD2` | `ui16` | 3648..3672 | cpusteps; dumps |  | Battery Cell 2 Depth of Discharge (kDOD1) (VirtualSMC) |
| `BQD3` | `ui16` | 3640..3648 | cpusteps; dumps |  | Battery Cell 3 Depth of Discharge (kDOD2) (VirtualSMC) |
| `BROS` | `ui16` | 0..150 | ports, adapters2, battery |  |  |
| `BRSC` | `ui16` | 82..100 | ports, battery, idle, hands; dumps |  | Battery State of Charge (VirtualSMC) |
| `BRTH` | `si8` | 1..5 | ports, adapters2, battery |  |  |
| `BRTM` | `si8` | -1..5 | ports, adapters2, battery |  |  |
| `BRTP` | `ui16` | 0..1 | ports, adapters2 |  |  |
| `BSIn` | `hex_` |  | dumps |  |  |
| `BTIL` | `ui16` | 472..3456 | ports, adapters2, battery; dumps | dc_in-0.83 |  |
| `BTTI` | `ui8` | 1..2 | ports; dumps |  |  |
| `BTVI` | `ui8` | 0..3 | ports, battery; dumps | dc_in+0.82 |  |
| `BTVS` | `fp1f` | 0.743408..0.769196 | battery; dumps | dc_in+0.82 |  |
| `Bvt1` | `ui32` |  | dumps |  |  |
| `CH0B` | `hex_` |  | dumps |  |  |
| `CHBV` | `ui16` | 12712..12720 | hands; dumps |  | Battery Charging Voltage (kChargingVoltage, mV) (VirtualSMC) |
| `CHGC` | `ui16` | 7170..55434 | battery, hands; dumps |  |  |
| `CHGI` | `ui16` | 0..768 | battery, idle, hands; dumps | dc_in+0.84 |  |
| `CHGV` | `ui16` | 12712..12720 | hands; dumps |  |  |
| `CHII` | `ui16` | 0..1452 | battery |  |  |
| `CLKT` | `ui32` | 34741..40966 | idle, hands, hot, display; dumps |  |  |
| `D1JD` | `{jst` |  | dumps |  |  |
| `D2JD` | `{jst` |  | dumps |  |  |
| `D3Cd` | `hex_` |  | dumps |  |  |
| `D3JD` | `{jst` |  | dumps |  |  |
| `DM0S` | `ui8` | 1..2 | hands, display; dumps |  |  |
| `DM0h` | `ui8` | 1..235 | idle, hands, hot, display; dumps |  |  |
| `DUTC` | `flag` |  | dumps |  |  |
| `ENV0` | `ui8` | 2..3 | hands; dumps |  |  |
| `F0VT` | `sp78` | 0..39.5469 | hot; dumps | cpu_temp+0.87 |  |
| `FOFC` | `ui32` |  | dumps |  |  |
| `FPDc` | `fp79` | 0..34.1797 | hands, hot; dumps | cpu_temp+0.82 |  |
| `FRmp` | `ui16` | 0..1 | hot; dumps |  |  |
| `FSDc` | `ui16` | 0..65280 | idle, hands, hot, display; dumps |  |  |
| `HDBS` | `ui8` | 0..1 | hands; dumps |  |  |
| `HDSW` | `hex_` |  | dumps |  |  |
| `IBSC` | `flt` | 0.0172811..6.44719 | cpusteps, ports, adapters1, adapters2, battery, idle, hands, hot, display; dumps | cpu+0.98 sys+0.92 batt_i-0.80 |  |
| `ICEc` | `ui16` | 4..9 | cpusteps, ports, adapters1, adapters2, battery, idle, hands, hot, display; dumps |  |  |
| `IM0c` | `ui16` | 1..9 | cpusteps, ports, adapters1, adapters2, battery, idle, hands, hot, display; dumps | gpu+0.84 |  |
| `IM1c` | `ui16` | 4..18 | cpusteps, ports, adapters1, adapters2, battery, idle, hands, hot, display; dumps |  |  |
| `IO3r` | `ui16` | 9..14 | cpusteps, ports, adapters1, adapters2, battery, idle, hands, hot, display; dumps |  |  |
| `IO5r` | `ui16` | 5..9 | cpusteps, ports, adapters1, adapters2, battery, idle, hands, hot, display; dumps |  |  |
| `KINC` | `ui16` |  | dumps |  |  |
| `LC2D` | `ui16` | 31313..39199 | idle, hands, hot, display; dumps |  |  |
| `LC2E` | `ui16` | 31313..39199 | idle, hands, hot, display; dumps |  |  |
| `LCCN` | `ui8` | 10..251 | idle, hands, hot, display; dumps |  |  |
| `LCCQ` | `ui8` | 1..253 | idle, hands, hot, display; dumps |  |  |
| `LCKN` | `ui8` | 0..255 | idle, hands, hot, display; dumps |  |  |
| `LCSA` | `ui8` | 3..253 | idle, hands, hot, display; dumps |  |  |
| `LCTN` | `ui8` | 0..255 | idle, hands, hot, display; dumps |  |  |
| `LCTQ` | `ui8` | 0..255 | idle, hands, hot, display; dumps |  |  |
| `LPMC` | `ui32` |  | dumps |  |  |
| `MSAc` | `fp88` | 0..6 | hot; dumps |  |  |
| `MSAg` | `fp88` | 0..1 | hot |  |  |
| `MSAj` | `fp88` | 0..4 | hot |  |  |
| `MSBP` | `ui16` |  | dumps |  |  |
| `MSBc` | `ui16` | 0..484 | hands; dumps |  |  |
| `MSBp` | `ui16` |  | dumps |  |  |
| `MSC0` | `ui32` | 9.81186e+06..9.81191e+06 | hands; dumps |  |  |
| `MSLC` | `ui8` | 0..6 | hot; dumps |  |  |
| `MSLF` | `ui8` | 0..1 | hot |  |  |
| `MSLG` | `ui8` | 0..1 | hot |  |  |
| `MSMN` | `ui8` | 18..19 | hands; dumps |  |  |
| `MSQM` | `ui8` | 1..4 | hands |  |  |
| `MSQW` | `ui16` | 124..155 | hands; dumps |  |  |
| `MSSS` | `{mss` |  | dumps |  |  |
| `MSTj` | `ui8` | 0..1 | hot |  |  |
| `MSX0` | `ui16` | 22..16446 | hands |  |  |
| `MSX9` | `ui8` | 0..64 | hands |  |  |
| `MSac` | `ui8` | 0..6 | hot; dumps |  |  |
| `MSag` | `ui8` | 0..1 | hot |  |  |
| `MSaj` | `ui8` | 0..1 | hot |  |  |
| `MSt0` | `flt` | 0..19.8065 | hot; dumps |  |  |
| `MT0c` | `flt` | 0..6 | hot; dumps |  |  |
| `MT0g` | `flt` | 0..1 | hot |  |  |
| `MT0t` | `flt` | 0..1 | hot; dumps |  |  |
| `OSWD` | `ui16` | 0..30 | idle, hands, hot, display; dumps |  | Operating System Watchdog Reboot timer (VirtualSMC) |
| `PZ0F` | `flt` | 2.191..41.1156 | cpusteps, ports, adapters1, adapters2, battery, idle, hands, hot, display; dumps | sys+0.98 gpu+0.98 cpu+0.92 cpu_temp+0.81 | Zone 0 Filtered Power (Apple libSMC) |
| `PZ0T` | `flt` | 0..19.8612 | hot; dumps |  | Zone 0 Abstract Throttle (Apple libSMC) |
| `PZ1E` | `flt` | 9.29..9.29003 | hands; dumps |  | Zone 1 Target Power (Apple libSMC) |
| `PZ1F` | `flt` | 0.124542..2.81318 | cpusteps, ports, adapters1, adapters2, battery, idle, hands, hot, display; dumps | batt_i-0.80 | Zone 1 Filtered Power (Apple libSMC) |
| `PZ2E` | `flt` | 59.2893..59.29 | hands; dumps |  | Zone 2 Target Power (Apple libSMC) |
| `PZ2F` | `flt` | 0.0175626..55.6512 | cpusteps, ports, adapters1, adapters2, battery, idle, hands, hot, display; dumps | gpu-0.89 sys-0.85 | Zone 2 Filtered Power (Apple libSMC) |
| `PZ2G` | `flt` | 0.0172811..6.44719 | cpusteps, ports, adapters1, adapters2, battery, idle, hands, hot, display; dumps | cpu+0.98 sys+0.91 | Zone 2 average power (Watts) (Apple libSMC) |
| `QCHA` | `flt` | 0..0.416992 | hot; dumps |  |  |
| `QCHE` | `flt` | 0..0.255435 | hot; dumps |  |  |
| `QCHa` | `si8` | -1..7 | hot; dumps |  |  |
| `QCLA` | `flt` | 0..1 | hot; dumps | cpu_temp+0.91 |  |
| `QCLE` | `flt` | 0..0.532245 | hot; dumps | cpu_temp+0.85 |  |
| `QCLV` | `ui8` | 0..101 | hot; dumps | cpu_temp+0.91 |  |
| `QCLa` | `si8` | -1..2 | hot; dumps | cpu_temp+0.90 |  |
| `QCLv` | `flt` | 0..0.404802 | hot; dumps | cpu_temp+0.91 |  |
| `QILE` | `flt` | 0..0.532245 | hot; dumps | cpu_temp+0.85 |  |
| `QILV` | `ui8` | 0..27 | hot; dumps | cpu_temp+0.85 |  |
| `QILv` | `flt` | 0..0.106449 | hot; dumps | cpu_temp+0.85 |  |
| `SAPN` | `ui8` | 0..1 | hands, hot, display; dumps |  |  |
| `SBFV` | `hex_` |  | dumps |  |  |
| `TA0V` | `sp78` | 15.3867..16.8828 | thermal, idle, hands, hot, display; dumps |  | Ambient virtual temp (DegC) (Apple libSMC) |
| `TCTD` | `sp78` | -127..1.375 | thermal, idle, hands, hot, display; dumps |  | CPU PECI die temp Trend (DegC) (Apple libSMC) |
| `TH0B` | `sp78` | -127..31.75 | thermal, idle, hands, hot, display; dumps |  | NAND Proximity 1 (iStat) |
| `TH0C` | `sp78` | -127..32.375 | thermal, idle, hands, hot, display; dumps | cpu_temp+0.88 | NAND Proximity 2 (iStat) |
| `TH0F` | `sp78` | -55.9805..-10 | thermal, idle, hands, hot, display; dumps |  | Drive OOBv3 relative filtered temp Max (DegC) (Apple libSMC) |
| `TH0R` | `sp78` | -127..-47.75 | thermal, idle, hands, hot, display; dumps |  | Drive 0 OOBv3 relative cooked temp Max (DegC) (Apple libSMC) |
| `TH0a` | `sp78` | -127..32.25 | thermal, idle, hands, hot, display; dumps |  | Drive 0 OOBv3 absolute raw temp A (DegC) (Apple libSMC) |
| `TH0b` | `sp78` | -127..31.75 | thermal, idle, hands, hot, display; dumps |  | Drive 0 OOBv3 absolute raw temp B (DegC) (Apple libSMC) |
| `TH0c` | `sp78` | -127..32.375 | thermal, idle, hands, hot, display; dumps | cpu_temp+0.88 | Drive 0 OOBv3 absolute raw temp C (DegC) (Apple libSMC) |
| `VCSC` | `flt` | 0.00479779..0.00498161 | cpusteps, ports, adapters1, adapters2, battery, idle, hands, hot, display; dumps |  | CPU VCCSA (iStat) |
| `WOr0` | `si8` | -1..2 | hot; dumps | cpu_temp+0.86 |  |
| `WPo0` | `si8` | -1..0 | hot; dumps | gpu+0.84 sys+0.81 |  |
<!-- atlas:end -->

## Notes

- The rails that read are the calibrated `IC0R`, `ID0R`, `IPBR` and raw,
  unfiltered lowercase twins: `ID0r` follows `ID0R` at about 3 mA per
  count (r 0.89, the gap being filtering); `IO3r`, `IO5r`, `IM0c`,
  `IM1c`, `ICEc` move by a few counts, near the noise floor.
- No key followed the keyboard backlight (off, middle, full), the camera
  (Photo Booth for a minute), or the speakers. On this model the keyboard
  backlight and camera are probably the T1's.
- Several raw ADC channels follow load closely (`ADC0`, `ADC3`, `ADCc`,
  `ADCl`, `ADCm`; `ADC4` inversely), and `ADC5` falls as the CPU heats, as
  a thermistor's count would. Which sensor each feeds is open.
- The heat pack placed the sensors: left rear `TTLD`, `TaLC`; centre
  `TB0T`/`TB2T`, `TM0P`, `TC0P`, both fin stacks; right rear `TTRD`,
  `TaRC`, weakly `TH0*`; left palm rest `TB1T`; trackpad `Ts1P`, `Ts0P`.
- A bus-powered display on D2 cost about 7 W of `PSTR` (display, its
  DisplayPort link and the GPU); no key measures what a port supplies,
  only what it allots (`D?JB`). `SAPN` went 1 to 0 when it attached and
  stayed 0.
- `PPBR` is not battery power: 1.7 W on the charger whether the battery
  is full or charging at 15 W; on battery about 0.4-1.2 W above the
  battery's discharge.
- On the charger `PSTR` excludes charging: `PSTR` + `B0AP` = 97.7% of DC
  in while charging at 15 W.

## Not yet tested

- A long discharge (to about 25%) and recharge to full, against `ioreg`
  AppleSmartBattery, to decode `BRTH`/`BRTM`, `BTIL`, `BIMX`,
  `BTVI`/`BTVS`, `B0RI`, `B0TF` and `CHGC`/`CHGI`/`CHII`.
- A restart (last, after everything else), for `MSSD`/`MSWr`.
- From the existing recordings, no hands needed: which sensor each `ADC?`
  channel feeds, the `LC*` counters, the fan curve (`F?Tg` against
  temperature).
