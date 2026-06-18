// Package health exposes liveness, readiness, and metrics endpoints required
// by the Constitution: GET /health, GET /ready, GET /metrics.
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Probe reports the health of a single dependency (DB, Redis, Kafka, ...).
type Probe func(ctx context.Context) error

// Checker aggregates readiness probes.
type Checker struct {
	probes map[string]Probe
	reg    *prometheus.Registry
}

// New builds a Checker using the given Prometheus registry for /metrics.
func New(reg *prometheus.Registry) *Checker {
	return &Checker{probes: map[string]Probe{}, reg: reg}
}

// Register adds a named readiness probe.
func (c *Checker) Register(name string, p Probe) { c.probes[name] = p }

// Mount attaches /health, /ready, and /metrics to the router.
func (c *Checker) Mount(r gin.IRouter) {
	r.GET("/health", c.liveness)
	r.GET("/ready", c.readiness)
	r.GET("/metrics", gin.WrapH(promhttp.HandlerFor(c.reg, promhttp.HandlerOpts{})))
}

// liveness reports that the process is up.
func (c *Checker) liveness(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// readiness runs every probe with a short deadline and reports per-dependency
// status, returning 503 if any probe fails.
func (c *Checker) readiness(ctx *gin.Context) {
	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), 2*time.Second)
	defer cancel()

	results := make(map[string]string, len(c.probes))
	ready := true
	for name, probe := range c.probes {
		if err := probe(reqCtx); err != nil {
			results[name] = "down: " + err.Error()
			ready = false
			continue
		}
		results[name] = "ok"
	}

	status := http.StatusOK
	if !ready {
		status = http.StatusServiceUnavailable
	}
	ctx.JSON(status, gin.H{"ready": ready, "dependencies": results})
}
