package backend

import (
	"context"
	logger "load-balancer/internal/logger"
	"load-balancer/internal/metrics"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"

	"go.uber.org/zap"
)

type Backend struct {
	Url               *url.URL
	IsAlive           bool
	mux               sync.RWMutex
	activeConnections int
	proxy             *httputil.ReverseProxy
}

func NewBackend(url *url.URL) *Backend {
	proxy := httputil.NewSingleHostReverseProxy(url)
	return &Backend{
		Url:     url,
		IsAlive: true,
		proxy:   proxy,
	}
}

func (b *Backend) SetConnectionAlive(alive bool) {
	b.mux.Lock()
	defer b.mux.Unlock()

	if b.IsAlive == alive {
		return
	}

	b.IsAlive = alive

	value := 0.0
	if alive {
		value = 1.0
		logger.Logger.Info("Backend recovered", zap.String("backend", b.Url.String()))
	} else {
		logger.Logger.Warn("Backend marked down", zap.String("backend", b.Url.String()))
	}

	metrics.BackendUp.WithLabelValues(b.Url.String()).Set(value)
}

func (b *Backend) Serve(w http.ResponseWriter, r *http.Request) {
	metrics.ActiveConnections.WithLabelValues(b.Url.String()).Inc()
	b.mux.Lock()
	b.activeConnections++
	b.mux.Unlock()

	defer func() {
		metrics.ActiveConnections.WithLabelValues(b.Url.String()).Dec()
		b.mux.Lock()
		b.activeConnections--
		b.mux.Unlock()
	}()

	b.proxy.ServeHTTP(w, r)
}

func (b *Backend) HealthCheck(ctx context.Context) {
	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(
		checkCtx,
		http.MethodGet,
		b.Url.String(),
		nil,
	)

	if err != nil {
		logger.Logger.Debug(
			"health check request creation failed",
			zap.String("backend", b.Url.String()),
			zap.Error(err),
		)
		b.SetConnectionAlive(false)
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		logger.Logger.Warn(
			"health check failed",
			zap.String("backend", b.Url.String()),
			zap.Error(err),
		)
		b.SetConnectionAlive(false)
		return
	}
	defer resp.Body.Close()

	b.SetConnectionAlive(true)
}

func (b *Backend) SnapShot() (bool, int) {
	b.mux.RLock()
	defer b.mux.RUnlock()
	return b.IsAlive, b.activeConnections
}
