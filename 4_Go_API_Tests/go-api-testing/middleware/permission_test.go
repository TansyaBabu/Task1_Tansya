package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"go-api-testing/store"
)

func TestMain(m *testing.M) {
	store.Iterations = 1 // keep the tests fast
	os.Exit(m.Run())
}

func TestPermission(t *testing.T) {
	s := store.New()
	tokens := map[string]string{"nobody": "", "made-up": "not-a-real-token"}
	for _, role := range []string{store.RoleAdmin, store.RoleMember} {
		u, err := s.AddUser("Test", role+"@example.com", "Passw0rd", role)
		if err != nil {
			t.Fatal(err)
		}
		tokens[role] = s.StartSession(u.ID)
	}

	ok := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }
	loginOnly := RequireLogin(s, ok)
	adminOnly := RequireRole(s, store.RoleAdmin, ok)

	tests := []struct {
		name  string
		check http.HandlerFunc
		user  string
		want  int
	}{
		{"login page: admin is allowed", loginOnly, "admin", 200},
		{"login page: member is allowed", loginOnly, "member", 200},
		{"login page: no token", loginOnly, "nobody", 401},
		{"login page: made-up token", loginOnly, "made-up", 401},
		{"admin page: admin is allowed", adminOnly, "admin", 200},
		{"admin page: member is refused", adminOnly, "member", 403},
		{"admin page: no token", adminOnly, "nobody", 401},
		{"admin page: made-up token", adminOnly, "made-up", 401},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if token := tokens[tt.user]; token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			rec := httptest.NewRecorder()
			tt.check(rec, req)
			if rec.Code != tt.want {
				t.Errorf("got %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
