package handlers

import (
	"strings"
	"testing"
)

func TestRegister(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"valid user", `{"name":"Asha","email":"asha@example.com","password":"Passw0rd"}`, 201},
		{"empty name", `{"name":"","email":"asha@example.com","password":"Passw0rd"}`, 400},
		{"empty email", `{"name":"Asha","email":"","password":"Passw0rd"}`, 400},
		{"invalid email", `{"name":"Asha","email":"asha","password":"Passw0rd"}`, 400},
		{"email already used", `{"name":"Asha","email":"member@example.com","password":"Passw0rd"}`, 409},
		{"email already used, in capitals", `{"name":"Asha","email":"MEMBER@example.com","password":"Passw0rd"}`, 409},
		{"empty password", `{"name":"Asha","email":"asha@example.com","password":""}`, 400},
		{"password too short", `{"name":"Asha","email":"asha@example.com","password":"Pass1"}`, 400},
		{"password without a number", `{"name":"Asha","email":"asha@example.com","password":"Password"}`, 400},
		{"password without a capital", `{"name":"Asha","email":"asha@example.com","password":"passw0rd"}`, 400},
		{"body is not JSON", `{"name":`, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkStatus(t, send(newAPI(t), "POST", "/register", "", tt.body), tt.want)
		})
	}

	t.Run("new user can log in", func(t *testing.T) {
		api := newAPI(t)
		checkStatus(t, send(api, "POST", "/register", "", tests[0].body), 201)
		login(t, api, "asha@example.com", password)
	})

	t.Run("nobody can register as admin", func(t *testing.T) {
		body := `{"name":"Asha","email":"asha@example.com","password":"Passw0rd","role":"admin"}`
		rec := send(newAPI(t), "POST", "/register", "", body)
		checkStatus(t, rec, 201)
		if role := readBody(t, rec)["role"]; role != "member" {
			t.Errorf("got role %v, want member", role)
		}
	})

	t.Run("answer does not contain the password", func(t *testing.T) {
		rec := send(newAPI(t), "POST", "/register", "", tests[0].body)
		checkStatus(t, rec, 201)
		if strings.Contains(rec.Body.String(), password) {
			t.Errorf("password is in the answer: %s", rec.Body)
		}
	})
}
