// Package keys is the table of SMC keys the exporter serves, with why we
// believe each one means what we say. A key goes in only with at least one
// source and one check; the README's key section is generated from here
// (go test ./pkg/keys -update).
package keys

import (
	"fmt"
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
var All = []Key{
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
func Markdown() string {
	var b strings.Builder
	b.WriteString("| Key | Type | Means | Series |\n|---|---|---|---|\n")
	for _, k := range All {
		fmt.Fprintf(&b, "| `%s` | `%s` | %s | `%s` |\n", k.Name, k.Type, k.Means, Series(k))
	}
	for _, k := range All {
		fmt.Fprintf(&b, "\n### `%s`: %s\n\nPublished:\n\n", k.Name, k.Means)
		for _, s := range k.Sources {
			fmt.Fprintf(&b, "- %s: %q\n", s.Where, s.Says)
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
