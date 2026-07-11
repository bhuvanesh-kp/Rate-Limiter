package main

import (
	"context"
	"load-balancer/config"
	"load-balancer/internal/backend"
	"load-balancer/internal/limiter"
	logger "load-balancer/internal/logger"
	"load-balancer/internal/metrics"
	"load-balancer/internal/pool"
	"load-balancer/internal/strategy"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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

	http.Handle("/metrics", promhttp.Handler())
	logger.Logger.Info("LB starting")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.LoadConfigurations("config.yml")
	if err != nil {
		logger.Logger.Fatal("LB stopped with error:", zap.Error(err))
	}

	logger.Logger.Info("config loaded", zap.Strings("backends", cfg.Backend), zap.String("strategy", cfg.Strategy), zap.String("port", cfg.Port))

	IpRateLimiter := limiter.NewIpRateLimiter(20, 10)

	sp := &pool.ServerPool{}
	for _, rawUrl := range cfg.Backend {
		parsedUrl, err := url.Parse(rawUrl)
		if err != nil {
			logger.Logger.Fatal("invalid backend Urls", zap.String("url", rawUrl), zap.Error(err))
		}

		sp.Backends = append(sp.Backends, backend.NewBackend(parsedUrl))
		logger.Logger.Info("backend registered", zap.String("backend", parsedUrl.String()))
	}

	var lbStrategy strategy.Strategy
	switch cfg.Strategy {
	case strategy.RoundRobinType:
		lbStrategy = strategy.NewRoundRobin(sp)
	default:
		logger.Logger.Fatal("unsupported strategy", zap.String("strategy", cfg.Strategy))
	}

	logger.Logger.Info("load balancing strategy initialized", zap.String("strategy", cfg.Strategy))

	server := &http.Server{
		Addr: cfg.Port,
	}

	shutDownCh := make(chan os.Signal, 1)
	signal.Notify(shutDownCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-shutDownCh
		logger.Logger.Info("Shutdown signal received ", zap.String("signal", sig.String()))

		cancel()

		ctxTimeOut, cancelTimeOut := context.WithTimeout(context.Background(), 13*time.Second)
		defer cancelTimeOut()

		if err := server.Shutdown(ctxTimeOut); err != nil {
			logger.Logger.Error("server shutdown failed", zap.Error(err))
		}

		logger.Logger.Info("graceful shutdown completed")
	}()

	logger.Logger.Info("load balancer listening in ", zap.String("port", cfg.Port))
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Logger.Fatal("http server error", zap.Error(err))
	}
}
