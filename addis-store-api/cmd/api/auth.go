package main

import (
	"addis-store-api/internal/auth"
	"addis-store-api/internal/domain"
	"addis-store-api/internal/store"
	"net/http"
	"strings"
	"time"
)

func (app *application) issueTokenPair(r *http.Request, u domain.User) (envelope, error) {
	accessToken, err := app.tokens.IssueAccessToken(u, 15*time.Minute)
	if err != nil {
		return nil, err
	}

	rawRefresh, hashRefresh, err := auth.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	err = app.authStore.SaveRefreshToken(r.Context(), store.RefreshTokenRecord{
		TokenHash: hashRefresh,
		UserID:    u.ID,
		ExpiresAt: time.Now().UTC().Add(7 * 24 * time.Hour),
	})
	if err != nil {
		return nil, err
	}

	return envelope{
		"access_token":  accessToken,
		"refresh_token": rawRefresh,
		"token_type":    "Bearer",
		"expires_in":    900,
		"user": envelope{
			"id":   u.ID,
			"name": u.Name,
			"role": u.Role,
		},
	}, nil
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

	u, err := app.authStore.AuthenticateUser(r.Context(), input.Phone, input.Password)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, envelope{"error": "invalid credentials"}, nil)
		return
	}

	pair, err := app.issueTokenPair(r, u)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{"data": pair}, nil)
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

	u, err := app.authStore.RotateRefreshToken(r.Context(), oldHash, store.RefreshTokenRecord{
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
