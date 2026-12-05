package auth

import (
	"errors"
	"net"
	"net/http"

	"github.com/app/interview-prep/internal/core/domain"
	"github.com/app/interview-prep/internal/core/httpx"
	"github.com/app/interview-prep/internal/core/middleware"
)

type handler struct {
	service *Service
}

func RegisterRoutes(mux *http.ServeMux, service *Service) {
	a := &handler{service: service}
	mux.HandleFunc("GET /api/auth/config", a.authConfig)
	mux.HandleFunc("POST /api/auth/signup", a.signup)
	mux.HandleFunc("POST /api/auth/login", a.login)
	mux.HandleFunc("POST /api/auth/logout", a.logout)
	mux.HandleFunc("GET /api/auth/me", a.me)
	mux.HandleFunc("POST /api/auth/password", a.changePassword)
	mux.HandleFunc("GET /api/admin/users", a.adminListUsers)
	mux.HandleFunc("POST /api/admin/users/{id}/reset-password", a.adminResetPassword)
	mux.HandleFunc("GET /api/admin/settings", a.adminGetSettings)
	mux.HandleFunc("PUT /api/admin/settings", a.adminSetSettings)
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a *handler) startSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	token, expires, err := a.service.startSession(r.Context(), userID)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: middleware.SessionCookie, Value: token, Path: "/", Expires: expires,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: isHTTPS(r),
	})
	return nil
}

func (a *handler) authConfig(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]bool{"signupEnabled": a.service.SignupEnabled(r.Context())})
}

func (a *handler) signup(w http.ResponseWriter, r *http.Request) {
	if !a.service.SignupEnabled(r.Context()) {
		httpx.JSON(w, http.StatusForbidden, map[string]string{"error": "sign-up is closed"})
		return
	}
	var in credentials
	if !httpx.Decode(w, r, &in) {
		return
	}
	user, err := a.service.signup(r.Context(), in.Username, in.Password)
	if errors.Is(err, domain.ErrDuplicate) {
		httpx.JSON(w, http.StatusConflict, map[string]string{"error": "this username is taken"})
		return
	}
	if err != nil {
		httpx.Fail(w, err, "create user")
		return
	}
	if err := a.startSession(w, r, user.ID); err != nil {
		httpx.Fail(w, err, "start session")
		return
	}
	httpx.JSON(w, http.StatusCreated, user)
}

func (a *handler) login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !httpx.Decode(w, r, &in) {
		return
	}
	user, err := a.service.login(r.Context(), in.Username, in.Password, clientIP(r))
	switch {
	case errors.Is(err, errLoginLocked):
		httpx.JSON(w, http.StatusTooManyRequests, map[string]string{"error": err.Error()})
		return
	case errors.Is(err, errBadCredentials):
		httpx.JSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	case err != nil:
		httpx.Fail(w, err, "login")
		return
	}
	if err := a.startSession(w, r, user.ID); err != nil {
		httpx.Fail(w, err, "start session")
		return
	}
	httpx.JSON(w, http.StatusOK, user)
}

func (a *handler) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(middleware.SessionCookie); err == nil {
		a.service.logout(r.Context(), c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: middleware.SessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(http.StatusNoContent)
}

func (a *handler) me(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, middleware.CurrentUser(r))
}

func (a *handler) changePassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	var token *string
	if c, err := r.Cookie(middleware.SessionCookie); err == nil {
		token = &c.Value
	}
	err := a.service.changePassword(r.Context(), middleware.CurrentUser(r).ID, in.Current, in.New, token)
	if errors.Is(err, errWrongPassword) {
		httpx.JSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		httpx.Fail(w, err, "change password")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *handler) adminListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := a.service.listUsers(r.Context())
	if err != nil {
		httpx.Fail(w, err, "list users")
		return
	}
	httpx.JSON(w, http.StatusOK, users)
}

func (a *handler) adminResetPassword(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r, "id")
	if !ok {
		return
	}
	password, err := a.service.resetPassword(r.Context(), id)
	if err != nil {
		httpx.Fail(w, err, "reset password")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"password": password})
}

func (a *handler) adminGetSettings(w http.ResponseWriter, r *http.Request) {
	a.authConfig(w, r)
}

func (a *handler) adminSetSettings(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SignupEnabled bool `json:"signupEnabled"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	if err := a.service.setSignupEnabled(r.Context(), in.SignupEnabled); err != nil {
		httpx.Fail(w, err, "set setting")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"signupEnabled": in.SignupEnabled})
}
