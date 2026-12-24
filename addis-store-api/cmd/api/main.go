package main

import (
	"addis-store-api/internal/auth"
	"addis-store-api/internal/domain"
	"addis-store-api/internal/service/stream"
	"addis-store-api/internal/store/memory"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	memStore := memory.NewSeededStore()
	tokenMgr := auth.NewTokenManager("addis-store-dev-secret-key-2026")
	eventHub := stream.NewHub()

	app := &application{
		logger:    logger,
		products:  memStore,
		inventory: memStore,
		sales:     memStore.Sales(),
		reports:   memStore,
		authStore: memStore,
		tokens:    tokenMgr,
		hub:       eventHub,
	}

	mux := http.NewServeMux()

	// Public endpoints
	mux.HandleFunc("GET /v1/healthcheck", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, envelope{
			"status":      "available",
			"service":     "addis-store-api",
			"environment": "development",
			"timestamp":   time.Now().UTC().Format(time.RFC3339),
		}, nil)
	})
	mux.HandleFunc("GET /openapi.json", app.handleOpenAPISpec)
	mux.HandleFunc("GET /swagger", app.handleSwaggerUI)
	mux.HandleFunc("POST /v1/auth/login", app.handleLogin)
	mux.HandleFunc("POST /v1/auth/refresh", app.handleRefresh)

	// Authenticated endpoints (all 3 roles)
	mux.HandleFunc("GET /v1/products", app.requireAuth(app.handleListProducts))
	mux.HandleFunc("GET /v1/products/{id}", app.requireAuth(app.handleGetProduct))
	mux.HandleFunc("GET /v1/products/{id}/image", app.requireAuth(app.handleGetProductImage))
	mux.HandleFunc("GET /v1/stream", app.requireAuth(app.handleStream))

	// Owner-only endpoints
	mux.HandleFunc("POST /v1/products", app.requireRole(domain.RoleOwner)(app.handleCreateProduct))
	mux.HandleFunc("PATCH /v1/products/{id}", app.requireRole(domain.RoleOwner)(app.handleUpdateProduct))
	mux.HandleFunc("POST /v1/products/{id}/image", app.requireRole(domain.RoleOwner)(app.handleUploadProductImage))
	mux.HandleFunc("GET /v1/activity-logs", app.requireRole(domain.RoleOwner)(app.handleListActivityLogs))
	mux.HandleFunc("GET /v1/reports/summary", app.requireRole(domain.RoleOwner)(app.handleGetReportSummary))

	// Stock Keeper & Owner endpoints
	mux.HandleFunc("POST /v1/deliveries", app.requireRole(domain.RoleStockKeeper, domain.RoleOwner)(app.handleCreateDelivery))
	mux.HandleFunc("POST /v1/adjustments", app.requireRole(domain.RoleStockKeeper, domain.RoleOwner)(app.handleCreateAdjustment))

	// Cashier & Owner endpoints
	mux.HandleFunc("POST /v1/sales", app.requireRole(domain.RoleCashier, domain.RoleOwner)(app.handleCreateSale))
	mux.HandleFunc("GET /v1/sales", app.requireRole(domain.RoleCashier, domain.RoleOwner)(app.handleListSales))
	mux.HandleFunc("GET /v1/sales/{id}", app.requireRole(domain.RoleCashier, domain.RoleOwner)(app.handleGetSale))
	mux.HandleFunc("PATCH /v1/sales/{id}", app.requireRole(domain.RoleCashier, domain.RoleOwner)(app.handleVoidSale))

	handler := app.recoverPanic(
		app.requestID(
			app.logRequest(
				app.secureHeaders(
					app.enableCORS(
						app.rateLimit(mux),
					),
				),
			),
		),
	)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownErr := make(chan error, 1)
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		sig := <-quit

		logger.Info("shutting down server", slog.String("signal", sig.String()))
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		shutdownErr <- srv.Shutdown(ctx)
	}()

	logger.Info("Addis Store API listening", slog.String("addr", srv.Addr))
	err := srv.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server error", slog.Any("err", err))
		os.Exit(1)
	}

	if err := <-shutdownErr; err != nil {
		logger.Error("graceful shutdown error", slog.Any("err", err))
		os.Exit(1)
	}
	logger.Info("server stopped cleanly")
}

