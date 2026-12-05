package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/app/interview-prep/internal/core/httpx"
)

const SessionCookie = "session"

type ctxKey struct{}

// CurrentUser is the signed-in user of an authenticated request.
func CurrentUser(r *http.Request) domain.User {
	u, _ := r.Context().Value(ctxKey{}).(domain.User)
	return u
}

// publicRoutes need no session.
var publicRoutes = map[string]bool{
	"GET /api/health":       true,
	"GET /api/auth/config":  true,
	"POST /api/auth/login":  true,
	"POST /api/auth/signup": true,
}

// allowedWhileForced are the only routes a user with a temporary password may call.
var allowedWhileForced = map[string]bool{
	"GET /api/auth/me":        true,
	"POST /api/auth/logout":   true,
	"POST /api/auth/password": true,
}

// Protect requires a session on every route except the public ones, restricts /api/admin to admins,
// and refuses cross-origin state-changing requests.
func Protect(sessionUser func(context.Context, string) (domain.User, error), next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route := r.Method + " " + r.URL.Path
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if origin := r.Header.Get("Origin"); origin != "" && !sameHost(origin, r.Host) && !sameHost(origin, r.Header.Get("X-Forwarded-Host")) {
				httpx.JSON(w, http.StatusForbidden, map[string]string{"error": "cross-origin request refused"})
				return
			}
		}
		if publicRoutes[route] {
			next.ServeHTTP(w, r)
			return
		}
		c, err := r.Cookie(SessionCookie)
		if err != nil {
			httpx.JSON(w, http.StatusUnauthorized, map[string]string{"error": "not signed in"})
			return
		}
		u, err := sessionUser(r.Context(), c.Value)
		if err != nil {
			if !errors.Is(err, domain.ErrNotFound) {
				log.Printf("session: %v", err)
			}
			httpx.JSON(w, http.StatusUnauthorized, map[string]string{"error": "not signed in"})
			return
		}
		if u.MustChangePassword && !allowedWhileForced[route] {
			httpx.JSON(w, http.StatusForbidden, map[string]string{"error": "password change required"})
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/admin/") && u.Role != "admin" {
			httpx.JSON(w, http.StatusForbidden, map[string]string{"error": "admins only"})
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
	})
}

func sameHost(origin, host string) bool {
	i := strings.Index(origin, "://")
	return i >= 0 && origin[i+3:] == host
}
