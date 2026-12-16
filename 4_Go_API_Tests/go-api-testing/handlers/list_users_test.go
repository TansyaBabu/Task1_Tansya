package handlers

import (
	"encoding/json"
	"testing"
)

func TestListUsers(t *testing.T) {
	api := newAPI(t)

	t.Run("admin sees all users", func(t *testing.T) {
		rec := send(api, "GET", "/admin/users", login(t, api, "admin@example.com", password), "")
		checkStatus(t, rec, 200)
		var users []map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &users); err != nil {
			t.Fatal(err)
		}
		if len(users) != 2 {
			t.Errorf("got %d users, want 2", len(users))
		}
	})

	t.Run("member is refused", func(t *testing.T) {
		checkStatus(t, send(api, "GET", "/admin/users", login(t, api, "member@example.com", password), ""), 403)
	})

	t.Run("not logged in", func(t *testing.T) {
		checkStatus(t, send(api, "GET", "/admin/users", "", ""), 401)
	})
}
