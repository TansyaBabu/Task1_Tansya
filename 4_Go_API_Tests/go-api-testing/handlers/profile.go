package handlers

import (
	"net/http"

	"go-api-testing/middleware"
)

// Profile handles GET /profile: the details of the logged-in user.
func (h *Handler) Profile(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, middleware.CurrentUser(r))
}
