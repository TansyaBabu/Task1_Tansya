// Package handlers holds the APIs, one file for each.
package handlers

import (
	"encoding/json"
	"net/http"
	"unicode"

	"go-api-testing/middleware"
	"go-api-testing/store"
)

type Handler struct {
	store *store.Store
}

// New connects each URL to its API.
func New(s *store.Store) http.Handler {
	h := &Handler{store: s}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", h.Register)
	mux.HandleFunc("POST /login", h.Login)
	mux.HandleFunc("POST /logout", middleware.RequireLogin(s, h.Logout))
	mux.HandleFunc("GET /profile", middleware.RequireLogin(s, h.Profile))
	mux.HandleFunc("PUT /password", middleware.RequireLogin(s, h.ChangePassword))
	mux.HandleFunc("GET /admin/users", middleware.RequireRole(s, store.RoleAdmin, h.ListUsers))
	return mux
}

// readJSON reads the body into v, or answers 400 and returns false.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "body must be valid JSON")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// strongPassword: at least 8 characters with a capital, a small letter and a number.
func strongPassword(p string) bool {
	var upper, lower, digit bool
	for _, c := range p {
		upper = upper || unicode.IsUpper(c)
		lower = lower || unicode.IsLower(c)
		digit = digit || unicode.IsDigit(c)
	}
	return len([]rune(p)) >= 8 && upper && lower && digit
}

const weakPassword = "password needs 8 characters with a capital, a small letter and a number"
