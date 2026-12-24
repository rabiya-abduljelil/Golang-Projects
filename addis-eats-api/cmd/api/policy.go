package main

import (
	"context"
	"net/http"
	"strings"

	"github.com/rabiya-abduljelil/addis-eats-api/internal/auth"
	"github.com/rabiya-abduljelil/addis-eats-api/internal/order"
	"github.com/rabiya-abduljelil/addis-eats-api/internal/user"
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

func (app *application) requireRole(roles ...user.Role) func(http.HandlerFunc) http.HandlerFunc {
	allowed := make(map[user.Role]bool, len(roles))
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

func canAccessOrder(claims auth.Claims, ord order.Order) bool {
	switch claims.Role {
	case user.RoleCustomer:
		return ord.UserID == claims.UserID
	case user.RoleRestaurant:
		return ord.RestaurantID == claims.UserID
	case user.RoleCourier:
		isAssigned := ord.CourierID != nil && *ord.CourierID == claims.UserID
		return isAssigned || ord.Status == order.StatusAccepted
	default:
		return false
	}
}
