package handlers

import (
	"net/http"

	"go-api-testing/middleware"
)

// ChangePassword handles PUT /password. The user must log in again afterwards.
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	user := middleware.CurrentUser(r)
	if _, ok := h.store.CheckPassword(user.Email, in.OldPassword); !ok {
		writeError(w, http.StatusForbidden, "old password is wrong")
		return
	}
	if !strongPassword(in.NewPassword) {
		writeError(w, http.StatusBadRequest, weakPassword)
		return
	}
	if err := h.store.ChangePassword(user.ID, in.NewPassword); err != nil {
		writeError(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
