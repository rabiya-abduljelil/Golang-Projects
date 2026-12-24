package main

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rabiya-abduljelil/addis-eats-api/internal/auth"
	"github.com/rabiya-abduljelil/addis-eats-api/internal/menu"
	"github.com/rabiya-abduljelil/addis-eats-api/internal/order"
	"github.com/rabiya-abduljelil/addis-eats-api/internal/service"
	"github.com/rabiya-abduljelil/addis-eats-api/internal/user"
)

type application struct {
	logger *slog.Logger
	users  *user.MemoryStore
	dishes menu.Store
	orders *order.MemoryStore
	tokens *auth.TokenManager
	pool   *service.BoundedPool
	hub    *service.OrderHub
}

func (app *application) handleHealthcheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, envelope{
		"status":      "available",
		"service":     "addis-eats-api",
		"environment": "development",
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
	}, nil)
}

func (app *application) handleLogin(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()}, nil)
		return
	}
	if strings.TrimSpace(input.Phone) == "" || strings.TrimSpace(input.Password) == "" {
		writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "phone and password are required"}, nil)
		return
	}

	u, err := app.users.Authenticate(input.Phone, input.Password)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, envelope{"error": "invalid credentials"}, nil)
		return
	}

	accessToken, err := app.tokens.IssueAccessToken(u, 15*time.Minute)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	rawRefresh, hashRefresh, err := auth.GenerateRefreshToken()
	if err != nil {
		writeDomainError(w, err)
		return
	}

	app.users.SaveRefresh(user.RefreshRecord{
		TokenHash: hashRefresh,
		UserID:    u.ID,
		ExpiresAt: time.Now().UTC().Add(7 * 24 * time.Hour),
	})

	writeJSON(w, http.StatusOK, envelope{"data": envelope{
		"access_token":  accessToken,
		"refresh_token": rawRefresh,
		"token_type":    "Bearer",
		"expires_in":    900,
		"user":          u,
	}}, nil)
}

func (app *application) handleRefresh(w http.ResponseWriter, r *http.Request) {
	var input struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := readJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()}, nil)
		return
	}
	if strings.TrimSpace(input.RefreshToken) == "" {
		writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "refresh_token is required"}, nil)
		return
	}

	oldHash := auth.HashToken(input.RefreshToken)
	newRaw, newHash, err := auth.GenerateRefreshToken()
	if err != nil {
		writeDomainError(w, err)
		return
	}

	u, err := app.users.RotateRefresh(oldHash, user.RefreshRecord{
		TokenHash: newHash,
		ExpiresAt: time.Now().UTC().Add(7 * 24 * time.Hour),
	})
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, envelope{"error": "invalid, expired, or rotated refresh token"}, nil)
		return
	}

	accessToken, err := app.tokens.IssueAccessToken(u, 15*time.Minute)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{"data": envelope{
		"access_token":  accessToken,
		"refresh_token": newRaw,
		"token_type":    "Bearer",
		"expires_in":    900,
	}}, nil)
}

func (app *application) handleListDishes(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := menu.Filter{
		Query:       q.Get("q"),
		FastingOnly: q.Get("fasting") == "true",
	}
	dishes, err := app.dishes.All(r.Context(), filter)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{"data": dishes}, nil)
}

func (app *application) handleShowDish(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	dish, err := app.dishes.ByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{"data": dish}, nil)
}

func (app *application) handleCreateDish(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var input struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		PriceSantim int64  `json:"price_santim"`
		IsFasting   bool   `json:"is_fasting"`
	}
	if err := readJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()}, nil)
		return
	}

	dish := menu.Dish{
		ID:           input.ID,
		RestaurantID: claims.UserID,
		Name:         input.Name,
		PriceSantim:  input.PriceSantim,
		IsFasting:    input.IsFasting,
	}
	if err := app.dishes.Create(r.Context(), dish); err != nil {
		writeDomainError(w, err)
		return
	}

	created, _ := app.dishes.ByID(r.Context(), dish.ID)
	writeJSON(w, http.StatusCreated, envelope{"data": created}, http.Header{
		"Location": []string{"/v1/dishes/" + dish.ID},
	})
}

func (app *application) handleUpdateDish(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	id := r.PathValue("id")

	existing, err := app.dishes.ByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if existing.RestaurantID != claims.UserID {
		writeJSON(w, http.StatusNotFound, envelope{"error": "resource not found"}, nil)
		return
	}

	var input struct {
		Name        *string `json:"name"`
		PriceSantim *int64  `json:"price_santim"`
		IsFasting   *bool   `json:"is_fasting"`
		IsAvailable *bool   `json:"is_available"`
	}
	if err := readJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()}, nil)
		return
	}

	if input.Name != nil {
		existing.Name = *input.Name
	}
	if input.PriceSantim != nil {
		existing.PriceSantim = *input.PriceSantim
	}
	if input.IsFasting != nil {
		existing.IsFasting = *input.IsFasting
	}
	if input.IsAvailable != nil {
		existing.IsAvailable = *input.IsAvailable
	}

	if err := app.dishes.Update(r.Context(), existing); err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{"data": existing}, nil)
}

func (app *application) handleUploadDishImage(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	id := r.PathValue("id")

	existing, err := app.dishes.ByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if existing.RestaurantID != claims.UserID {
		writeJSON(w, http.StatusNotFound, envelope{"error": "resource not found"}, nil)
		return
	}

	const maxBytes = 2 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+4096)
	if err := r.ParseMultipartForm(maxBytes); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "invalid multipart form or exceeds 2MB"}, nil)
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "missing 'image' field"}, nil)
		return
	}
	defer file.Close()

	headerBuf := make([]byte, 512)
	n, err := io.ReadFull(file, headerBuf)
	if err != nil && err != io.ErrUnexpectedEOF {
		writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "unable to read file"}, nil)
		return
	}
	detected := http.DetectContentType(headerBuf[:n])

	var ext string
	switch detected {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	default:
		writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "allowed types: image/jpeg, image/png, image/webp"}, nil)
		return
	}

	_ = os.MkdirAll("uploads", 0o755)
	key := fmt.Sprintf("%s-%d%s", id, time.Now().UTC().UnixNano(), ext)
	dstPath := filepath.Join("uploads", key)

	dst, err := os.Create(dstPath)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	_, _ = dst.Write(headerBuf[:n])
	written, err := io.Copy(dst, io.LimitReader(file, maxBytes-int64(n)+1))
	dst.Close()
	if err != nil || int64(n)+written > maxBytes {
		_ = os.Remove(dstPath)
		writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "image exceeds 2MB limit"}, nil)
		return
	}

	if existing.ImageKey != "" {
		_ = os.Remove(filepath.Join("uploads", existing.ImageKey))
	}
	_ = app.dishes.SetImage(r.Context(), id, key, detected)

	updated, _ := app.dishes.ByID(r.Context(), id)
	writeJSON(w, http.StatusOK, envelope{"data": updated}, nil)
}

func (app *application) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var input struct {
		Area  string `json:"area"`
		Items []struct {
			DishID   string `json:"dish_id"`
			Quantity int    `json:"quantity"`
		} `json:"items"`
	}
	if err := readJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()}, nil)
		return
	}

	var resolved []order.OrderItem
	restaurantID := "u-kategna"
	for _, reqItem := range input.Items {
		dish, err := app.dishes.ByID(r.Context(), reqItem.DishID)
		if err != nil {
			writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "unknown dish_id: " + reqItem.DishID}, nil)
			return
		}
		restaurantID = dish.RestaurantID
		resolved = append(resolved, order.OrderItem{
			DishID:     dish.ID,
			Quantity:   reqItem.Quantity,
			UnitSantim: dish.PriceSantim,
		})
	}

	nextID := app.orders.NextOrderID()
	ord, err := order.NewOrder(nextID, claims.UserID, restaurantID, input.Area, resolved, time.Now().UTC())
	if err != nil {
		writeDomainError(w, err)
		return
	}

	if err := app.orders.Create(r.Context(), ord); err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, envelope{"data": ord}, http.Header{
		"Location": []string{"/v1/orders/" + ord.ID},
	})
}

func (app *application) handleListOrders(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	page := readIntQuery(r, "page", 1)
	limit := readIntQuery(r, "limit", 20)

	items, total, err := app.orders.ListForRole(r.Context(), claims.UserID, claims.Role, page, limit)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{
		"data": items,
		"meta": envelope{"page": page, "limit": limit, "total": total},
	}, nil)
}
func (app *application) handleGetOrder(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	id := r.PathValue("id")
	ord, err := app.orders.ByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !canAccessOrder(claims, ord) {
		writeJSON(w, http.StatusNotFound, envelope{"error": "resource not found"}, nil)
		return
	}
	writeJSON(w, http.StatusOK, envelope{"data": ord}, nil)
}
func (app *application) handlePatchOrder(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	id := r.PathValue("id")
	var input struct {
		Status string `json:"status"`
	}
	if err := readJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()}, nil)
		return
	}
	if strings.TrimSpace(input.Status) == "" {
		writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "status is required"}, nil)
		return
	}
	existing, err := app.orders.ByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !canAccessOrder(claims, existing) {
		writeJSON(w, http.StatusNotFound, envelope{"error": "resource not found"}, nil)
		return
	}
	updated, err := app.orders.TransitionStatus(r.Context(), id, order.Status(input.Status), claims.UserID, claims.Role)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	app.hub.PublishOrderUpdate(id, updated)
	app.pool.Submit(func() {
		app.logger.Info("notification_dispatched", slog.String("order_id", id), slog.String("status", string(updated.Status)))
	})
	writeJSON(w, http.StatusOK, envelope{"data": updated}, nil)
}
func (app *application) handleCreateComplaint(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var input struct {
		OrderID string `json:"order_id"`
		Text    string `json:"text"`
	}
	if err := readJSON(w, r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{"error": err.Error()}, nil)
		return
	}
	ord, err := app.orders.ByID(r.Context(), input.OrderID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if ord.UserID != claims.UserID {
		writeJSON(w, http.StatusNotFound, envelope{"error": "resource not found"}, nil)
		return
	}
	comp, err := app.orders.CreateComplaint(r.Context(), order.Complaint{
		OrderID: input.OrderID,
		UserID:  claims.UserID,
		Text:    input.Text,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	app.pool.Submit(func() {
		cat := service.ClassifyComplaintText(comp.Text)
		app.orders.UpdateComplaintCategory(r.Context(), comp.ID, cat)
		app.logger.Info("complaint_triaged", slog.String("complaint_id", comp.ID), slog.String("category", cat))
	})
	writeJSON(w, http.StatusCreated, envelope{"data": comp}, nil)
}
func (app *application) handleOrderStream(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	id := r.PathValue("id")
	ord, err := app.orders.ByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !canAccessOrder(claims, ord) {
		writeJSON(w, http.StatusNotFound, envelope{"error": "resource not found"}, nil)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, envelope{"error": "streaming unsupported"}, nil)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	ch := app.hub.Subscribe(id)
	defer app.hub.Unsubscribe(id, ch)
	fmt.Fprintf(w, "event: connected\ndata: {\"order_id\":%q,\"status\":%q}\n\n", id, ord.Status)
	flusher.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case msg, open := <-ch:
			if !open {
				return
			}
			fmt.Fprintf(w, "event: status_update\ndata: %s\n\n", msg)
			flusher.Flush()
		}
	}
}
