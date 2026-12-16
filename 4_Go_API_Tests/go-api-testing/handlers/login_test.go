package handlers

import "testing"

func TestLogin(t *testing.T) {
	api := newAPI(t)

	tests := []struct {
		name string
		body string
		want int
	}{
		{"correct email and password", `{"email":"member@example.com","password":"Passw0rd"}`, 200},
		{"email in capitals", `{"email":"MEMBER@example.com","password":"Passw0rd"}`, 200},
		{"wrong password", `{"email":"member@example.com","password":"Wrong123"}`, 401},
		{"unknown email", `{"email":"nobody@example.com","password":"Passw0rd"}`, 401},
		{"empty password", `{"email":"member@example.com","password":""}`, 401},
		{"empty email", `{"email":"","password":"Passw0rd"}`, 401},
		{"body is not JSON", `{"email":`, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(api, "POST", "/login", "", tt.body)
			checkStatus(t, rec, tt.want)
			if _, hasToken := readBody(t, rec)["token"]; hasToken != (tt.want == 200) {
				t.Errorf("token in the answer: %v", hasToken)
			}
		})
	}

	t.Run("GET is not allowed", func(t *testing.T) {
		checkStatus(t, send(api, "GET", "/login", "", ""), 405)
	})
}
