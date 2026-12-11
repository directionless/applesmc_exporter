# Keys of a MacBookPro13,2

A 13" 2016 MacBook Pro (i5-6267U, Iris 550 with eDRAM, Touch Bar and T1; SMC 2.37f25) on macOS 12.7.6, read with `applesmc_exporter -dump` and a 1-2 Hz sampler through IOKit, 2026-12-10 to 2026-12-11. Not one of the hosts' models: what holds here is a lead for 14,3, not evidence. The raw readings are in [`dumps/`](../dumps/).

What was done to it: CPU load (0-8 threads), GPU load (a Metal compute loop), both at once until the fans and thermal limits engaged; four adapters (45-140 W) one at a time and two at once, in each USB-C port; on battery, then charging from 86%; screen brightness; disk writes; a USB 3 stick in three ports; the keyboard backlight; the camera; the speakers; a heat pack on the palm rests, the trackpad and three spots underneath; the lid closed until it slept, then opened.

Of its 873 keys: 127 have a finding below; 174 more changed during the tests without one (136 of them with no published name either); the other 572 never changed (limits, settings, constants, and rails that read 0). [`mbp13_2-atlas.tsv`](mbp13_2-atlas.tsv) classifies all of them, with every published name found.

Published names are from iStat's sensor list for this model (acidanthera/VirtualSMC, Docs/iStat.txt), Apple's libSMC sensor descriptions (Docs/SMCSensorKeys.txt), VirtualSMC's Docs/SMCKeys.txt, and the Stats app (exelban/stats, Modules/Sensors/values.swift); the first that names a key is shown. `?` in a family stands for the port number 1-4.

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
| `D?CA` | `ui16` | attach count |  |
| `D?CD` | `ui16` | detach count |  |
| `D?CR` | `ui16` | USB-PD contract count |  |
| `D?IR` | `ui16` | the attached adapter's offered current, mA (its contract, not a measurement) |  |
| `D?JB` | `ui32` | power allotted to an attached device, mW (15000 attached, 7500 not) |  |
| `D?LR` | `ui8` | power-source state: 0 powering us, 2 adapter attached not chosen, 1 none (a USB device is still 1) |  |
| `D?VM` | `ui16` | the attached adapter's lowest voltage, mV |  |
| `D?VR` | `ui16` | the attached adapter's offered voltage, mV, in use or not; 0 with none. D1 top left, D2 bottom left, D3 top right, D4 bottom right |  |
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
| `TTLD` | `sp78` | left Thunderbolt controller die: warms with a device in D1/D2, and under the left rear | Left Thunderbolt Die (iStat) |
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

## Named, but always 0

iStat lists 43 rail sensors for this model that read exactly 0 throughout, including while the rail they name was in use (display and keyboard backlight, camera, SSD, Wi-Fi):

`I18C` 1.8V, `IAPC` Wireless, `IB0L` Battery, `IBLR` Display Backlight, `IBTC` Bluetooth, `ICAC` CPU IA Core, `ICAM` CPU IA Core (IMON), `ICEC` CPU VccEDRAM, `ICGC` Intel GPU, `ICGM` Intel GPU (IMON), `ICMC` Camera, `ICSC` CPU VCCSA, `IHCC` SSD 3.3V, `IHNC` SSD NAND, `IKBC` Keyboard Backlight, `ILDC` Display, `IM0C` 1.2V (CPU & Memory), `IM1C` 1.8V Memory, `IMCC` 1.2V CPU, `IO3R` 3.3V Other, `IO5R` 5V Other, `IS1C` 1.0V Southbridge IO, `ISCC` Platform Controller Hub PC, `IT3C` Keyboard/Trackpad, `ITAR` Trackpad Actuator, `IULC` Left Thunderbolt, `IURC` Right Thunderbolt, `PCAC` CPU Core, `PCAM` CPU Core (IMON), `PCEC` CPU VccEDRAM, `PCGC` Intel GPU, `PCGM` Intel GPU (IMON), `PCSC` CPU VCCSA, `PHCC` SSD 3.3V S5, `PHNC` NAND 2.7V S4, `PM0C` Memory 1.2V S3, `PM1C` Memory 1.8V, `PMCC` CPU/Memory 1.2V, `PO3R` 3.3V S4, `PO5R` 5V S4, `PS1C` Southbridge IO 1.0V, `PTAR` Trackpad Actuator, `VSCC` Southbridge VCC.

The rails that do read are the calibrated `IC0R`, `ID0R`, `IPBR` and their raw lowercase twins (`ID0r`, `IPBr`, and `IO3r`, `IO5r`, `IM0c`, `IM1c`, `ICEc`: small counts near the noise floor, uncalibrated).

No key followed the keyboard backlight (off, middle, full), the camera (Photo Booth on for a minute), or the speakers; on this model the keyboard backlight and camera are probably the T1's.

## Changed, meaning unknown

Several raw ADC channels follow load closely (`ADC0`, `ADC3`, `ADCc`, `ADCl`, `ADCm`: r 0.97-0.98 with DC in; `ADC4` inversely), and `ADC5` falls as the CPU heats (r -0.94), as a thermistor's count would. Which sensor each one feeds is open.

What moved them, as far as the tests show. "dumps" means it differed between full dumps, not within a recording.

| Key | Type | Range | Moved in | Follows | Published as |
|---|---|---|---|---|---|
| `AC-h` | `ui8` | 239..255 | run2, run3, run4, batt, hands+dumps |  |  |
| `AC-l` | `ui8` | 225..226 | hands+dumps |  |  |
| `AC-p` | `ui8` | 0..5 | run3, run4+dumps |  |  |
| `AC-s` | `ui16` | 0..5 | run2, run4+dumps |  |  |
| `AC-t` | `ui16` | 8..19 | run2, run3, run4+dumps |  |  |
| `ADC0` | `ui16` | 38..1422 | idle, hands, hot+dumps | gpu+0.97 sys+0.97 cpu+0.92 |  |
| `ADC1` | `ui16` | 2910..2918 | idle, hands, hot+dumps |  |  |
| `ADC2` | `ui16` | 16..21 | idle, hands, hot+dumps |  |  |
| `ADC3` | `ui16` | 34..754 | idle, hands, hot+dumps | gpu+0.97 sys+0.96 cpu+0.92 |  |
| `ADC4` | `ui16` | 3541..3598 | idle, hands, hot+dumps | gpu-0.95 sys-0.95 cpu-0.89 |  |
| `ADC5` | `ui16` | 1608..1718 | idle, hands, hot+dumps | cpu_temp-0.94 |  |
| `ADC6` | `ui16` | 10..14 | idle, hands, hot+dumps |  |  |
| `ADC7` | `ui16` | 5..9 | idle, hands, hot+dumps |  |  |
| `ADC8` | `ui16` | 9..14 | idle, hands, hot+dumps |  |  |
| `ADC9` | `ui16` | 1..9 | idle, hands, hot+dumps | gpu+0.85 sys+0.82 |  |
| `ADCa` | `ui16` | 4..9 | idle, hands, hot+dumps |  |  |
| `ADCb` | `ui16` | 4..8 | idle, hands, hot+dumps |  |  |
| `ADCc` | `ui16` | 24..716 | idle, hands, hot+dumps | gpu+0.97 sys+0.97 cpu+0.91 |  |
| `ADCd` | `ui16` | 11..16 | idle, hands, hot+dumps |  |  |
| `ADCe` | `ui16` | 0..1 | hot |  |  |
| `ADCf` | `ui16` | 5..10 | idle, hands, hot+dumps |  |  |
| `ADCg` | `ui16` | 12..19 | idle, hands, hot+dumps |  |  |
| `ADCh` | `ui16` | 0..4 | idle, hands, hot+dumps |  |  |
| `ADCi` | `ui16` | 5..16 | idle, hands, hot+dumps |  |  |
| `ADCj` | `ui16` | 1..12 | idle, hands, hot+dumps |  |  |
| `ADCk` | `ui16` | 802..1454 | idle, hands, hot+dumps | cpu+0.87 |  |
| `ADCl` | `ui16` | 0..1408 | idle, hands, hot+dumps | gpu+0.98 sys+0.96 cpu+0.83 |  |
| `ADCm` | `ui16` | 4..764 | idle, hands, hot+dumps | gpu+0.98 sys+0.95 cpu+0.83 |  |
| `ADCn` | `ui16` | 5..9 | idle, hands, hot+dumps |  |  |
| `B0FG` | `hex_` |  | +dumps |  |  |
| `B0OS` | `hex_` |  | +dumps |  | Battery Extended Operation Status (kBExtendedOperationStatusCmd) (VirtualSMC) |
| `B0RI` | `ui16` | 0..3667 | hands+dumps |  |  |
| `B0St` | `hex_` |  | +dumps |  | Battery Status (VirtualSMC) |
| `B0TF` | `ui16` | 0..65535 | batt, idle, hands+dumps | dc_in-0.83 | Battery Average Time to Full (VirtualSMC) |
| `BBIF` | `ui8` | 0..74 | run2, run4, batt |  |  |
| `BDD1` | `ui8` | 13..26 | run2, batt, idle, hands+dumps |  |  |
| `BDD2` | `ui8` | 12..26 | run2, batt, idle, hands+dumps |  |  |
| `BDD3` | `ui8` | 12..26 | run2, batt, idle, hands+dumps |  |  |
| `BFWC` | `ui16` | 8723..8979 | +dumps |  |  |
| `BIMX` | `ui16` | 4394..6659 | ts1, run2, run3, run4, batt, idle, hands, hot+dumps |  |  |
| `BL0A` | `hex_` |  | +dumps |  |  |
| `BL0B` | `hex_` |  | +dumps |  |  |
| `BLTO` | `ui32` | 3.76179e+07..3.92987e+09 | +dumps |  |  |
| `BQD1` | `ui16` | 3616..4000 | +dumps |  | Battery Cell 1 Depth of Discharge (kDOD0) (VirtualSMC) |
| `BQD2` | `ui16` | 3648..4072 | ts1+dumps |  | Battery Cell 2 Depth of Discharge (kDOD1) (VirtualSMC) |
| `BQD3` | `ui16` | 3640..4032 | ts1+dumps |  | Battery Cell 3 Depth of Discharge (kDOD2) (VirtualSMC) |
| `BROS` | `ui16` | 0..150 | run2, run4, batt |  |  |
| `BRSC` | `ui16` | 82..100 | run2, batt, idle, hands+dumps |  | Battery State of Charge (VirtualSMC) |
| `BRTH` | `si8` | 1..5 | run2, run4, batt |  |  |
| `BRTM` | `si8` | -1..5 | run2, run4, batt |  |  |
| `BRTP` | `ui16` | 0..1 | run2, run4 |  |  |
| `BSIn` | `hex_` |  | +dumps |  |  |
| `BTIL` | `ui16` | 472..3456 | run2, run4, batt+dumps | dc_in-0.83 |  |
| `BTTI` | `ui8` | 1..2 | run2+dumps |  |  |
| `BTVI` | `ui8` | 0..3 | run2, batt+dumps | dc_in+0.82 |  |
| `BTVS` | `fp1f` | 0.743408..0.769196 | batt+dumps | dc_in+0.82 |  |
| `Bvt1` | `ui32` | 3.76179e+07..3.92987e+09 | +dumps |  |  |
| `CH0B` | `hex_` |  | +dumps |  |  |
| `CHBV` | `ui16` | 12712..12720 | hands+dumps |  | Battery Charging Voltage (kChargingVoltage, mV) (VirtualSMC) |
| `CHGC` | `ui16` | 7170..55434 | batt, hands+dumps |  |  |
| `CHGI` | `ui16` | 0..768 | batt, idle, hands+dumps | dc_in+0.84 |  |
| `CHGV` | `ui16` | 12712..12720 | hands+dumps |  |  |
| `CHII` | `ui16` | 0..1452 | batt |  |  |
| `CLKT` | `ui32` | 34741..38570 | idle, hands, hot+dumps |  |  |
| `D1JD` | `{jst` |  | +dumps |  |  |
| `D2JA` | `ui32` | 7500..15000 | hands |  |  |
| `D2JD` | `{jst` |  | +dumps |  |  |
| `D3Cd` | `hex_` |  | +dumps |  |  |
| `D3JA` | `ui32` | 7500..15000 | hands |  |  |
| `D3JD` | `{jst` |  | +dumps |  |  |
| `DM0S` | `ui8` | 1..2 | hands+dumps |  |  |
| `DM0h` | `ui8` | 1..235 | idle, hands, hot+dumps |  |  |
| `DUTC` | `flag` |  | +dumps |  |  |
| `ENV0` | `ui8` | 2..3 | hands+dumps |  |  |
| `F0VT` | `sp78` | 0..39.5469 | hot+dumps | cpu_temp+0.87 |  |
| `FOFC` | `ui32` | 31..31 | +dumps |  |  |
| `FPDc` | `fp79` | 0..34.1797 | hands, hot+dumps | cpu_temp+0.82 |  |
| `FRmp` | `ui16` | 0..1 | hot+dumps |  |  |
| `FSDc` | `ui16` | 0..65280 | idle, hands, hot+dumps |  |  |
| `HDBS` | `ui8` | 0..1 | hands+dumps |  |  |
| `HDSW` | `hex_` |  | +dumps |  |  |
| `IBSC` | `flt` | 0.0172811..6.44719 | ts1, run2, run3, run4, batt, idle, hands, hot+dumps | cpu+0.98 bright+0.94 sys+0.92 batt_i-0.80 |  |
| `ICEc` | `ui16` | 4..9 | ts1, run2, run3, run4, batt, idle, hands, hot+dumps |  |  |
| `IM0c` | `ui16` | 1..9 | ts1, run2, run3, run4, batt, idle, hands, hot+dumps | gpu+0.84 |  |
| `IM1c` | `ui16` | 4..18 | ts1, run2, run3, run4, batt, idle, hands, hot+dumps |  |  |
| `IO3r` | `ui16` | 9..14 | ts1, run2, run3, run4, batt, idle, hands, hot+dumps |  |  |
| `IO5r` | `ui16` | 5..9 | ts1, run2, run3, run4, batt, idle, hands, hot+dumps |  |  |
| `KINC` | `ui16` | 65..65 | +dumps |  |  |
| `LC2D` | `ui16` | 31313..37991 | idle, hands, hot+dumps |  |  |
| `LC2E` | `ui16` | 31313..37991 | idle, hands, hot+dumps |  |  |
| `LCCN` | `ui8` | 10..251 | idle, hands, hot+dumps |  |  |
| `LCCQ` | `ui8` | 1..253 | idle, hands, hot+dumps |  |  |
| `LCKN` | `ui8` | 0..255 | idle, hands, hot+dumps |  |  |
| `LCSA` | `ui8` | 3..253 | idle, hands, hot+dumps |  |  |
| `LCTN` | `ui8` | 0..255 | idle, hands, hot+dumps |  |  |
| `LCTQ` | `ui8` | 0..255 | idle, hands, hot+dumps |  |  |
| `LPMC` | `ui32` | 1.05029e+07..1.05029e+07 | +dumps |  |  |
| `MSAc` | `fp88` | 0..6 | hot+dumps |  |  |
| `MSAg` | `fp88` | 0..1 | hot |  |  |
| `MSAj` | `fp88` | 0..4 | hot |  |  |
| `MSBP` | `ui16` | 163..163 | +dumps |  |  |
| `MSBc` | `ui16` | 0..484 | hands+dumps |  |  |
| `MSBp` | `ui16` | 163..163 | +dumps |  |  |
| `MSC0` | `ui32` | 9.81186e+06..9.81191e+06 | hands+dumps |  |  |
| `MSLC` | `ui8` | 0..6 | hot+dumps |  |  |
| `MSLF` | `ui8` | 0..1 | hot |  |  |
| `MSLG` | `ui8` | 0..1 | hot |  |  |
| `MSMN` | `ui8` | 18..19 | hands+dumps |  |  |
| `MSQM` | `ui8` | 1..4 | hands |  |  |
| `MSQW` | `ui16` | 124..155 | hands+dumps |  |  |
| `MSSS` | `{mss` |  | +dumps |  |  |
| `MSTj` | `ui8` | 0..1 | hot |  |  |
| `MSX0` | `ui16` | 22..16446 | hands |  |  |
| `MSX9` | `ui8` | 0..64 | hands |  |  |
| `MSac` | `ui8` | 0..6 | hot+dumps |  |  |
| `MSag` | `ui8` | 0..1 | hot |  |  |
| `MSaj` | `ui8` | 0..1 | hot |  |  |
| `MSt0` | `flt` | 0..19.8065 | hot+dumps |  |  |
| `MT0c` | `flt` | 0..6 | hot+dumps |  |  |
| `MT0g` | `flt` | 0..1 | hot |  |  |
| `MT0t` | `flt` | 0..1 | hot+dumps |  |  |
| `OSWD` | `ui16` | 0..30 | idle, hands, hot+dumps |  | Operating System Watchdog Reboot timer (VirtualSMC) |
| `PZ0F` | `flt` | 2.191..41.1156 | ts1, run2, run3, run4, batt, idle, hands, hot+dumps | sys+0.98 gpu+0.98 cpu+0.92 cpu_temp+0.81 | Zone 0 Filtered Power (Apple libSMC) |
| `PZ0T` | `flt` | 0..19.8612 | hot+dumps |  | Zone 0 Abstract Throttle (Apple libSMC) |
| `PZ1E` | `flt` | 9.29..9.29003 | hands+dumps |  | Zone 1 Target Power (Apple libSMC) |
| `PZ1F` | `flt` | 0.124542..2.81318 | ts1, run2, run3, run4, batt, idle, hands, hot+dumps | batt_i-0.80 | Zone 1 Filtered Power (Apple libSMC) |
| `PZ2E` | `flt` | 59.2893..59.29 | hands+dumps |  | Zone 2 Target Power (Apple libSMC) |
| `PZ2F` | `flt` | 0.0177116..55.6512 | ts1, run2, run3, run4, batt, idle, hands, hot+dumps | gpu-0.89 sys-0.85 bright+0.81 | Zone 2 Filtered Power (Apple libSMC) |
| `PZ2G` | `flt` | 0.0172811..6.44719 | ts1, run2, run3, run4, batt, idle, hands, hot+dumps | cpu+0.98 bright+0.94 sys+0.91 | Zone 2 average power (Watts) (Apple libSMC) |
| `QCHA` | `flt` | 0..0.416992 | hot+dumps |  |  |
| `QCHE` | `flt` | 0..0.255435 | hot+dumps |  |  |
| `QCHa` | `si8` | -1..7 | hot+dumps |  |  |
| `QCLA` | `flt` | 0..1 | hot+dumps | cpu_temp+0.91 |  |
| `QCLE` | `flt` | 0..0.532245 | hot+dumps | cpu_temp+0.85 |  |
| `QCLV` | `ui8` | 0..101 | hot+dumps | cpu_temp+0.91 |  |
| `QCLa` | `si8` | -1..2 | hot+dumps | cpu_temp+0.90 |  |
| `QCLv` | `flt` | 0..0.404802 | hot+dumps | cpu_temp+0.91 |  |
| `QILE` | `flt` | 0..0.532245 | hot+dumps | cpu_temp+0.85 |  |
| `QILV` | `ui8` | 0..27 | hot+dumps | cpu_temp+0.85 |  |
| `QILv` | `flt` | 0..0.106449 | hot+dumps | cpu_temp+0.85 |  |
| `SAPN` | `ui8` | 0..1 | hands, hot+dumps |  |  |
| `SBFV` | `hex_` |  | +dumps |  |  |
| `TA0V` | `sp78` | 15.3867..16.8828 | therm, idle, hands, hot+dumps |  | Ambient virtual temp (DegC) (Apple libSMC) |
| `TCTD` | `sp78` | -127..1.375 | therm, idle, hands, hot+dumps |  | CPU PECI die temp Trend (DegC) (Apple libSMC) |
| `TH0B` | `sp78` | -127..31.75 | therm, idle, hands, hot+dumps |  | NAND Proximity 1 (iStat) |
| `TH0C` | `sp78` | -127..32.375 | therm, idle, hands, hot+dumps | cpu_temp+0.88 | NAND Proximity 2 (iStat) |
| `TH0F` | `sp78` | -55.9805..-10 | therm, idle, hands, hot+dumps |  | Drive OOBv3 relative filtered temp Max (DegC) (Apple libSMC) |
| `TH0R` | `sp78` | -127..-47.75 | therm, idle, hands, hot+dumps |  | Drive 0 OOBv3 relative cooked temp Max (DegC) (Apple libSMC) |
| `TH0a` | `sp78` | -127..32.25 | therm, idle, hands, hot+dumps |  | Drive 0 OOBv3 absolute raw temp A (DegC) (Apple libSMC) |
| `TH0b` | `sp78` | -127..31.75 | therm, idle, hands, hot+dumps |  | Drive 0 OOBv3 absolute raw temp B (DegC) (Apple libSMC) |
| `TH0c` | `sp78` | -127..32.375 | therm, idle, hands, hot+dumps | cpu_temp+0.88 | Drive 0 OOBv3 absolute raw temp C (DegC) (Apple libSMC) |
| `VCSC` | `flt` | 0.00479779..0.00497088 | ts1, run2, run3, run4, batt, idle, hands, hot+dumps |  | CPU VCCSA (iStat) |
| `WOr0` | `si8` | -1..2 | hot+dumps | cpu_temp+0.86 |  |
| `WPo0` | `si8` | -1..0 | hot+dumps | gpu+0.84 sys+0.81 |  |

Recordings: `ts1`, `run2`-`run4` CPU steps and adapter changes; `therm` CPU/GPU thermal run; `batt` discharge, brightness/disk sweep, charging; `idle` four minutes idle; `hands` USB, audio, backlights, camera, heat pack, lid and sleep; `hot` CPU+GPU until the fans and limits engaged. Strings (`ch8*`) that changed are left out: adapter strings and rotating test patterns (`MSXK`, `MSXk`, `SECN`).
