package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"go-api-testing/store"
)

// Shared by every test file in this folder.

const password = "Passw0rd"

func TestMain(m *testing.M) {
	store.Iterations = 1 // keep the tests fast
	os.Exit(m.Run())
}

// newAPI starts a fresh API with admin@example.com and member@example.com.
func newAPI(t *testing.T) http.Handler {
	t.Helper()
	s := store.New()
	for _, role := range []string{store.RoleAdmin, store.RoleMember} {
		if _, err := s.AddUser("Test "+role, role+"@example.com", password, role); err != nil {
			t.Fatal(err)
		}
	}
	return New(s)
}

// send sends one request. token "" means not logged in.
func send(api http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	return rec
}

// login logs in and returns the token.
func login(t *testing.T, api http.Handler, email, password string) string {
	t.Helper()
	rec := send(api, "POST", "/login", "", `{"email":"`+email+`","password":"`+password+`"}`)
	checkStatus(t, rec, 200)
	token := readBody(t, rec)["token"]
	if token == nil || token == "" {
		t.Fatal("no token in the answer")
	}
	return token.(string)
}

func checkStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		body := rec.Body.String()
		if len(body) > 200 {
			body = body[:200] + "..."
		}
		t.Fatalf("got status %d, want %d, body: %s", rec.Code, want, body)
	}
}

func readBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %s", rec.Body)
	}
	return body
}
