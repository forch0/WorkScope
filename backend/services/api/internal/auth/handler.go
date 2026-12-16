package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"workscope/services/api/internal/platform/httpx"
	"workscope/services/api/internal/users"
)

// Servicer is the surface HTTP handlers need — *Service satisfies it; tests
// use fakes.
type Servicer interface {
	Login(ctx context.Context, orgSlug, email, password string) (string, users.User, error)
	Logout(ctx context.Context, token string) error
	Authenticate(ctx context.Context, token string) (users.User, error)
}

type Handler struct {
	auth Servicer
}

func NewHandler(auth Servicer) *Handler {
	return &Handler{auth: auth}
}

type loginRequest struct {
	Organisation string `json:"organisation"`
	Email        string `json:"email"`
	Password     string `json:"password"`
}

type loginResponse struct {
	Token     string     `json:"token"`
	ExpiresAt time.Time  `json:"expires_at"`
	User      users.User `json:"user"`
}

func (h *Handler) Login(sessionTTL time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req loginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.Error(w, http.StatusBadRequest, "invalid_body", "request body must be JSON")
			return
		}
		if req.Organisation == "" || req.Email == "" || req.Password == "" {
			httpx.Error(w, http.StatusBadRequest, "validation_failed",
				"organisation, email and password are required")
			return
		}

		token, u, err := h.auth.Login(r.Context(), req.Organisation, req.Email, req.Password)
		if err != nil {
			// Deliberately uniform response — no account enumeration.
			httpx.Error(w, http.StatusUnauthorized, "invalid_credentials", "invalid credentials")
			return
		}
		httpx.JSON(w, http.StatusOK, loginResponse{
			Token:     token,
			ExpiresAt: time.Now().Add(sessionTTL),
			User:      u,
		})
	}
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.auth.Logout(r.Context(), bearerToken(r)); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "logout_failed", "could not end session")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	httpx.JSON(w, http.StatusOK, u)
}

// RequireAuth resolves the bearer token and puts the user in context.
func RequireAuth(auth Servicer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := bearerToken(r)
			if token == "" {
				httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "missing bearer token")
				return
			}
			u, err := auth.Authenticate(r.Context(), token)
			if err != nil {
				httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "session invalid or expired")
				return
			}
			next.ServeHTTP(w, r.WithContext(users.WithUser(r.Context(), u)))
		})
	}
}

// RequireRole enforces RBAC after RequireAuth (spec §12.2).
func RequireRole(role string) func(http.Handler) http.Handler {
	return RequireAnyRole(role)
}

// RequireAnyRole admits the request if the user holds any listed role.
func RequireAnyRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, _ := users.FromContext(r.Context())
			for _, role := range roles {
				if u.HasRole(role) {
					next.ServeHTTP(w, r)
					return
				}
			}
			httpx.Error(w, http.StatusForbidden, "forbidden", "insufficient permissions")
		})
	}
}

func bearerToken(r *http.Request) string {
	const prefix = "Bearer "
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, prefix) {
		return ""
	}
	return strings.TrimPrefix(h, prefix)
}
