package main

import (
	logger "load-balancer/internal/logger"
	"load-balancer/internal/metrics"
	"os"

	"github.com/prometheus/client_golang/prometheus"
)

func main() {
	logger.InitLogger(os.Getenv("LOG_ENV"))
	defer logger.Sync()

	prometheus.MustRegister(
		metrics.RequestTotal,
		metrics.RequestDuration,
		metrics.BackendUp,
		metrics.ActiveConnections,
		metrics.RateLimitedTotal,
	)
}
