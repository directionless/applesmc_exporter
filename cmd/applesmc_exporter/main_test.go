package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/directionless/applesmc_exporter/pkg/keys"
)

// fetch GETs path and returns the status code and body.
func fetch(t *testing.T, h http.Handler, path string) (int, string) {
	t.Helper()
	srv := httptest.NewServer(h)
	defer srv.Close()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(b)
}

func TestHealthz(t *testing.T) {
	code, body := fetch(t, handler(newLogger(io.Discard, false), false), "/healthz")
	if code != 200 || strings.TrimSpace(body) != "ok" {
		t.Errorf("%d %q", code, body)
	}
}

func TestMetrics(t *testing.T) {
	_, body := fetch(t, handler(newLogger(io.Discard, false), false), "/metrics")
	for _, want := range []string{"service_build_info{", `version="dev"`, "process_start_time_seconds", "go_goroutines"} {
		if !strings.Contains(body, want) {
			t.Errorf("/metrics lacks %s", want)
		}
	}
}

func TestDebugLogging(t *testing.T) {
	for _, debug := range []bool{false, true} {
		var buf bytes.Buffer
		fetch(t, handler(newLogger(&buf, debug), debug), "/anything")
		if got := strings.Contains(buf.String(), "http request"); got != debug {
			t.Errorf("debug=%v: request logged %v:\n%s", debug, got, buf.String())
		}
	}
}

func TestVersionFlag(t *testing.T) {
	for _, arg := range []string{"-version", "--version"} {
		var out, errOut bytes.Buffer
		if code := run([]string{arg}, &out, &errOut); code != 0 {
			t.Errorf("%s: exit %d, %s", arg, code, errOut.String())
		}
		if !strings.HasPrefix(out.String(), name+" dev") {
			t.Errorf("%s: %q", arg, out.String())
		}
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"-h"}, &out, &errOut); code != 0 {
		t.Errorf("-h: exit %d", code)
	}
	if !strings.Contains(errOut.String(), name+" dev") {
		t.Errorf("usage lacks the version:\n%s", errOut.String())
	}
}

func TestRunMissingSMC(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope")
	for _, args := range [][]string{{"-smc-path", path}, {"-smc-path", path, "-dump"}} {
		var out, errOut bytes.Buffer
		if code := run(args, &out, &errOut); code != 1 {
			t.Errorf("%v: exit %d, want 1", args, code)
		}
		if !strings.Contains(errOut.String(), path) {
			t.Errorf("%v: stderr doesn't name the path:\n%s", args, errOut.String())
		}
	}
}

// A one-key SMC: a temp dir is enough when there's only index 0.
func fakeSMC(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string][]byte{
		"key_count":         []byte("1\n"),
		"key_at_index":      []byte("0\n"),
		"key_at_index_name": []byte("PDTR\n"),
		"key_at_index_type": []byte("flt \n"),
		"key_at_index_data": {0xd0, 0xdb, 0xf8, 0x41},
	} {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestDumpFormat(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"-smc-path", fakeSMC(t), "-dump"}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if want := "0\tPDTR\tflt\t4\td0dbf841\t31.1073\n"; out.String() != want {
		t.Errorf("dump = %q, want %q", out.String(), want)
	}
}

func TestDumpSmallValue(t *testing.T) {
	dir := fakeSMC(t)
	if err := os.WriteFile(filepath.Join(dir, "key_at_index_data"), []byte{0x82, 0xa8, 0xfb, 0x37}, 0o600); err != nil { // 3e-05
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"-smc-path", dir, "-dump"}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if !strings.HasSuffix(out.String(), "\t3e-05\n") {
		t.Errorf("dump = %q, want the value 3e-05, not rounded to 0", out.String())
	}
}

func TestSample(t *testing.T) {
	dir := fakeSMC(t)
	for _, args := range [][]string{
		{"-smc-path", dir, "-sample", "1ms", "-count", "2"},
		{"-smc-path", dir, "-sample", "1ms", "-count", "2", "PDTR"},
	} {
		var out, errOut bytes.Buffer
		if code := run(args, &out, &errOut); code != 0 {
			t.Fatalf("%v: exit %d: %s", args, code, errOut.String())
		}
		lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
		if len(lines) != 3 || lines[0] != "ms\tPDTR" {
			t.Fatalf("%v: %q", args, out.String())
		}
		for _, l := range lines[1:] {
			if !strings.HasSuffix(l, "\t31.1073") {
				t.Errorf("%v: row %q, want the value 31.1073", args, l)
			}
		}
	}
}

func TestSampleUnknownKey(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"-smc-path", fakeSMC(t), "-sample", "1ms", "-count", "1", "NOPE"}, &out, &errOut); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(errOut.String(), "NOPE") {
		t.Errorf("stderr doesn't name the key:\n%s", errOut.String())
	}
}

func TestKeysWithoutSample(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"-smc-path", fakeSMC(t), "PDTR"}, &out, &errOut); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
}

type hasSet map[string]bool

func (h hasSet) Has(key string) bool { return h[key] }

func TestPresentKeys(t *testing.T) {
	var buf bytes.Buffer
	ks := []keys.Key{{Name: "PDTR"}, {Name: "AC-W"}, {Name: "LDSD"}, {Name: "MSLD"}}
	got := presentKeys(hasSet{"PDTR": true, "MSLD": true}, ks, newLogger(&buf, false))
	var names []string
	for _, k := range got {
		names = append(names, k.Name)
	}
	if strings.Join(names, " ") != "PDTR MSLD" {
		t.Errorf("kept %v, want PDTR MSLD", names)
	}
	if !strings.Contains(buf.String(), "AC-W") || !strings.Contains(buf.String(), "LDSD") {
		t.Errorf("log doesn't name the missing keys:\n%s", buf.String())
	}
}
