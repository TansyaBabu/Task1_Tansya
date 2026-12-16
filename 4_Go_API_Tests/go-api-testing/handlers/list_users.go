package handlers

import "net/http"

// ListUsers handles GET /admin/users. Only an admin gets this far.
func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.Users())
}
