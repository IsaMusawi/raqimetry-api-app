package main

import (
	"context"
	"net/http"
	"time"

	"raqimetry-app/internal/config"
	"raqimetry-app/internal/database"
	"raqimetry-app/internal/engine"
	"raqimetry-app/internal/grpcclient"
	"raqimetry-app/internal/handler/controller"
	"raqimetry-app/internal/handler/rest"
	"raqimetry-app/internal/logger"
	"raqimetry-app/internal/repository"
	"raqimetry-app/internal/service"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

func runHTTPServer(
	lc fx.Lifecycle,
	cfg *config.Config,
	log *zap.SugaredLogger,
	handler *engine.RequestHandler,
) {
	httpSrv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: handler.Gin,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				log.Infow("HTTP server api/app (BFF) berjalan", "port", cfg.AppPort)
				if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					log.Fatalw("HTTP server gagal", "error", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("mematikan HTTP server api/app...")
			shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			return httpSrv.Shutdown(shutdownCtx)
		},
	})
}

func main() {
	app := fx.New(
		config.Module,
		logger.Module,
		engine.Module,
		database.Module,
		grpcclient.Module,
		repository.Module,
		service.Module,
		rest.Module,
		controller.Module,
		fx.Invoke(runHTTPServer),
	)
	app.Run()
}