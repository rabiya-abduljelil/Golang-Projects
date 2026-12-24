package main

import (
	"addis-store-api/internal/auth"
	"addis-store-api/internal/domain"
	"context"
	"net/http"
	"strings"
)

type contextKey string

const claimsContextKey contextKey = "claims"

func contextWithClaims(ctx context.Context, c auth.Claims) context.Context {
	return context.WithValue(ctx, claimsContextKey, c)
}

func claimsFromContext(ctx context.Context) (auth.Claims, bool) {
	c, ok := ctx.Value(claimsContextKey).(auth.Claims)
	return c, ok
}

func (app *application) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			writeJSON(w, http.StatusUnauthorized, envelope{"error": "missing or invalid authorization header"}, nil)
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := app.tokens.VerifyAccessToken(token)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, envelope{"error": "invalid or expired token"}, nil)
			return
		}
		next(w, r.WithContext(contextWithClaims(r.Context(), claims)))
	}
}

func (app *application) requireRole(roles ...domain.Role) func(http.HandlerFunc) http.HandlerFunc {
	allowed := make(map[domain.Role]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}

	return func(next http.HandlerFunc) http.HandlerFunc {
		return app.requireAuth(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := claimsFromContext(r.Context())
			if !ok || !allowed[claims.Role] {
				writeJSON(w, http.StatusForbidden, envelope{"error": "insufficient role permissions"}, nil)
				return
			}
			next(w, r)
		})
	}
}

func canAccessSale(claims auth.Claims, sale domain.Sale) bool {
	if claims.Role == domain.RoleOwner {
		return true
	}
	if claims.Role == domain.RoleCashier && sale.CashierID == claims.UserID {
		return true
	}
	return false
}
