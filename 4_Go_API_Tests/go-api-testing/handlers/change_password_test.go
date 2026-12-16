package handlers

import "testing"

func TestChangePassword(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"correct old password", `{"old_password":"Passw0rd","new_password":"NewPass123"}`, 204},
		{"wrong old password", `{"old_password":"Wrong123","new_password":"NewPass123"}`, 403},
		{"new password is weak", `{"old_password":"Passw0rd","new_password":"abc"}`, 400},
		{"new password is empty", `{"old_password":"Passw0rd","new_password":""}`, 400},
		{"body is not JSON", `{"old_password":`, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newAPI(t)
			token := login(t, api, "member@example.com", password)
			checkStatus(t, send(api, "PUT", "/password", token, tt.body), tt.want)

			if tt.want == 204 {
				login(t, api, "member@example.com", "NewPass123")
				old := `{"email":"member@example.com","password":"Passw0rd"}`
				checkStatus(t, send(api, "POST", "/login", "", old), 401)
				checkStatus(t, send(api, "GET", "/profile", token, ""), 401) // must log in again
			} else {
				login(t, api, "member@example.com", password) // nothing changed
			}
		})
	}

	t.Run("not logged in", func(t *testing.T) {
		checkStatus(t, send(newAPI(t), "PUT", "/password", "", tests[0].body), 401)
	})
}
