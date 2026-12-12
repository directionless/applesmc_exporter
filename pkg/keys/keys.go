// Package keys is the table of SMC keys the exporter serves, with why we
// believe each one means what we say. A key goes in only with a published
// source and a check, or, if nobody has published it, checks on more than
// one machine; the README's key section is generated from here
// (go test ./pkg/keys -update).
package keys

import (
	"fmt"
	"slices"
	"strings"
)

// Label is one Prometheus label on a key's series.
type Label struct{ Name, Value string }

// Source is a published description of a key: where, and what it says.
type Source struct{ Where, Says string }

// Key is one SMC key and the series it becomes.
type Key struct {
	Name   string  // four-character SMC key
	Type   string  // SMC type, as key_at_index_type gives it
	Scale  float64 // multiplies the decoded value into the metric's unit (mA → A: 0.001); 0 means 1
	Means  string  // what it measures, in a few words
	Metric string  // Prometheus metric name
	Help   string  // the metric's help text; the same for every row sharing Metric
	Labels []Label // key=<Name> first; the same names for every row sharing Metric

	Sources   []Source // published descriptions
	Checks    []string // what was measured, where, when
	Unchecked []string // what hasn't been checked yet
}

const (
	istat     = "iStat's sensor list for MacBookPro14,3 (acidanthera/VirtualSMC, Docs/iStat.txt)"
	smcKeys   = "acidanthera/VirtualSMC, Docs/SMCKeys.txt"
	sensorKey = "acidanthera/VirtualSMC, Docs/SMCSensorKeys.txt"
	stats     = "Stats app (exelban/stats, Modules/Sensors/values.swift), as a %s sensor"

	powerHelp = "Power reported by the Apple SMC, in watts. measure says which power."
	dcInCheck = "2026-12-09, macbook1-3: VD0R × ID0R matches PDTR (macbook1: 19.124 V × 1.418 A = 27.1 W against PDTR 27.03 W; 19.172 V × 1.472 A = 28.2 W against 28.29 W)"
)

// All is every key the exporter serves, in the order it serves them.
var All = append([]Key{
	{
		Name: "PDTR", Type: "flt", Means: "power in from the charger (DC in)",
		Metric: "applesmc_power_watts", Help: powerHelp,
		Labels: []Label{{"key", "PDTR"}, {"measure", "dc_in"}},
		Sources: []Source{
			{istat, "DC In"},
			{smcKeys, "DC-In total power in Watts"},
			{sensorKey, "DC In rail power (ID0R * VD0R) (Watts)"},
			{fmt.Sprintf(stats, "power"), "DC In"},
		},
		Checks: []string{
			"2026-12-09, macbook1-3: type flt (little-endian float32)",
			dcInCheck,
			"2026-12-11, macbook1-4 (13,3, 14,3, 11,5), 5 minutes unplugged: 0 on battery on all four, back to 22-30 W on the charger",
		},
		Unchecked: []string{
			"Accuracy against a USB-C power meter.",
		},
	},
	{
		Name: "PSTR", Type: "sp87", Means: "total power the system draws",
		Metric: "applesmc_power_watts", Help: powerHelp,
		Labels: []Label{{"key", "PSTR"}, {"measure", "system"}},
		Sources: []Source{
			{istat, "System Total"},
			{smcKeys, "System Total Power Consumed (Delayed 1 Second) in watts"},
			{sensorKey, "System Total Power Consumed (Delayed 1 Second) (Watts)"},
			{fmt.Sprintf(stats, "power"), "System Total"},
		},
		Checks: []string{
			"2026-12-09, macbook1-3: type sp87 (big-endian signed, 7 integer and 8 fraction bits: int16 / 128)",
			"2026-12-09: on the charger it read below PDTR in the same sample (26.79 W against 31.11 W), as system draw would: DC in less battery charging and conversion losses",
			"2026-12-10, MacBookPro13,2 on macOS (sp78 there): on the charger with the battery idle it equals DC in (PD0R, that model's PDTR) one second later (correlation 0.973 at a 1 s lag, 0.92 at none), as \"Delayed 1 Second\" says",
			"2026-12-10, MacBookPro13,2: on battery it stays up while DC in drops to about 0, and matches the battery's discharge power (PPBR, and B0AV × B0AC within 1-2%)",
			"2026-12-11, macbook1-4: on the charger with the battery full, within 0.2 W of PDTR at every load step from 22 to 64 W",
			"2026-12-11, macbook1-4, 5 minutes unplugged: stays up on battery (22.5-27.6 W) and equals the battery's discharge, B0AV × B0AC (= power_supply's voltage × current), within 0.1 W on all four",
			"2026-12-11, MacBookPro13,2 charging from 86%: PSTR 10.2 W + the battery's charge power (B0AP, = B0AV × B0AC) 15.2 W = 97.7% of DC in (26.0 W): what the system draws, charging excluded",
		},
		Unchecked: []string{
			"Accuracy against a power meter.",
			"While charging on the hosts (checked on 13,2 only).",
		},
	},
	{
		Name: "VD0R", Type: "flt", Means: "voltage in from the charger",
		Metric: "applesmc_dc_in_volts", Help: "DC-in (charger) voltage reported by the Apple SMC, in volts.",
		Labels: []Label{{"key", "VD0R"}},
		Sources: []Source{
			{istat, "DC In"},
			{fmt.Sprintf(stats, "voltage"), "DC In"},
		},
		Checks: []string{
			"2026-12-09, macbook1-3: type flt (little-endian float32)",
			dcInCheck,
			"2026-12-09, macbook1: 19.1 V, inside the charger port's USB-PD voltage range (D2VM-D2VX 18.7-21 V, D3VM-D3VX 19-21 V)",
			"2026-12-11, macbook1-4, 5 minutes unplugged: 0 on battery on all four (0.00007 V on the 11,5)",
		},
		Unchecked: []string{
			"Accuracy against a USB-C power meter.",
		},
	},
	{
		Name: "ID0R", Type: "flt", Means: "current in from the charger",
		Metric: "applesmc_dc_in_amps", Help: "DC-in (charger) current reported by the Apple SMC, in amps.",
		Labels: []Label{{"key", "ID0R"}},
		Sources: []Source{
			{istat, "DC In"},
			{sensorKey, "DC In rail current. (Amps)"},
			{fmt.Sprintf(stats, "current"), "DC In"},
		},
		Checks: []string{
			"2026-12-09, macbook1-3: type flt (little-endian float32)",
			dcInCheck,
			"2026-12-11, macbook1-4, 5 minutes unplugged: 0.0001-0.003 A on battery",
		},
		Unchecked: []string{
			"Accuracy against a USB-C power meter.",
		},
	},
	{
		Name: "PC0R", Type: "flt", Means: "power into the CPU package's regulators",
		Metric: "applesmc_power_watts", Help: powerHelp,
		Labels: []Label{{"key", "PC0R"}, {"measure", "cpu_input"}},
		Sources: []Source{
			{istat, "CPU Computing Highside"},
			{"iStat's sensor list for MacBookPro13,2 (acidanthera/VirtualSMC, Docs/iStat.txt)", "CPU Highside (PBUS)"},
		},
		Checks: []string{
			"2026-12-10, MacBookPro13,2 on macOS: = VP0R × IC0R (the 12.8 V internal bus × CPU current; median ratio 1.0000)",
			"2026-12-10, MacBookPro13,2: 1.15-1.25 × PCPT (package power, = powermetrics') at every CPU and GPU load step; the excess is regulator loss, which RAPL can't see",
			"2026-12-11, macbook1-4: type flt; 1.07-1.29 × the RAPL package power (intel-rapl:0) at every load step from 10 to 43 W; the ratio is highest at idle",
		},
		Unchecked: []string{
			"VP0R × IC0R on 14,3 (IC0R wasn't recorded there).",
			"Whether it covers the CPU package alone or other loads on the same regulators; GPU load wasn't tried on the hosts.",
		},
	},
	{
		Name: "ACIC", Type: "ui16", Scale: 0.001,
		Means:  "the charger input current limit (the SMC gives mA)",
		Metric: "applesmc_ac_input_limit_amps",
		Help:   "The current limit the Apple SMC sets on the charger input, in amps; 0 on battery.",
		Labels: []Label{{"key", "ACIC"}},
		Checks: []string{
			"2026-12-10, MacBookPro13,2 on macOS, the 87 W adapter in each port and the 45 W in two: about 96.8% of the adapter's offered current (D?IR at the port in use), capped at 2904 mA (45 W, 2.25 A offered: 2176 mA; 87 W, 4.3 A: 2904); 0 on battery",
			"2026-12-11, macbook1-3 (13,3, 14,3), each on an adapter offering 20 V 3 A: 2904 mA on the charger, 0 for the 5 minutes unplugged, 2904 again on it",
			"2026-12-11, macbook3 (14,3), its 140 W adapter: offered 3000 mA through one cable (2904 mA, as above) and 4700 mA through a 5 A cable, giving 4184 mA: below 96.8% of the offer, so the 14,3 caps it, as the 13,2 caps it at 2904",
			"2026-12-11, macbook4 (11,5, MagSafe 2, 85 W adapter): 4096 mA on the charger, 0 unplugged, 4096 again on it",
		},
		Unchecked: []string{
			"Whether the SMC holds DC in to it (see ACPW).",
		},
	},
	{
		Name: "ACPW", Type: "ui32", Scale: 0.001,
		Means:  "the charger input power limit (the SMC gives mW)",
		Metric: "applesmc_ac_input_limit_watts",
		Help:   "The power limit the Apple SMC sets on the charger input, in watts; 0 on battery.",
		Labels: []Label{{"key", "ACPW"}},
		Checks: []string{
			"2026-12-10, MacBookPro13,2 on macOS, the 87 W adapter in each port and the 45 W in two: ACIC × the port's lowest voltage (D?VM: 2904 mA × 19 V = 55176, 2176 × 19 = 41344), lower for a few seconds after plugging in (13794 = 2904 × 4.75 V, before the adapter went up from 5 V); 0 on battery",
			"2026-12-11, macbook1-3: 55176 mW (= 2904 mA × 19 V) on the charger, 0 for the 5 minutes unplugged, 55176 again on it (macbook1 read 13794 mW for a moment first, as on the 13,2)",
			"2026-12-11, macbook3: 79496 mW (= 4184 mA × 19 V) once its 140 W adapter was on a 5 A cable, up from 55176 on a 3 A one",
			"2026-12-11, macbook4 (11,5): 85000 mW on its 85 W adapter, 0 unplugged, 85000 again on it",
			"2026-12-11, macbook1 (13,3), 5 minutes with all CPUs busy: DC in held at 53-54 W (median 53.6, 97% of 55.2) while the die cooled from 97.4 to 93.5 °C with the fans below their maximum and MSTc at 0: held back by power, not heat, and the only limit near it is ACPW",
		},
		Unchecked: []string{
			"That ACPW is what held macbook1: the test is a 5 A cable, as on macbook3, and DC in rising past 55 W.",
			"Why macbook3 drew 56.9 W against 55.2 W on its 3 A cable (2026-12-11, at 100 °C, held by heat): either the hold isn't exact or DC in and ACPW are measured differently.",
		},
	},
	{
		Name: "AC-W", Type: "si8",
		Means:  "the USB-C port the charger is in (-1 on battery)",
		Metric: "applesmc_ac_port",
		Help:   "The port the Apple SMC draws charger power through, numbered as the SMC does; -1 on battery.",
		Labels: []Label{{"key", "AC-W"}},
		Sources: []Source{
			{smcKeys, "AC adapter winner port"},
		},
		Checks: []string{
			"2026-12-10, MacBookPro13,2 on macOS: the charger moved through all four ports, and AC-W followed it (1 top left, 2 bottom left, 3 top right, 4 bottom right); with two adapters, the one offering more; -1 on battery",
			"2026-12-11, macbook1-3: the port whose adapter voltage (D?VR) is non-zero (3, 3 and 2); -1 for the 5 minutes unplugged, the same port again after",
			"2026-12-11, macbook4 (11,5, MagSafe 2): no AC-W key, so no series there",
		},
		Unchecked: []string{
			"Moving the charger between ports on the hosts while recording (macbook1 was dumped in two ports, 2026-12-09, but AC-W wasn't compared).",
		},
	},
	{
		Name: "MSLD", Type: "ui8",
		Means:  "the lid is closed (1) or open (0)",
		Metric: "applesmc_lid_closed",
		Help:   "1 if the Apple SMC's lid switch reads closed, 0 if open.",
		Labels: []Label{{"key", "MSLD"}},
		Checks: []string{
			"2026-12-11, MacBookPro13,2 on macOS: 0 with the lid open, 1 from closing it until it slept, 0 when it was opened again",
			"2026-12-11, macbook1-4 (13,3, 14,3, 11,5): 1 on all four, lids closed",
			"2026-12-11, macbook3 (14,3) and macbook4 (11,5): 0 with the lid opened",
		},
		Unchecked: []string{
			"Closing and opening the lid while recording on the hosts (only a dump each way so far), and opening the lid on macbook1 and macbook2.",
		},
	},
	{
		Name: "LDSD", Type: "ui8",
		Means:  "the built-in display's state (3 on, 0 off)",
		Metric: "applesmc_display_state",
		Help:   "The built-in display's state as the Apple SMC reports it: 3 on, 0 off; no other value has been seen.",
		Labels: []Label{{"key", "LDSD"}},
		Checks: []string{
			"2026-12-11, MacBookPro13,2 on macOS: 3 with the display on, 0 from closing the lid until it slept, 3 when it was opened again",
			"2026-12-11, macbook1-3 (13,3, 14,3): 0 with the lids closed",
			"2026-12-11, macbook3 (14,3): 3 with the lid opened",
			"2026-12-11, macbook4 (11,5): no LDSD key, so no series there",
		},
		Unchecked: []string{
			"Whether Linux blanking the console with the lid open (bl_power, DPMS) moves it.",
		},
	},
	{
		Name: "MSTc", Type: "ui8",
		Means:  "how hard the SMC is limiting the CPU for heat (0 not at all)",
		Metric: "applesmc_cpu_limit_level",
		Help:   "How hard the Apple SMC is limiting the CPU, for heat: 0 not at all, higher harder. The scale differs by model (0-31 seen on a 14,3, 0-29 on an 11,5, 0-6 on a 13,2).",
		Labels: []Label{{"key", "MSTc"}},
		Sources: []Source{
			{sensorKey, "CPU Plimit"},
		},
		Checks: []string{
			"2026-12-11, MacBookPro13,2 on macOS, CPU and GPU at full load: 0 for the first 56 s, then between 1 and 6 with the die at 93-95 °C, rising and falling, until the load stopped",
			"2026-12-11, macbook1-4: 0 in every dump (idle), and on macbook4 (11,5) once with the die at 97 °C",
			"2026-12-11, macbook3 (14,3), all 8 CPUs busy for 5 minutes: 0 through 40 s at 100.9 °C with the fans at full speed and Linux counting 100-300 thermal-throttle events a second; then 0 to 31 in 25 s, held at 31 until the load stopped, 0 by the first sample after. At 31 the CPU dropped to about 40 W for a second every few seconds, the die eased to 98 °C, and Linux's throttle counts all but stopped: the SMC had taken over",
			"2026-12-11, macbook4 (11,5), the same run: 0 until about 25 s after the die reached 100 °C with the fans at their maximum (6158 rpm), then 0 to 29 in about 20 s, held at 29 until the load stopped, 0 within 15 s after. At 29 the CPU fell to 800 MHz for stretches; Linux's throttle counts kept climbing throughout, about 400 a second",
			"2026-12-11, macbook1 (13,3), the same run: 0 throughout; it never reached its thermal limit (the die peaked at 97.4 °C and cooled to 93.5 °C with the fans below their maximum), held back by power instead (see ACPW)",
		},
		Unchecked: []string{
			"What each level does; the scale differs by model.",
			"The 13,3 at its thermal limit: on a 3 A cable it never got there.",
			"How the SMC limits the CPU: the RAPL power limits (PL1 100 W, PL2 125 W) didn't change.",
		},
	},
}, chargerOffers()...)

// chargerOffers is D1VR-D4VR, then D1IR-D4IR: what the charger on each
// USB-C port offers, one series per port, with the same evidence for all
// four.
func chargerOffers() []Key {
	checks := []string{
		"2026-12-10, MacBookPro13,2 on macOS, four adapters, one and two at a time, in each port: each port reads its attached adapter's USB-PD offer, in use or not (20 V, with 2.25 A from the 45 W adapter, 3 A from the 61 W, 4.3 A from the 87 W, 4.7 A from the 140 W); 5 V 3 A for a moment after attaching; 0 with no adapter",
		"2026-12-11, MacBookPro13,2: a USB stick in three ports and a bus-powered USB-C display left every port's offer unchanged: a device the Mac powers doesn't set it",
		"2026-12-11, macbook1-3 (13,3, 14,3): 20 V 3 A at the port in use (AC-W), 0 at the other three; all 0 for the 5 minutes unplugged, back after",
		"2026-12-11, macbook3 (14,3): its 140 W adapter offered 3000 mA through one cable and 4700 mA through a 5 A cable: the offer is what the adapter and the cable together allow",
		"2026-12-11, macbook4 (11,5, MagSafe 2): no such keys, so no series there",
	}
	unchecked := []string{
		"Two adapters at once on the hosts.",
		"Which physical port each number is on the 15\" models (on the 13,2: 1 top left, 2 bottom left, 3 top right, 4 bottom right).",
	}
	var ks []Key
	for _, q := range []struct{ suffix, what, unit, smcUnit, says, metric string }{
		{"VR", "voltage", "volts", "mV", "AC port voltage (in mV)", "applesmc_charger_offer_volts"},
		{"IR", "current", "amps", "mA", "AC port current (in mA)", "applesmc_charger_offer_amps"},
	} {
		for port := 1; port <= 4; port++ {
			name := fmt.Sprintf("D%d%s", port, q.suffix)
			ks = append(ks, Key{
				Name: name, Type: "ui16", Scale: 0.001,
				Means:  fmt.Sprintf("the %s the charger on a USB-C port offers (the SMC gives %s)", q.what, q.smcUnit),
				Metric: q.metric,
				Help: fmt.Sprintf("The %s the charger on each USB-C port offers, as the Apple SMC reports it, in %s: "+
					"its USB-PD offer through that cable, not a measurement; 0 with no charger. port is numbered as applesmc_ac_port.", q.what, q.unit),
				Labels: []Label{{"key", name}, {"port", fmt.Sprint(port)}},
				Sources: []Source{
					{smcKeys + ", for D2" + q.suffix + "-D4" + q.suffix + " (D1" + q.suffix + " isn't listed)", q.says},
				},
				Checks:    checks,
				Unchecked: unchecked,
			})
		}
	}
	return ks
}

// LabelNames returns k's label names, in order.
func LabelNames(k Key) []string {
	names := make([]string, len(k.Labels))
	for i, l := range k.Labels {
		names[i] = l.Name
	}
	return names
}

// Series is k's series as it appears in /metrics, labels included.
func Series(k Key) string {
	ls := make([]string, len(k.Labels))
	for i, l := range k.Labels {
		ls[i] = fmt.Sprintf("%s=%q", l.Name, l.Value)
	}
	return k.Metric + "{" + strings.Join(ls, ",") + "}"
}

// Markdown is the README's key section: a table, then each key's evidence.
func Markdown() string { return keySection(All) }

// keySection is Markdown for ks. Consecutive keys with the same meaning and
// evidence (one per USB-C port, say) share one section.
func keySection(ks []Key) string {
	var b strings.Builder
	b.WriteString("| Key | Type | Means | Series |\n|---|---|---|---|\n")
	for _, k := range ks {
		fmt.Fprintf(&b, "| `%s` | `%s` | %s | `%s` |\n", k.Name, k.Type, k.Means, Series(k))
	}
	for i := 0; i < len(ks); {
		k := ks[i]
		names := []string{"`" + k.Name + "`"}
		j := i + 1
		for ; j < len(ks) && sameEvidence(k, ks[j]); j++ {
			names = append(names, "`"+ks[j].Name+"`")
		}
		i = j
		fmt.Fprintf(&b, "\n### %s: %s\n\n", strings.Join(names, ", "), k.Means)
		if len(k.Sources) == 0 {
			b.WriteString("Published: nothing found; the checks below are the only evidence.\n")
		} else {
			b.WriteString("Published:\n\n")
			for _, s := range k.Sources {
				fmt.Fprintf(&b, "- %s: %q\n", s.Where, s.Says)
			}
		}
		b.WriteString("\nChecked:\n\n")
		for _, c := range k.Checks {
			fmt.Fprintf(&b, "- %s\n", c)
		}
		if len(k.Unchecked) > 0 {
			b.WriteString("\nNot yet checked:\n\n")
			for _, u := range k.Unchecked {
				fmt.Fprintf(&b, "- %s\n", u)
			}
		}
	}
	return b.String()
}

func sameEvidence(a, b Key) bool {
	return a.Means == b.Means && slices.Equal(a.Sources, b.Sources) &&
		slices.Equal(a.Checks, b.Checks) && slices.Equal(a.Unchecked, b.Unchecked)
}
