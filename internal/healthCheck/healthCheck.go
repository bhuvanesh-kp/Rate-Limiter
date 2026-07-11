package healthcheck

import (
	"context"
	logger "load-balancer/internal/logger"
	"load-balancer/internal/pool"
	"time"

	"go.uber.org/zap"
)

func Start(ctx context.Context, pool *pool.ServerPool, interval time.Duration) {
	ticker := time.NewTicker(interval)
	logger.Logger.Info("health check scheduler started", zap.Duration("interval", interval))

	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Logger.Info("Health check scheduler stopped")
		case <-ticker.C:
			for _, b := range pool.Backends {
				go b.HealthCheck(ctx)
			}
		}
	}
}
