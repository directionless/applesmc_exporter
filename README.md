# applesmc_exporter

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
