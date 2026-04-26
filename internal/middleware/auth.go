package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"ecox/pkg/apperror"
	"ecox/pkg/jwtutil"
)

type contextKey string

const claimsKey contextKey = "jwt_claims"

// Auth validates the Bearer JWT in the Authorization header and stores the
// parsed claims in the request context. Returns 401 if the token is missing
// or invalid.
func Auth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				writeJSONError(w, apperror.Unauthorized("missing or invalid authorization header"))
				return
			}

			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := jwtutil.Parse(tokenStr, secret)
			if err != nil {
				writeJSONError(w, apperror.Unauthorized("invalid token"))
				return
			}

			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ClaimsFromCtx extracts JWT claims previously stored by the Auth middleware.
// Returns nil if Auth middleware was not applied.
func ClaimsFromCtx(ctx context.Context) *jwtutil.Claims {
	c, _ := ctx.Value(claimsKey).(*jwtutil.Claims)
	return c
}

// RequireRole returns a middleware that rejects requests from users whose role
// is not one of the allowed roles. Must be used after Auth.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := ClaimsFromCtx(r.Context())
			if claims == nil {
				writeJSONError(w, apperror.Unauthorized("unauthorized"))
				return
			}
			if _, ok := allowed[claims.Role]; !ok {
				writeJSONError(w, apperror.Forbidden("insufficient permissions"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func writeJSONError(w http.ResponseWriter, ae apperror.AppError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(ae.Code())
	json.NewEncoder(w).Encode(map[string]string{"error": ae.Error()})
}
