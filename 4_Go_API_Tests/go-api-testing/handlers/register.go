package handlers

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"

	"go-api-testing/store"
)

// Register handles POST /register. A new user is always a member.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Email, Password string }
	if !readJSON(w, r, &in) {
		return
	}
	in.Name, in.Email = strings.TrimSpace(in.Name), strings.TrimSpace(in.Email)
	if in.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if a, err := mail.ParseAddress(in.Email); err != nil || a.Address != in.Email {
		writeError(w, http.StatusBadRequest, "email is not valid")
		return
	}
	if !strongPassword(in.Password) {
		writeError(w, http.StatusBadRequest, weakPassword)
		return
	}
	user, err := h.store.AddUser(in.Name, in.Email, in.Password, store.RoleMember)
	if errors.Is(err, store.ErrEmailTaken) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	writeJSON(w, http.StatusCreated, user)
}
