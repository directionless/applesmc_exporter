// Command applesmc_exporter serves Apple SMC power readings from Intel Macs
// running Linux as Prometheus metrics, read through the applesmc driver's
// raw key interface in sysfs.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/common/version"

	"github.com/directionless/applesmc_exporter/pkg/buildinfo"
	"github.com/directionless/applesmc_exporter/pkg/collector"
	"github.com/directionless/applesmc_exporter/pkg/debuglog"
	"github.com/directionless/applesmc_exporter/pkg/keys"
	_ "github.com/directionless/applesmc_exporter/pkg/metrics" // registers service_build_info
	"github.com/directionless/applesmc_exporter/pkg/smc"
)

const name = "applesmc_exporter"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main without the exit, so tests can drive the flags.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	listen := fs.String("listen", ":9111", "address to listen on")
	smcPath := fs.String("smc-path", smc.DefaultDir, "the applesmc device's sysfs directory")
	dump := fs.Bool("dump", false, "print every SMC key (index, name, type, length, hex data, decoded value) and exit")
	showVersion := fs.Bool("version", false, "print the version and exit")
	debug := fs.Bool("debug", false, "log every HTTP request and response, headers included (not for production)")
	fs.Usage = func() {
		fmt.Fprintf(stderr, "%s\n\nUsage: %s [flags]\n\n", buildinfo.String(name), name)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintln(stdout, buildinfo.String(name))
		return 0
	}

	if _, err := os.Stat(*smcPath); err != nil {
		fmt.Fprintf(stderr, "no applesmc at %s: %v (an Intel Mac with the applesmc module loaded?)\n", *smcPath, err)
		return 1
	}
	reader := smc.NewReader(smc.Sysfs{Dir: *smcPath})
	if *dump {
		if err := dumpKeys(reader, stdout); err != nil {
			fmt.Fprintf(stderr, "reading the SMC at %s: %v (writing key_at_index needs root)\n", *smcPath, err)
			return 1
		}
		return 0
	}

	logger := newLogger(stderr, *debug)
	slog.SetDefault(logger)
	// Warm the name -> index cache, so the first scrape doesn't pay for a
	// full scan, and fail now rather than serve nothing.
	start := time.Now()
	if err := reader.Scan(); err != nil {
		fmt.Fprintf(stderr, "scanning the SMC at %s: %v (writing key_at_index needs root)\n", *smcPath, err)
		return 1
	}
	slog.Info("scanned the SMC", "path", *smcPath, "took", time.Since(start).Round(time.Millisecond))
	prometheus.MustRegister(collector.New(reader, keys.All, logger))
	srv := &http.Server{
		Addr:              *listen,
		Handler:           handler(logger, *debug),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", *listen, "version", version.Version, "debug", *debug)
	select {
	case err := <-errc:
		slog.Error("server stopped", "err", err)
		return 1
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("shutdown failed", "err", err)
		return 1
	}
	return 0
}

// dumpKeys writes every SMC key, one per line, tab-separated: index, name,
// type, length, data in hex, and the decoded value when the type has a
// decoder (or the error, when reading the key failed).
func dumpKeys(r *smc.Reader, w io.Writer) error {
	var werr error
	err := r.Dump(func(e smc.Entry) {
		value := ""
		if e.Err != nil {
			value = "error: " + e.Err.Error()
		} else if v, err := smc.Decode(e.Type, e.Data); err == nil {
			value = strconv.FormatFloat(v, 'g', 6, 64) // 6 significant digits: small values stay visible
		}
		if _, err := fmt.Fprintf(w, "%d\t%s\t%s\t%d\t%x\t%s\n", e.Index, e.Name, e.Type, len(e.Data), e.Data, value); err != nil && werr == nil {
			werr = err
		}
	})
	if err != nil {
		return err
	}
	return werr
}

func newLogger(w io.Writer, debug bool) *slog.Logger {
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level}))
}

// handler is the server's whole HTTP handler; with debug, every request is
// logged in full.
func handler(logger *slog.Logger, debug bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok\n") // a probe that hung up: nothing to do
	})
	mux.Handle("GET /metrics", promhttp.Handler())
	if !debug {
		return mux
	}
	return debuglog.Wrap(mux, logger)
}
