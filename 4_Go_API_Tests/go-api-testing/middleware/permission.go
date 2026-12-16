// Package middleware holds the checks that run before a handler.
package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"go-api-testing/store"
)

type contextKey struct{}

// RequireLogin answers 401 unless the request has a valid token.
func RequireLogin(s *store.Store, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := s.UserByToken(Token(r))
		if !ok {
			refuse(w, http.StatusUnauthorized, "please log in")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, user)))
	}
}

// RequireRole answers 403 unless the logged-in user has the role.
func RequireRole(s *store.Store, role string, next http.HandlerFunc) http.HandlerFunc {
	return RequireLogin(s, func(w http.ResponseWriter, r *http.Request) {
		if CurrentUser(r).Role != role {
			refuse(w, http.StatusForbidden, "you do not have permission")
			return
		}
		next(w, r)
	})
}

// CurrentUser returns the user that RequireLogin found.
func CurrentUser(r *http.Request) store.User {
	user, _ := r.Context().Value(contextKey{}).(store.User)
	return user
}

// Token reads the token from the header "Authorization: Bearer TOKEN".
func Token(r *http.Request) string {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return ""
	}
	return token
}

func refuse(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
