package handlers

import (
	"strings"
	"testing"
)

// TestMissingRules checks three rules that the API does not have yet, so these
// tests FAIL. Each failure is a bug to report. A test passes once its rule is
// added to the API.
func TestMissingRules(t *testing.T) {
	t.Run("register refuses a name with 1000 letters", func(t *testing.T) {
		body := `{"name":"` + strings.Repeat("a", 1000) + `","email":"asha@example.com","password":"Passw0rd"}`
		checkStatus(t, send(newAPI(t), "POST", "/register", "", body), 400)
	})

	t.Run("new password must be different from the old one", func(t *testing.T) {
		api := newAPI(t)
		token := login(t, api, "member@example.com", password)
		body := `{"old_password":"Passw0rd","new_password":"Passw0rd"}`
		checkStatus(t, send(api, "PUT", "/password", token, body), 400)
	})

	t.Run("login is blocked after 5 wrong passwords", func(t *testing.T) {
		api := newAPI(t)
		wrong := `{"email":"member@example.com","password":"Wrong123"}`
		for range 5 {
			checkStatus(t, send(api, "POST", "/login", "", wrong), 401)
		}
		checkStatus(t, send(api, "POST", "/login", "", wrong), 429)
	})
}
