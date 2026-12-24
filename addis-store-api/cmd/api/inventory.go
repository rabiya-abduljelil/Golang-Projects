package main

import (
	"addis-store-api/internal/domain"
	"net/http"
	"time"
)

func (app *application) handleCreateDelivery(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var input struct {
		ProductID   string  `json:"product_id"`
		Supplier    string  `json:"supplier"`
		Quantity    int     `json:"quantity"`
		BatchNumber *string `json:"batch_number"`
		ExpiryDate  *string `json:"expiry_date"`
	}

	if err := readJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()}, nil)
		return
	}

	var parsedExpiry *time.Time
	if input.ExpiryDate != nil && *input.ExpiryDate != "" {
		t, err := time.Parse("2006-01-02", *input.ExpiryDate)
		if err != nil {
			writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "expiry_date must be YYYY-MM-DD"}, nil)
			return
		}
		parsedExpiry = &t
	}

	delivery, err := app.inventory.RecordDelivery(r.Context(), domain.StockDelivery{
		ProductID:   input.ProductID,
		Supplier:    input.Supplier,
		Quantity:    input.Quantity,
		BatchNumber: input.BatchNumber,
		ExpiryDate:  parsedExpiry,
		ReceivedBy:  claims.UserID,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	app.hub.Broadcast("stock_received", delivery)

	writeJSON(w, http.StatusCreated, envelope{"data": delivery}, http.Header{
		"Location": []string{"/v1/deliveries/" + delivery.ID},
	})
}

func (app *application) handleCreateAdjustment(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var input struct {
		ProductID string  `json:"product_id"`
		BatchID   *string `json:"batch_id"`
		Delta     int     `json:"delta"`
		Reason    string  `json:"reason"`
	}

	if err := readJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()}, nil)
		return
	}

	adj, err := app.inventory.RecordAdjustment(r.Context(), domain.StockAdjustment{
		ProductID:  input.ProductID,
		BatchID:    input.BatchID,
		Delta:      input.Delta,
		Reason:     input.Reason,
		AdjustedBy: claims.UserID,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	app.hub.Broadcast("stock_adjusted", adj)
	if prod, err := app.products.ByID(r.Context(), adj.ProductID); err == nil && prod.StockStatus != "in_stock" {
		app.hub.Broadcast("low_stock_alert", prod)
	}

	writeJSON(w, http.StatusCreated, envelope{"data": adj}, nil)
}

func (app *application) handleListActivityLogs(w http.ResponseWriter, r *http.Request) {
	logs, err := app.inventory.ListActivityLogs(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{"data": logs}, nil)
}
