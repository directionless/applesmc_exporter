// Package collector serves the key table's SMC readings as Prometheus
// metrics, read from the SMC at scrape time.
package collector

import (
	"log/slog"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/directionless/applesmc_exporter/pkg/keys"
	"github.com/directionless/applesmc_exporter/pkg/metrics"
)

// Reader reads one SMC key's value; smc.Reader is one.
type Reader interface {
	Read(key, typ string) (float64, error)
}

type collector struct {
	r        Reader
	keys     []keys.Key
	logger   *slog.Logger
	descs    map[string]*prometheus.Desc // by metric name
	success  *prometheus.Desc
	duration *prometheus.Desc
}

// New returns a collector for ks. A key that can't be read is left out of
// that scrape, never reported as 0, and applesmc_scrape_success is 0.
func New(r Reader, ks []keys.Key, logger *slog.Logger) prometheus.Collector {
	c := &collector{
		r: r, keys: ks, logger: logger,
		descs: map[string]*prometheus.Desc{},
		success: prometheus.NewDesc("applesmc_scrape_success",
			"1 if every key in the table was read this scrape, else 0.", nil, nil),
		duration: prometheus.NewDesc("applesmc_scrape_duration_seconds",
			"How long reading the SMC took this scrape, in seconds.", nil, nil),
	}
	for _, k := range ks {
		if _, ok := c.descs[k.Metric]; !ok {
			c.descs[k.Metric] = prometheus.NewDesc(k.Metric, k.Help, keys.LabelNames(k), nil)
		}
	}
	return c
}

func (c *collector) Describe(ch chan<- *prometheus.Desc) {
	for _, d := range c.descs {
		ch <- d
	}
	ch <- c.success
	ch <- c.duration
}

func (c *collector) Collect(ch chan<- prometheus.Metric) {
	start := time.Now()
	ok := true
	for _, k := range c.keys {
		v, err := c.r.Read(k.Name, k.Type)
		if err != nil {
			c.logger.Warn("reading SMC key", "key", k.Name, "err", err)
			ok = false
			continue
		}
		if k.Scale != 0 {
			v *= k.Scale
		}
		values := make([]string, len(k.Labels))
		for i, l := range k.Labels {
			values[i] = l.Value
		}
		ch <- prometheus.MustNewConstMetric(c.descs[k.Metric], prometheus.GaugeValue, v, values...)
	}
	success := 0.0
	if ok {
		success = 1
		metrics.Activity(metrics.Read)
	}
	ch <- prometheus.MustNewConstMetric(c.success, prometheus.GaugeValue, success)
	ch <- prometheus.MustNewConstMetric(c.duration, prometheus.GaugeValue, time.Since(start).Seconds())
}
