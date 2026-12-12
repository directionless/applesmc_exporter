package collector

import (
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/directionless/applesmc_exporter/pkg/keys"
)

type fakeReader map[string]float64

func (f fakeReader) Read(key, _ string) (float64, error) {
	v, ok := f[key]
	if !ok {
		return 0, errors.New("unreadable")
	}
	return v, nil
}

var quiet = slog.New(slog.DiscardHandler)

const header = `
# HELP applesmc_dc_in_amps DC-in (charger) current reported by the Apple SMC, in amps.
# TYPE applesmc_dc_in_amps gauge
# HELP applesmc_dc_in_volts DC-in (charger) voltage reported by the Apple SMC, in volts.
# TYPE applesmc_dc_in_volts gauge
# HELP applesmc_power_watts Power reported by the Apple SMC, in watts. measure says which power.
# TYPE applesmc_power_watts gauge
# HELP applesmc_scrape_success 1 if every key in the table was read this scrape, else 0.
# TYPE applesmc_scrape_success gauge
`

func TestCollectAll(t *testing.T) {
	r := fakeReader{
		"PDTR": 31.11, "PSTR": 26.79, "VD0R": 19.124, "ID0R": 1.418, "PC0R": 15.18,
		"ACIC": 2904, "ACPW": 55176, "AC-W": 3, "MSLD": 1, "LDSD": 0, "MSTc": 0,
		"D1VR": 0, "D2VR": 0, "D3VR": 20000, "D4VR": 0, "D1IR": 0, "D2IR": 0, "D3IR": 3000, "D4IR": 0,
	}
	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(New(r, keys.All, quiet))
	want := header + `
# HELP applesmc_ac_input_limit_amps The current limit the Apple SMC sets on the charger input, in amps; 0 on battery.
# TYPE applesmc_ac_input_limit_amps gauge
applesmc_ac_input_limit_amps{key="ACIC"} 2.904
# HELP applesmc_ac_input_limit_watts The power limit the Apple SMC sets on the charger input, in watts; 0 on battery.
# TYPE applesmc_ac_input_limit_watts gauge
applesmc_ac_input_limit_watts{key="ACPW"} 55.176
# HELP applesmc_ac_port The port the Apple SMC draws charger power through, numbered as the SMC does; -1 on battery.
# TYPE applesmc_ac_port gauge
applesmc_ac_port{key="AC-W"} 3
# HELP applesmc_charger_offer_amps The current the charger on each USB-C port offers, as the Apple SMC reports it, in amps: its USB-PD offer through that cable, not a measurement; 0 with no charger. port is numbered as applesmc_ac_port.
# TYPE applesmc_charger_offer_amps gauge
applesmc_charger_offer_amps{key="D1IR",port="1"} 0
applesmc_charger_offer_amps{key="D2IR",port="2"} 0
applesmc_charger_offer_amps{key="D3IR",port="3"} 3
applesmc_charger_offer_amps{key="D4IR",port="4"} 0
# HELP applesmc_charger_offer_volts The voltage the charger on each USB-C port offers, as the Apple SMC reports it, in volts: its USB-PD offer through that cable, not a measurement; 0 with no charger. port is numbered as applesmc_ac_port.
# TYPE applesmc_charger_offer_volts gauge
applesmc_charger_offer_volts{key="D1VR",port="1"} 0
applesmc_charger_offer_volts{key="D2VR",port="2"} 0
applesmc_charger_offer_volts{key="D3VR",port="3"} 20
applesmc_charger_offer_volts{key="D4VR",port="4"} 0
# HELP applesmc_cpu_limit_level How hard the Apple SMC is limiting the CPU, for heat: 0 not at all, higher harder. The scale differs by model (0-31 seen on a 14,3, 0-29 on an 11,5, 0-6 on a 13,2).
# TYPE applesmc_cpu_limit_level gauge
applesmc_cpu_limit_level{key="MSTc"} 0
# HELP applesmc_display_state The built-in display's state as the Apple SMC reports it: 3 on, 0 off; no other value has been seen.
# TYPE applesmc_display_state gauge
applesmc_display_state{key="LDSD"} 0
# HELP applesmc_lid_closed 1 if the Apple SMC's lid switch reads closed, 0 if open.
# TYPE applesmc_lid_closed gauge
applesmc_lid_closed{key="MSLD"} 1
applesmc_dc_in_amps{key="ID0R"} 1.418
applesmc_dc_in_volts{key="VD0R"} 19.124
applesmc_power_watts{key="PC0R",measure="cpu_input"} 15.18
applesmc_power_watts{key="PDTR",measure="dc_in"} 31.11
applesmc_power_watts{key="PSTR",measure="system"} 26.79
applesmc_scrape_success 1
`
	names := []string{
		"applesmc_dc_in_amps", "applesmc_dc_in_volts", "applesmc_power_watts", "applesmc_scrape_success",
		"applesmc_ac_input_limit_amps", "applesmc_ac_input_limit_watts", "applesmc_ac_port",
		"applesmc_display_state", "applesmc_lid_closed", "applesmc_cpu_limit_level",
		"applesmc_charger_offer_volts", "applesmc_charger_offer_amps",
	}
	if err := testutil.GatherAndCompare(reg, strings.NewReader(want), names...); err != nil {
		t.Error(err)
	}
	if n, err := testutil.GatherAndCount(reg, "applesmc_scrape_duration_seconds"); err != nil || n != 1 {
		t.Errorf("scrape duration: %d series, %v", n, err)
	}
}

func TestCollectOmitsFailed(t *testing.T) {
	r := fakeReader{"PDTR": 0, "PSTR": 12.5, "VD0R": 0} // ID0R unreadable; PDTR really is 0 on battery
	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(New(r, keys.All, quiet))
	want := header + `
applesmc_dc_in_volts{key="VD0R"} 0
applesmc_power_watts{key="PDTR",measure="dc_in"} 0
applesmc_power_watts{key="PSTR",measure="system"} 12.5
applesmc_scrape_success 0
`
	names := []string{"applesmc_dc_in_amps", "applesmc_dc_in_volts", "applesmc_power_watts", "applesmc_scrape_success"}
	if err := testutil.GatherAndCompare(reg, strings.NewReader(want), names...); err != nil {
		t.Error(err)
	}
}

func TestCollectScales(t *testing.T) {
	ks := []keys.Key{{
		Name: "ACIC", Type: "ui16", Scale: 0.001,
		Metric: "applesmc_test_amps", Help: "test",
		Labels: []keys.Label{{Name: "key", Value: "ACIC"}},
	}}
	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(New(fakeReader{"ACIC": 2904}, ks, quiet))
	want := `
# HELP applesmc_test_amps test
# TYPE applesmc_test_amps gauge
applesmc_test_amps{key="ACIC"} 2.904
`
	if err := testutil.GatherAndCompare(reg, strings.NewReader(want), "applesmc_test_amps"); err != nil {
		t.Error(err)
	}
}
