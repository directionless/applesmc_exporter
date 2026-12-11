package keys

import (
	"errors"
	"flag"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/directionless/applesmc_exporter/pkg/smc"
)

var update = flag.Bool("update", false, "rewrite README.md's key section from the table")

func TestEveryKeyHasEvidence(t *testing.T) {
	for _, k := range All {
		if len(k.Sources) == 0 || len(k.Checks) == 0 {
			t.Errorf("%s: needs at least one source and one check, has %d and %d", k.Name, len(k.Sources), len(k.Checks))
		}
	}
}

func TestEveryTypeDecodes(t *testing.T) {
	for _, k := range All {
		if _, err := smc.Decode(k.Type, nil); errors.Is(err, smc.ErrUnknownType) {
			t.Errorf("%s: no decoder for type %q", k.Name, k.Type)
		}
	}
}

func TestLabelsConsistent(t *testing.T) {
	byMetric := map[string]Key{}
	for _, k := range All {
		if len(k.Labels) == 0 || k.Labels[0] != (Label{"key", k.Name}) {
			t.Errorf("%s: first label must be key=%q, got %v", k.Name, k.Name, k.Labels)
		}
		first, ok := byMetric[k.Metric]
		if !ok {
			byMetric[k.Metric] = k
			continue
		}
		if !slices.Equal(LabelNames(first), LabelNames(k)) || first.Help != k.Help {
			t.Errorf("%s and %s share %s but not its label names and help", first.Name, k.Name, k.Metric)
		}
	}
}

func TestMetricNames(t *testing.T) {
	var got []string
	for _, k := range All {
		got = append(got, Series(k))
	}
	// Agreed with the homelab dashboard: don't rename.
	want := []string{
		`applesmc_power_watts{key="PDTR",measure="dc_in"}`,
		`applesmc_power_watts{key="PSTR",measure="system"}`,
		`applesmc_dc_in_volts{key="VD0R"}`,
		`applesmc_dc_in_amps{key="ID0R"}`,
		`applesmc_power_watts{key="PC0R",measure="cpu_input"}`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("series:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

const begin, end = "<!-- keys:begin -->\n", "<!-- keys:end -->"

func TestREADMEUpToDate(t *testing.T) {
	const path = "../../README.md"
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	readme := string(b)
	before, rest, ok1 := strings.Cut(readme, begin)
	current, after, ok2 := strings.Cut(rest, end)
	if !ok1 || !ok2 {
		t.Fatalf("README.md lacks the %q and %q markers", begin, end)
	}
	want := Markdown()
	if current == want {
		return
	}
	if !*update {
		t.Fatal("README.md's key section is stale: go test ./pkg/keys -update")
	}
	if err := os.WriteFile(path, []byte(before+begin+want+end+after), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestMarkdownCoversEvidence(t *testing.T) {
	md := Markdown()
	for _, k := range All {
		for _, s := range append(append([]string{k.Name, k.Metric}, k.Checks...), k.Unchecked...) {
			if !strings.Contains(md, s) {
				t.Errorf("Markdown lacks %q", s)
			}
		}
		for _, s := range k.Sources {
			if !strings.Contains(md, s.Where) || !strings.Contains(md, s.Says) {
				t.Errorf("Markdown lacks source %+v", s)
			}
		}
	}
}
