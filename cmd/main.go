package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/puzhihao/promhub/api/server/router"
	"github.com/puzhihao/promhub/cmd/app/server"
	"github.com/puzhihao/promhub/pkg/logging"
	"k8s.io/klog/v2"
)

// @title PromHub API
// @version 1.0
// @description PromHub 接口文档，包含数据源、虚拟数据源、告警规则、通知接收器和虚拟 Prometheus 兼容接口。
// @BasePath /
// @schemes http https
// @securityDefinitions.basic BasicAuth
func main() {
	klog.InitFlags(nil)
	options, err := server.NewOptions()
	if err != nil {
		klog.Fatal(err)
	}
	if err = options.Complete(); err != nil {
		klog.Fatal(err)
	}
	logging.Info("promhub starting")

	router.InstallRouters(options)

	httpServer := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", options.ComponentConfig.App.Host, options.ComponentConfig.App.Port),
		Handler: options.HttpEngine,
	}
	logging.Infof("http server initialized addr=%s", httpServer.Addr)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if options.AlertManager != nil {
		options.AlertManager.Start(ctx)
	}

	errCh := make(chan error, 1)
	go func() {
		logging.Infof("http server listening addr=%s", httpServer.Addr)
		errCh <- httpServer.ListenAndServe()
	}()

	select {
	case err = <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			klog.Fatal(err)
		}
	case <-ctx.Done():
		logging.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err = httpServer.Shutdown(shutdownCtx); err != nil {
		klog.Fatal(err)
	}
	logging.Info("promhub stopped")
}
