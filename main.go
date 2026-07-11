package main

import (
	"context"
	logger "load-balancer/internal/logger"
	"load-balancer/internal/metrics"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/zap"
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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	server := &http.Server{
		Addr: ":3456",
	}

	shutDownCh := make(chan os.Signal, 1)
	signal.Notify(shutDownCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-shutDownCh
		logger.Logger.Info("Shutdown signal received ", zap.String("signal", sig.String()))

		cancel()

		ctxTimeOut, cancelTimeOut := context.WithCancel(context.Background(), 13*time.Second)
		defer cancelTimeOut()

		if err := server.Shutdown(ctxTimeOut); err != nil {
			logger.Logger.Error("server shutdown failed", zap.Error(err))
		}

		logger.Logger.Info("graceful shutdown completed")
	}()
}
