package main

import (
	"addis-store-api/internal/auth"
	"addis-store-api/internal/domain"
	"addis-store-api/internal/service/stream"
	"addis-store-api/internal/store/memory"
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func setupTestServer() http.Handler {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	memStore := memory.NewSeededStore()
	tokenMgr := auth.NewTokenManager("test-secret-key")
	hub := stream.NewHub()

	app := &application{
		logger:    logger,
		products:  memStore,
		inventory: memStore,
		sales:     memStore.Sales(),
		reports:   memStore,
		authStore: memStore,
		tokens:    tokenMgr,
		hub:       hub,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/auth/login", app.handleLogin)
	mux.HandleFunc("POST /v1/auth/refresh", app.handleRefresh)
	mux.HandleFunc("POST /v1/sales", app.requireRole(domain.RoleCashier, domain.RoleOwner)(app.handleCreateSale))
	mux.HandleFunc("GET /v1/sales/{id}", app.requireRole(domain.RoleCashier, domain.RoleOwner)(app.handleGetSale))
	mux.HandleFunc("PATCH /v1/sales/{id}", app.requireRole(domain.RoleCashier, domain.RoleOwner)(app.handleVoidSale))
	mux.HandleFunc("GET /v1/reports/summary", app.requireRole(domain.RoleOwner)(app.handleGetReportSummary))

	return app.recoverPanic(app.requestID(app.secureHeaders(mux)))
}

func loginHelper(t *testing.T, h http.Handler, phone, password string) (access string, refresh string) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"phone": phone, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("login failed for %s: status %d", phone, rec.Code)
	}
	var resp struct {
		Data struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	return resp.Data.AccessToken, resp.Data.RefreshToken
}

func TestCapstoneRubricEndToEnd(t *testing.T) {
	h := setupTestServer()

	dawitAccess, dawitRefresh := loginHelper(t, h, "+251900000202", "cashier123")
	martaAccess, _ := loginHelper(t, h, "+251900000204", "cashier123")

	req403 := httptest.NewRequest(http.MethodGet, "/v1/reports/summary", nil)
	req403.Header.Set("Authorization", "Bearer "+dawitAccess)
	rec403 := httptest.NewRecorder()
	h.ServeHTTP(rec403, req403)
	if rec403.Code != http.StatusForbidden {
		t.Errorf("expected 403 Forbidden, got %d", rec403.Code)
	}

	salePayload := `{"payment_method":"cash","items":[{"product_id":"COS-018","quantity":1}]}`
	reqCreate := httptest.NewRequest(http.MethodPost, "/v1/sales", bytes.NewBufferString(salePayload))
	reqCreate.Header.Set("Authorization", "Bearer "+dawitAccess)
	recCreate := httptest.NewRecorder()
	h.ServeHTTP(recCreate, reqCreate)
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d", recCreate.Code)
	}

	var createdResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recCreate.Body.Bytes(), &createdResp)
	saleID := createdResp.Data.ID

	req404 := httptest.NewRequest(http.MethodGet, "/v1/sales/"+saleID, nil)
	req404.Header.Set("Authorization", "Bearer "+martaAccess)
	rec404 := httptest.NewRecorder()
	h.ServeHTTP(rec404, req404)
	if rec404.Code != http.StatusNotFound {
		t.Errorf("expected 404 Not Found for cross-user sale read, got %d", rec404.Code)
	}

	voidPayload := `{"status":"voided","reason":"customer changed mind"}`
	reqVoid1 := httptest.NewRequest(http.MethodPatch, "/v1/sales/"+saleID, bytes.NewBufferString(voidPayload))
	reqVoid1.Header.Set("Authorization", "Bearer "+dawitAccess)
	recVoid1 := httptest.NewRecorder()
	h.ServeHTTP(recVoid1, reqVoid1)
	if recVoid1.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on first void, got %d", recVoid1.Code)
	}

	reqVoid2 := httptest.NewRequest(http.MethodPatch, "/v1/sales/"+saleID, bytes.NewBufferString(voidPayload))
	reqVoid2.Header.Set("Authorization", "Bearer "+dawitAccess)
	recVoid2 := httptest.NewRecorder()
	h.ServeHTTP(recVoid2, reqVoid2)
	if recVoid2.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422 on duplicate void, got %d", recVoid2.Code)
	}

	refBody, _ := json.Marshal(map[string]string{"refresh_token": dawitRefresh})
	reqRef1 := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", bytes.NewReader(refBody))
	recRef1 := httptest.NewRecorder()
	h.ServeHTTP(recRef1, reqRef1)
	if recRef1.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on token refresh, got %d", recRef1.Code)
	}

	reqRef2 := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", bytes.NewReader(refBody))
	recRef2 := httptest.NewRecorder()
	h.ServeHTTP(recRef2, reqRef2)
	if recRef2.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 Unauthorized when replaying rotated refresh token, got %d", recRef2.Code)
	}
}
