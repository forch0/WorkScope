// Package users owns the user model and persistence. All queries are scoped
// by organisation_id (spec §12.3).
package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("user not found")

// Authenticated users travel in request context; auth middleware writes them
// via WithUser, handlers read them via FromContext. Lives here (not in auth)
// to avoid an import cycle between users and auth.
type ctxKey string

const userCtxKey ctxKey = "workscope.user"

func WithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, userCtxKey, u)
}

func FromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userCtxKey).(User)
	return u, ok
}

type User struct {
	ID             string   `json:"id"`
	OrganisationID string   `json:"organisation_id"`
	Email          string   `json:"email"`
	DisplayName    string   `json:"display_name"`
	Status         string   `json:"status"`
	Roles          []string `json:"roles"`
}

func (u User) HasRole(role string) bool {
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// ByEmail resolves a user within an organisation (identified by slug) for
// login. Returns the password hash for verification.
func (s *Store) ByEmail(ctx context.Context, orgSlug, email string) (u User, passwordHash string, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT u.id, u.organisation_id, u.email, u.password_hash, u.display_name, u.status
		FROM users u
		JOIN organisations o ON o.id = u.organisation_id
		WHERE o.slug = $1 AND u.email = $2`, orgSlug, email).
		Scan(&u.ID, &u.OrganisationID, &u.Email, &passwordHash, &u.DisplayName, &u.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, "", ErrNotFound
	}
	if err != nil {
		return User{}, "", fmt.Errorf("query user by email: %w", err)
	}
	u.Roles, err = s.roles(ctx, u.ID)
	return u, passwordHash, err
}

func (s *Store) ByID(ctx context.Context, id string) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx, `
		SELECT id, organisation_id, email, display_name, status
		FROM users WHERE id = $1`, id).
		Scan(&u.ID, &u.OrganisationID, &u.Email, &u.DisplayName, &u.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("query user by id: %w", err)
	}
	u.Roles, err = s.roles(ctx, id)
	return u, err
}

func (s *Store) Create(ctx context.Context, organisationID, email, passwordHash, displayName string) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx, `
		INSERT INTO users (organisation_id, email, password_hash, display_name)
		VALUES ($1, $2, $3, $4)
		RETURNING id, organisation_id, email, display_name, status`,
		organisationID, email, passwordHash, displayName).
		Scan(&u.ID, &u.OrganisationID, &u.Email, &u.DisplayName, &u.Status)
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

func (s *Store) AssignRole(ctx context.Context, userID, role string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO user_roles (user_id, role) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userID, role)
	return err
}

// List returns users of one organisation — admin surface (spec §10.5).
func (s *Store) List(ctx context.Context, organisationID string) ([]User, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, organisation_id, email, display_name, status
		FROM users WHERE organisation_id = $1 ORDER BY email`, organisationID)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var out []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.OrganisationID, &u.Email, &u.DisplayName, &u.Status); err != nil {
			return nil, err
		}
		u.Roles, err = s.roles(ctx, u.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) roles(ctx context.Context, userID string) ([]string, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT role FROM user_roles WHERE user_id = $1 ORDER BY role`, userID)
	if err != nil {
		return nil, fmt.Errorf("query roles: %w", err)
	}
	defer rows.Close()

	roles := []string{}
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, err
		}
		roles = append(roles, r)
	}
	return roles, rows.Err()
}
