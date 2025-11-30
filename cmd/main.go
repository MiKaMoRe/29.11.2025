package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"workmate/m/internal/config"
	"workmate/m/internal/handler"
	"workmate/m/internal/logger"
	"workmate/m/internal/router"
	"workmate/m/internal/service"
)

func main() {
	cfg := config.NewConfig()
	logger.MustInit(cfg.Env)
	logger.Info("Starting application...")

	mux := http.NewServeMux()
	r := router.NewRouter(mux)
	s := service.NewLinkService(cfg.MaxLinksPerRequest)
	h := handler.NewLinkHandler(s)

	route := router.NewRoute()
	route.AddRoute("/", func(pattern string, route *router.Route) {
		r.POST("/check", h.Check)
		r.GET("/check", h.Get)

		r.HandleFunc("/", handler.NotFound)
	})

	handler := router.TrailingSlashMiddleware(mux)
	handler = logger.LoggingMiddleware(handler)
	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: handler,
	}

	go func() {
		logger.Info("Server starting on " + cfg.AppPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server error", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
	}

	logger.Info("Server exited gracefully")
}
