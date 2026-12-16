package handlers

import "testing"

func TestLogout(t *testing.T) {
	t.Run("token stops working", func(t *testing.T) {
		api := newAPI(t)
		token := login(t, api, "member@example.com", password)
		checkStatus(t, send(api, "GET", "/profile", token, ""), 200)
		checkStatus(t, send(api, "POST", "/logout", token, ""), 204)
		checkStatus(t, send(api, "GET", "/profile", token, ""), 401)
	})

	t.Run("second logout is refused", func(t *testing.T) {
		api := newAPI(t)
		token := login(t, api, "member@example.com", password)
		checkStatus(t, send(api, "POST", "/logout", token, ""), 204)
		checkStatus(t, send(api, "POST", "/logout", token, ""), 401)
	})

	t.Run("other device stays logged in", func(t *testing.T) {
		api := newAPI(t)
		laptop := login(t, api, "member@example.com", password)
		phone := login(t, api, "member@example.com", password)
		checkStatus(t, send(api, "POST", "/logout", laptop, ""), 204)
		checkStatus(t, send(api, "GET", "/profile", phone, ""), 200)
	})

	t.Run("not logged in", func(t *testing.T) {
		checkStatus(t, send(newAPI(t), "POST", "/logout", "", ""), 401)
	})
}
