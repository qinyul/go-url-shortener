package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/qinyul/go-url-shortener/handler"
	"github.com/qinyul/go-url-shortener/internal/config"
	"github.com/qinyul/go-url-shortener/internal/middleware"
	"github.com/qinyul/go-url-shortener/internal/store"
)

func main() {
	cfg := config.NewConfig()

	// Context from interrupt signal from the OS
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	initCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)

	defer cancel()

	redisCache := store.NewCache(cfg.RedisAddr)
	dbStore, err := store.NewStore(initCtx, cfg.DBConnStr, redisCache)

	if err != nil {
		slog.Error("failed to init db", "err", err)
		log.Fatal("startup failed")
	}

	rateLimitMw := middleware.NewRateLimiter(middleware.RateLimitConfig{
		Store:  redisCache,
		Limit:  100,
		Window: time.Minute,
	})

	defer dbStore.Close()
	handler := handler.NewHandler(dbStore, cfg.AppHost)

	mux := http.NewServeMux()

	mux.Handle("POST /shorten", middleware.Chain(http.HandlerFunc(handler.HandleShorten), rateLimitMw))
	mux.Handle("GET /{code}", middleware.Chain(http.HandlerFunc(handler.HandleRedirect), rateLimitMw))

	srv := &http.Server{
		Addr:    cfg.AppPort,
		Handler: mux,
	}

	// Handle gracefull shutdown
	// Start server in goroutine so dont block signal listener
	go func() {
		slog.Info("🚀 Server running ", "port", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	<-ctx.Done()
	slog.Info("Shutting down gracefully... (Press Ctrl+C again to force)")

	// Give the server "Grace Period" to finish active requests
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("Server forced to shutdown", "err", err)
	}

	slog.Info("Server exited cleanly")
}
