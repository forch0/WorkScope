// Package auth implements login/logout/session authentication (opaque,
// DB-checked session tokens — see DECISIONS.md D-009) plus RBAC middleware.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"workscope/services/api/internal/users"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInactiveAccount    = errors.New("account is not active")
	ErrInvalidSession     = errors.New("session invalid or expired")
)

// UserStore is the persistence contract the auth service needs — the real
// implementation is users.Store; tests use fakes.
type UserStore interface {
	ByEmail(ctx context.Context, orgSlug, email string) (users.User, string, error)
	ByID(ctx context.Context, id string) (users.User, error)
}

// SessionStore persists session token hashes.
type SessionStore interface {
	Create(ctx context.Context, tokenHash, userID, organisationID string, expiresAt time.Time) error
	Lookup(ctx context.Context, tokenHash string) (session Session, err error)
	Revoke(ctx context.Context, tokenHash string) error
}

// Auditor records auth events; the audit module provides the real writer.
type Auditor interface {
	Record(ctx context.Context, orgID, actorID, action, resourceType, resourceID string, metadata map[string]any) error
}

type Session struct {
	UserID         string
	OrganisationID string
	ExpiresAt      time.Time
}

type Service struct {
	users    UserStore
	sessions SessionStore
	audit    Auditor // may be nil
	ttl      time.Duration
}

func NewService(users UserStore, sessions SessionStore, audit Auditor, ttl time.Duration) *Service {
	return &Service{users: users, sessions: sessions, audit: audit, ttl: ttl}
}

func (s *Service) Login(ctx context.Context, orgSlug, email, password string) (token string, u users.User, err error) {
	u, hash, err := s.users.ByEmail(ctx, orgSlug, email)
	if err != nil {
		// Compare against a fixed hash so unknown emails don't return faster —
		// constant-shape response avoids user-enumeration timing leaks.
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return "", users.User{}, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return "", users.User{}, ErrInvalidCredentials
	}
	if u.Status != "active" {
		return "", users.User{}, ErrInactiveAccount
	}

	token = newToken()
	if err := s.sessions.Create(ctx, hashToken(token), u.ID, u.OrganisationID,
		time.Now().Add(s.ttl)); err != nil {
		return "", users.User{}, fmt.Errorf("create session: %w", err)
	}
	s.record(ctx, u.OrganisationID, u.ID, "auth.login", "session", "")
	return token, u, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.sessions.Revoke(ctx, hashToken(token))
}

// Authenticate resolves a bearer token to the caller's user.
func (s *Service) Authenticate(ctx context.Context, token string) (users.User, error) {
	sess, err := s.sessions.Lookup(ctx, hashToken(token))
	if err != nil || sess.ExpiresAt.Before(time.Now()) {
		return users.User{}, ErrInvalidSession
	}
	return s.users.ByID(ctx, sess.UserID)
}

func (s *Service) record(ctx context.Context, orgID, actorID, action, rt, rid string) {
	if s.audit != nil {
		_ = s.audit.Record(ctx, orgID, actorID, action, rt, rid, nil)
	}
}

func newToken() string {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err) // crypto/rand failure is unrecoverable
	}
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func HashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(h), err
}

// dummyHash keeps login timing uniform for unknown emails.
var dummyHash = []byte("$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy")
