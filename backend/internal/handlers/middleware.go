package handlers

import (
	"context"
	"net/http"
	"slices"

	"github.com/FUNKe-a/fun_list/internal/auth"
)

type claimsKey struct{}

// ParseToken wraps all of /api. It reads the access token if there is a valid
// one and puts the claims in the context. It never rejects a request and
// never refreshes: an expired token just means "anonymous", and protected
// routes answer 401 so Vue knows to call /api/auth/refresh and retry.
func (h *Handler) ParseToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ac, err := r.Cookie("access_token"); err == nil && ac.Value != "" {
			if c, err := h.Tokens.Validate(ac.Value); err == nil && c != nil {
				r = r.WithContext(context.WithValue(r.Context(), claimsKey{}, c))
			}
		}
		next.ServeHTTP(w, r)
	})
}

// claimsFrom returns the claims ParseToken put in the context, or nil.
func claimsFrom(r *http.Request) *auth.Claims {
	c, _ := r.Context().Value(claimsKey{}).(*auth.Claims)
	return c
}

// ValidateToken requires a logged-in user.
func (h *Handler) ValidateToken(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if claimsFrom(r) == nil {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next(w, r)
	}
}

// ValidateRole requires a logged-in user with one of the given roles.
func (h *Handler) ValidateRole(roles ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			c := claimsFrom(r)
			if c == nil {
				writeError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			if !slices.Contains(roles, c.Role) {
				writeError(w, http.StatusForbidden, "insufficient role")
				return
			}
			next(w, r)
		}
	}
}
