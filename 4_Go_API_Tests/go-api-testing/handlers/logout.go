package handlers

import (
	"net/http"

	"go-api-testing/middleware"
)

// Logout handles POST /logout. The token stops working.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	h.store.EndSession(middleware.Token(r))
	w.WriteHeader(http.StatusNoContent)
}
