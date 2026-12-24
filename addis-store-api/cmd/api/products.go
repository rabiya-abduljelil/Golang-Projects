package main

import (
	"addis-store-api/internal/auth"
	"addis-store-api/internal/domain"
	"addis-store-api/internal/service/stream"
	"addis-store-api/internal/store"
	"log/slog"
	"net/http"
)

type application struct {
	logger    *slog.Logger
	products  store.ProductStore
	inventory store.InventoryStore
	sales     store.SaleStore
	reports   store.ReportStore
	authStore store.AuthStore
	tokens    *auth.TokenManager
	hub       *stream.Hub
}

func (app *application) handleListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := store.ProductFilter{
		Query:       q.Get("q"),
		Category:    q.Get("category"),
		StockStatus: q.Get("status"),
	}
	page := readIntQuery(r, "page", 1)
	limit := readIntQuery(r, "limit", 20)

	items, total, err := app.products.List(r.Context(), filter, page, limit)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": items,
		"meta": envelope{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	}, nil)
}

func (app *application) handleGetProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := app.products.ByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{"data": item}, nil)
}

func (app *application) handleCreateProduct(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID            string `json:"id"`
		Name          string `json:"name"`
		Category      string `json:"category"`
		BuyingSantim  int64  `json:"buying_santim"`
		SellingSantim int64  `json:"selling_santim"`
		ReorderLevel  int    `json:"reorder_level"`
	}

	if err := readJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()}, nil)
		return
	}

	prod := domain.Product{
		ID:            input.ID,
		SKU:           input.ID,
		Name:          input.Name,
		Category:      input.Category,
		BuyingSantim:  input.BuyingSantim,
		SellingSantim: input.SellingSantim,
		ReorderLevel:  input.ReorderLevel,
		IsAvailable:   true,
	}

	if err := app.products.Create(r.Context(), prod); err != nil {
		writeDomainError(w, err)
		return
	}

	created, _ := app.products.ByID(r.Context(), prod.ID)
	writeJSON(w, http.StatusCreated, envelope{"data": created}, http.Header{
		"Location": []string{"/v1/products/" + prod.ID},
	})
}

func (app *application) handleUpdateProduct(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	id := r.PathValue("id")
	existing, err := app.products.ByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	var input struct {
		Name          *string `json:"name"`
		Category      *string `json:"category"`
		BuyingSantim  *int64  `json:"buying_santim"`
		SellingSantim *int64  `json:"selling_santim"`
		ReorderLevel  *int    `json:"reorder_level"`
		IsAvailable   *bool   `json:"is_available"`
	}

	if err := readJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()}, nil)
		return
	}

	updated := existing.Product
	if input.Name != nil {
		updated.Name = *input.Name
	}
	if input.Category != nil {
		updated.Category = *input.Category
	}
	if input.BuyingSantim != nil {
		if *input.BuyingSantim < 0 {
			writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "buying_santim cannot be negative"}, nil)
			return
		}
		updated.BuyingSantim = *input.BuyingSantim
	}
	if input.SellingSantim != nil {
		if *input.SellingSantim <= 0 {
			writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "selling_santim must be positive"}, nil)
			return
		}
		updated.SellingSantim = *input.SellingSantim
	}
	if input.ReorderLevel != nil {
		if *input.ReorderLevel < 0 {
			writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "reorder_level cannot be negative"}, nil)
			return
		}
		updated.ReorderLevel = *input.ReorderLevel
	}
	if input.IsAvailable != nil {
		updated.IsAvailable = *input.IsAvailable
	}

	if err := app.products.Update(r.Context(), updated, claims.UserID); err != nil {
		writeDomainError(w, err)
		return
	}

	refreshed, _ := app.products.ByID(r.Context(), id)
	writeJSON(w, http.StatusOK, envelope{"data": refreshed}, nil)
}
