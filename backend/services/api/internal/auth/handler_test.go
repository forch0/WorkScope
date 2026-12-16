package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"workscope/services/api/internal/users"
)

type fakeServicer struct {
	user users.User
	err  error
}

func (f fakeServicer) Login(_ context.Context, _, _, _ string) (string, users.User, error) {
	return "", f.user, f.err
}
func (f fakeServicer) Logout(_ context.Context, _ string) error { return f.err }
func (f fakeServicer) Authenticate(_ context.Context, _ string) (users.User, error) {
	return f.user, f.err
}

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
})

// RBAC decision table (spec §12.2): required role × caller roles × auth state.
func TestRequireRoleDecisionTable(t *testing.T) {
	admin := users.User{ID: "u1", Roles: []string{"administrator"}}
	viewer := users.User{ID: "u2", Roles: []string{"viewer"}}
	multi := users.User{ID: "u3", Roles: []string{"viewer", "operations_analyst"}}

	cases := []struct {
		name       string
		service    fakeServicer
		required   string
		wantStatus int
	}{
		{"admin reaches admin route", fakeServicer{user: admin}, "administrator", http.StatusOK},
		{"viewer blocked from admin route", fakeServicer{user: viewer}, "administrator", http.StatusForbidden},
		{"multi-role reaches ops route", fakeServicer{user: multi}, "operations_analyst", http.StatusOK},
		{"multi-role blocked from admin", fakeServicer{user: multi}, "administrator", http.StatusForbidden},
		{"expired session rejected", fakeServicer{err: errors.New("expired")}, "viewer", http.StatusUnauthorized},
		{"no roles at all", fakeServicer{user: users.User{ID: "u4"}}, "viewer", http.StatusForbidden},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := RequireAuth(tc.service)(RequireRole(tc.required)(okHandler))
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", "Bearer tok")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestRequireAuthMissingHeader(t *testing.T) {
	h := RequireAuth(fakeServicer{})(okHandler)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestUserInContextAfterAuth(t *testing.T) {
	u := users.User{ID: "u9", Roles: []string{"executive"}}
	var got users.User
	h := RequireAuth(fakeServicer{user: u})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = users.FromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer tok")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if got.ID != "u9" {
		t.Fatalf("expected user u9 in context, got %q", got.ID)
	}
}
