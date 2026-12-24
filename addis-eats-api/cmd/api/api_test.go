package main

import (
    "bytes"
    "encoding/json"
    "io"
    "log/slog"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/rabiya-abduljelil/addis-eats-api/internal/auth"
    "github.com/rabiya-abduljelil/addis-eats-api/internal/menu"
    "github.com/rabiya-abduljelil/addis-eats-api/internal/order"
    "github.com/rabiya-abduljelil/addis-eats-api/internal/service"
    "github.com/rabiya-abduljelil/addis-eats-api/internal/user"
)

func setupAddisEatsTestServer() http.Handler {
    app := &application{
        logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
        users:  user.NewMemoryStore(),
        dishes: menu.NewMemoryStore(),
        orders: order.NewMemoryStore(),
        tokens: auth.NewTokenManager("test-secret"),
        pool:   service.NewBoundedPool(2, 16),
        hub:    service.NewOrderHub(),
    }
    return app.routes()
}

func loginEats(t *testing.T, h http.Handler, phone, password string) (string, string) {
    t.Helper()
    body, _ := json.Marshal(map[string]string{"phone": phone, "password": password})
    req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", bytes.NewReader(body))
    rec := httptest.NewRecorder()
    h.ServeHTTP(rec, req)
    if rec.Code != http.StatusOK {
        t.Fatalf("login failed (%s): status %d", phone, rec.Code)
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

func TestAddisEatsRubricEndToEnd(t *testing.T) {
    h := setupAddisEatsTestServer()

    almazToken, almazRefresh := loginEats(t, h, "+251911000001", "customer123")
    dawitToken, _ := loginEats(t, h, "+251911000002", "courier123")
    kategnaToken, _ := loginEats(t, h, "+251911000003", "restaurant123")
    bereketToken, _ := loginEats(t, h, "+251911000004", "customer123")

    // 1. Customer Almaz places order -> 201 Created
    orderBody := `{"area":"Bole","items":[{"dish_id":"d2","quantity":2}]}`
    reqCreate := httptest.NewRequest(http.MethodPost, "/v1/orders", bytes.NewBufferString(orderBody))
    reqCreate.Header.Set("Authorization", "Bearer "+almazToken)
    recCreate := httptest.NewRecorder()
    h.ServeHTTP(recCreate, reqCreate)
    if recCreate.Code != http.StatusCreated {
        t.Fatalf("expected 201 Created, got %d", recCreate.Code)
    }
    var created struct {
        Data struct {
            ID string `json:"id"`
        } `json:"data"`
    }
    _ = json.Unmarshal(recCreate.Body.Bytes(), &created)
    orderID := created.Data.ID

    // 2. Cross-customer Bereket reads Almaz's order -> 404 Not Found
    req404 := httptest.NewRequest(http.MethodGet, "/v1/orders/"+orderID, nil)
    req404.Header.Set("Authorization", "Bearer "+bereketToken)
    rec404 := httptest.NewRecorder()
    h.ServeHTTP(rec404, req404)
    if rec404.Code != http.StatusNotFound {
        t.Errorf("expected 404 Not Found for cross-customer read, got %d", rec404.Code)
    }

    // 3. Restaurant Kategna accepts order -> 200 OK
    reqAccept := httptest.NewRequest(http.MethodPatch, "/v1/orders/"+orderID, bytes.NewBufferString(`{"status":"accepted"}`))
    reqAccept.Header.Set("Authorization", "Bearer "+kategnaToken)
    recAccept := httptest.NewRecorder()
    h.ServeHTTP(recAccept, reqAccept)
    if recAccept.Code != http.StatusOK {
        t.Fatalf("expected 200 OK when restaurant accepts, got %d", recAccept.Code)
    }

    // 4. Customer Almaz tries to cancel after accepted -> 422 Unprocessable Entity
    reqCancel := httptest.NewRequest(http.MethodPatch, "/v1/orders/"+orderID, bytes.NewBufferString(`{"status":"cancelled"}`))
    reqCancel.Header.Set("Authorization", "Bearer "+almazToken)
    recCancel := httptest.NewRecorder()
    h.ServeHTTP(recCancel, reqCancel)
    if recCancel.Code != http.StatusUnprocessableEntity {
        t.Errorf("expected 422 on cancelling accepted order, got %d", recCancel.Code)
    }

    // 5. Courier Dawit moves order to preparing -> 200 OK
    reqPrep := httptest.NewRequest(http.MethodPatch, "/v1/orders/"+orderID, bytes.NewBufferString(`{"status":"preparing"}`))
    reqPrep.Header.Set("Authorization", "Bearer "+dawitToken)
    recPrep := httptest.NewRecorder()
    h.ServeHTTP(recPrep, reqPrep)
    if recPrep.Code != http.StatusOK {
        t.Errorf("expected 200 OK when courier starts preparing, got %d", recPrep.Code)
    }

    // 6. Refresh token rotation: replay old refresh token -> 401 Unauthorized
    refBytes, _ := json.Marshal(map[string]string{"refresh_token": almazRefresh})
    reqRef1 := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", bytes.NewReader(refBytes))
    recRef1 := httptest.NewRecorder()
    h.ServeHTTP(recRef1, reqRef1)
    if recRef1.Code != http.StatusOK {
        t.Fatalf("expected 200 OK on refresh, got %d", recRef1.Code)
    }
    reqRef2 := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", bytes.NewReader(refBytes))
    recRef2 := httptest.NewRecorder()
    h.ServeHTTP(recRef2, reqRef2)
    if recRef2.Code != http.StatusUnauthorized {
        t.Errorf("expected 401 on replaying rotated refresh token, got %d", recRef2.Code)
    }
}
