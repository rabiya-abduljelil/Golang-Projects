package main

import (
	"addis-store-api/internal/domain"
	"addis-store-api/internal/store"
	"net/http"
)

func (app *application) handleCreateSale(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var input struct {
		PaymentMethod  string  `json:"payment_method"`
		CustomerID     *string `json:"customer_id"`
		DiscountSantim int64   `json:"discount_santim"`
		Items          []struct {
			ProductID string `json:"product_id"`
			Quantity  int    `json:"quantity"`
		} `json:"items"`
	}

	if err := readJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()}, nil)
		return
	}

	domainItems := make([]domain.SaleItem, len(input.Items))
	for i, it := range input.Items {
		domainItems[i] = domain.SaleItem{
			ProductID: it.ProductID,
			Quantity:  it.Quantity,
		}
	}

	sale, err := app.sales.CreateWithStockDeduction(r.Context(), store.CreateSaleInput{
		CashierID:      claims.UserID,
		CustomerID:     input.CustomerID,
		PaymentMethod:  domain.PaymentMethod(input.PaymentMethod),
		DiscountSantim: input.DiscountSantim,
		Items:          domainItems,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	app.hub.Broadcast("sale_created", sale)
	for _, it := range sale.Items {
		if prod, err := app.products.ByID(r.Context(), it.ProductID); err == nil && prod.StockStatus != "in_stock" {
			app.hub.Broadcast("low_stock_alert", prod)
		}
	}

	writeJSON(w, http.StatusCreated, envelope{"data": sale}, http.Header{
		"Location": []string{"/v1/sales/" + sale.ID},
	})
}

func (app *application) handleListSales(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	page := readIntQuery(r, "page", 1)
	limit := readIntQuery(r, "limit", 20)

	cashierScope := ""
	if claims.Role == domain.RoleCashier {
		cashierScope = claims.UserID
	}

	items, total, err := app.sales.List(r.Context(), cashierScope, page, limit)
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

func (app *application) handleGetSale(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	id := r.PathValue("id")

	sale, err := app.sales.ByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !canAccessSale(claims, sale) {
		writeJSON(w, http.StatusNotFound, envelope{"error": "resource not found"}, nil)
		return
	}

	writeJSON(w, http.StatusOK, envelope{"data": sale}, nil)
}

func (app *application) handleVoidSale(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	id := r.PathValue("id")

	var input struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}

	if err := readJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()}, nil)
		return
	}
	if input.Status != string(domain.SaleVoided) {
		writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "status must be 'voided'"}, nil)
		return
	}

	existing, err := app.sales.ByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !canAccessSale(claims, existing) {
		writeJSON(w, http.StatusNotFound, envelope{"error": "resource not found"}, nil)
		return
	}

	sale, err := app.sales.VoidWithStockRestore(r.Context(), id, claims.UserID, input.Reason)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	app.hub.Broadcast("sale_voided", sale)

	writeJSON(w, http.StatusOK, envelope{"data": sale}, nil)
}
