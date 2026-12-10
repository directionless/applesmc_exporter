package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
