package handlers

import "net/http"

// Login handles POST /login and returns a token.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if !readJSON(w, r, &in) {
		return
	}
	user, ok := h.store.CheckPassword(in.Email, in.Password)
	if !ok {
		// One message for both cases, so nobody can find out which emails exist.
		writeError(w, http.StatusUnauthorized, "email or password is wrong")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": h.store.StartSession(user.ID)})
}
