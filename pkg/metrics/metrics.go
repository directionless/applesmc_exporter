// Package metrics holds the service's Prometheus metrics, following the
// homelab's shared service metrics (see the service-metrics skill).
package metrics

import (
	"fmt"

	"github.com/prometheus/client_golang/prometheus"
	versioncollector "github.com/prometheus/client_golang/prometheus/collectors/version"

	_ "github.com/directionless/applesmc_exporter/pkg/buildinfo" // sets the version first
)

// Activities: the fixed list of things the service does.
const (
	// Read: a scrape read every key in the table from the SMC.
	Read = "read"
)

var activities = map[string]bool{Read: true}

var lastActivity = prometheus.NewGaugeVec(prometheus.GaugeOpts{
	Name: "service_last_activity_timestamp_seconds",
	Help: "When the service last did each part of its job, as a Unix time.",
}, []string{"activity"})

func init() {
	prometheus.MustRegister(versioncollector.NewCollector("service"), lastActivity)
}

// Activity records that an activity just succeeded. It panics on a name not
// in the fixed list, which is a programming error.
func Activity(name string) {
	if !activities[name] {
		panic(fmt.Sprintf("metrics: unknown activity %q", name))
	}
	lastActivity.WithLabelValues(name).SetToCurrentTime()
}
