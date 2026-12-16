package auth

import (
	"context"
	"testing"
	"time"

	"workscope/services/api/internal/users"
)

type fakeUserStore struct {
	user users.User
	hash string
	err  error
}

func (f fakeUserStore) ByEmail(_ context.Context, _, _ string) (users.User, string, error) {
	return f.user, f.hash, f.err
}
func (f fakeUserStore) ByID(_ context.Context, _ string) (users.User, error) {
	return f.user, f.err
}

type fakeSessionStore struct {
	sessions map[string]Session
}

func newFakeSessions() *fakeSessionStore {
	return &fakeSessionStore{sessions: map[string]Session{}}
}
func (f *fakeSessionStore) Create(_ context.Context, tokenHash, userID, orgID string, expiresAt time.Time) error {
	f.sessions[tokenHash] = Session{UserID: userID, OrganisationID: orgID, ExpiresAt: expiresAt}
	return nil
}
func (f *fakeSessionStore) Lookup(_ context.Context, tokenHash string) (Session, error) {
	s, ok := f.sessions[tokenHash]
	if !ok {
		return Session{}, ErrInvalidSession
	}
	return s, nil
}
func (f *fakeSessionStore) Revoke(_ context.Context, tokenHash string) error {
	delete(f.sessions, tokenHash)
	return nil
}

func activeUser() users.User {
	return users.User{ID: "u1", OrganisationID: "o1", Email: "a@b.c",
		DisplayName: "A", Status: "active", Roles: []string{"administrator"}}
}

func TestHashPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("correct horse")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if hash == "correct horse" {
		t.Fatal("hash must not equal plaintext")
	}
}

func TestLoginSuccess(t *testing.T) {
	hash, _ := HashPassword("pw12345")
	svc := NewService(fakeUserStore{user: activeUser(), hash: hash},
		newFakeSessions(), nil, time.Hour)

	token, u, err := svc.Login(context.Background(), "acme", "a@b.c", "pw12345")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if token == "" || u.ID != "u1" {
		t.Fatalf("expected token + user, got %q %v", token, u)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	hash, _ := HashPassword("pw12345")
	svc := NewService(fakeUserStore{user: activeUser(), hash: hash},
		newFakeSessions(), nil, time.Hour)
	if _, _, err := svc.Login(context.Background(), "acme", "a@b.c", "wrong"); err == nil {
		t.Fatal("expected invalid credentials")
	}
}

func TestLoginDisabledAccount(t *testing.T) {
	u := activeUser()
	u.Status = "disabled"
	hash, _ := HashPassword("pw12345")
	svc := NewService(fakeUserStore{user: u, hash: hash},
		newFakeSessions(), nil, time.Hour)
	if _, _, err := svc.Login(context.Background(), "acme", "a@b.c", "pw12345"); err == nil {
		t.Fatal("expected inactive account error")
	}
}

func TestAuthenticateAndLogout(t *testing.T) {
	sessions := newFakeSessions()
	svc := NewService(fakeUserStore{user: activeUser()}, sessions, nil, time.Hour)
	ctx := context.Background()

	sessions.sessions[hashToken("real-token")] = Session{UserID: "u1",
		OrganisationID: "o1", ExpiresAt: time.Now().Add(time.Hour)}

	u, err := svc.Authenticate(ctx, "real-token")
	if err != nil || u.ID != "u1" {
		t.Fatalf("authenticate: %v %v", u, err)
	}

	if err := svc.Logout(ctx, "real-token"); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := svc.Authenticate(ctx, "real-token"); err == nil {
		t.Fatal("expected invalid session after logout")
	}
}

func TestAuthenticateExpired(t *testing.T) {
	sessions := newFakeSessions()
	svc := NewService(fakeUserStore{user: activeUser()}, sessions, nil, time.Hour)
	sessions.sessions[hashToken("dead")] = Session{UserID: "u1",
		ExpiresAt: time.Now().Add(-time.Minute)}
	if _, err := svc.Authenticate(context.Background(), "dead"); err == nil {
		t.Fatal("expected expired session rejection")
	}
}
