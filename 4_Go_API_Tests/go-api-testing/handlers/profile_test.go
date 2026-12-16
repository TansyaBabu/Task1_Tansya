package handlers

import "testing"

func TestProfile(t *testing.T) {
	api := newAPI(t)

	for _, role := range []string{"admin", "member"} {
		t.Run(role+" sees their own details", func(t *testing.T) {
			token := login(t, api, role+"@example.com", password)
			rec := send(api, "GET", "/profile", token, "")
			checkStatus(t, rec, 200)
			if body := readBody(t, rec); body["email"] != role+"@example.com" || body["role"] != role {
				t.Errorf("wrong user: %v", body)
			}
		})
	}

	t.Run("not logged in", func(t *testing.T) {
		checkStatus(t, send(api, "GET", "/profile", "", ""), 401)
	})

	t.Run("made-up token", func(t *testing.T) {
		checkStatus(t, send(api, "GET", "/profile", "abc123", ""), 401)
	})
}
