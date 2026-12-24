package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rabiya-abduljelil/addis-eats-api/internal/auth"
	"github.com/rabiya-abduljelil/addis-eats-api/internal/menu"
	"github.com/rabiya-abduljelil/addis-eats-api/internal/order"
	"github.com/rabiya-abduljelil/addis-eats-api/internal/service"
	"github.com/rabiya-abduljelil/addis-eats-api/internal/user"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	userStore := user.NewMemoryStore()
	dishStore := menu.NewMemoryStore()
	orderStore := order.NewMemoryStore()
	tokenMgr := auth.NewTokenManager("addis-eats-capstone-secret-2026")
	workerPool := service.NewBoundedPool(4, 64)
	orderHub := service.NewOrderHub()

	app := &application{
		logger: logger,
		users:  userStore,
		dishes: dishStore,
		orders: orderStore,
		tokens: tokenMgr,
		pool:   workerPool,
		hub:    orderHub,
	}

	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           app.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownErr := make(chan error, 1)
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		sig := <-quit

		logger.Info("shutting down Addis Eats API", slog.String("signal", sig.String()))
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		_ = workerPool.Shutdown(ctx)
		shutdownErr <- srv.Shutdown(ctx)
	}()

	logger.Info("Addis Eats API listening", slog.String("addr", addr))
	err := srv.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server error", slog.Any("err", err))
		os.Exit(1)
	}

	if err := <-shutdownErr; err != nil {
		logger.Error("shutdown error", slog.Any("err", err))
		os.Exit(1)
	}
	logger.Info("server stopped cleanly")
}
