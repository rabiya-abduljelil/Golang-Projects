package main

import (
	"net/http"

	"github.com/rabiya-abduljelil/addis-eats-api/internal/user"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /v1/healthcheck", app.handleHealthcheck)
	mux.HandleFunc("POST /v1/auth/login", app.handleLogin)
	mux.HandleFunc("POST /v1/auth/refresh", app.handleRefresh)
	mux.HandleFunc("GET /v1/dishes", app.handleListDishes)
	mux.HandleFunc("GET /v1/dishes/{id}", app.handleShowDish)

	mux.HandleFunc("POST /v1/dishes", app.requireRole(user.RoleRestaurant)(app.handleCreateDish))
	mux.HandleFunc("PATCH /v1/dishes/{id}", app.requireRole(user.RoleRestaurant)(app.handleUpdateDish))
	mux.HandleFunc("POST /v1/dishes/{id}/image", app.requireRole(user.RoleRestaurant)(app.handleUploadDishImage))

	mux.HandleFunc("POST /v1/orders", app.requireRole(user.RoleCustomer)(app.handleCreateOrder))
	mux.HandleFunc("POST /v1/complaints", app.requireRole(user.RoleCustomer)(app.handleCreateComplaint))

	mux.HandleFunc("GET /v1/orders", app.requireAuth(app.handleListOrders))
	mux.HandleFunc("GET /v1/orders/{id}", app.requireAuth(app.handleGetOrder))
	mux.HandleFunc("PATCH /v1/orders/{id}", app.requireAuth(app.handlePatchOrder))
	mux.HandleFunc("GET /v1/orders/{id}/stream", app.requireAuth(app.handleOrderStream))

	return app.recoverPanic(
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
}
