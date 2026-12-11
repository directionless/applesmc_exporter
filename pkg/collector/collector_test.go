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
	r := fakeReader{"PDTR": 31.11, "PSTR": 26.79, "VD0R": 19.124, "ID0R": 1.418, "PC0R": 15.18}
	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(New(r, keys.All, quiet))
	want := header + `
applesmc_dc_in_amps{key="ID0R"} 1.418
applesmc_dc_in_volts{key="VD0R"} 19.124
applesmc_power_watts{key="PC0R",measure="cpu_input"} 15.18
applesmc_power_watts{key="PDTR",measure="dc_in"} 31.11
applesmc_power_watts{key="PSTR",measure="system"} 26.79
applesmc_scrape_success 1
`
	names := []string{"applesmc_dc_in_amps", "applesmc_dc_in_volts", "applesmc_power_watts", "applesmc_scrape_success"}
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
