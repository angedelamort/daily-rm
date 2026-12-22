// Package auth handles browser sessions and tablet device tokens.
package auth

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"news-reader/model"
	"news-reader/store"
)

const cookieName = "daily_session"

// Service issues sessions and checks device tokens.
type Service struct {
	store *store.Store
}

// New creates an auth service.
func New(st *store.Store) *Service { return &Service{store: st} }

// Bootstrap creates the first admin account.
func (s *Service) Bootstrap(user, pass string) error {
	n, err := s.store.CountUsers()
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	if user == "" {
		user = "admin"
	}
	if pass == "" {
		pass = "admin"
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.store.CreateUser(user, string(hash))
}

// Login checks a password and sets a session cookie.
func (s *Service) Login(w http.ResponseWriter, username, password string) error {
	hash, err := s.store.UserHash(username)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return bcrypt.ErrMismatchedHashAndPassword
	}
	tok, err := randomToken(24)
	if err != nil {
		return err
	}
	if err := s.store.PutSession(tok, username, 30*24*time.Hour); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    tok,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   30 * 24 * 3600,
	})
	return nil
}

// Logout clears the session cookie.
func (s *Service) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		_ = s.store.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1})
}

// User returns the logged-in browser user.
func (s *Service) User(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil || c.Value == "" {
		return ""
	}
	u, err := s.store.SessionUser(c.Value)
	if err != nil {
		return ""
	}
	return u
}

// Device returns the tablet bound to the Authorization bearer token.
func (s *Service) Device(r *http.Request) (model.Device, bool) {
	tok := bearer(r)
	if tok == "" {
		return model.Device{}, false
	}
	d, err := s.store.DeviceByToken(tok)
	if err != nil {
		return model.Device{}, false
	}
	return d, true
}

// RequireUser wraps a handler with browser login.
func (s *Service) RequireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.User(r) == "" {
			http.Error(w, `{"error":"login required"}`, http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

// RequireUserOrDevice allows either a browser session or a tablet token.
func (s *Service) RequireUserOrDevice(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.User(r) != "" {
			next(w, r)
			return
		}
		if _, ok := s.Device(r); ok {
			next(w, r)
			return
		}
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
	}
}

// RequireDevice requires a tablet token.
func (s *Service) RequireDevice(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.Device(r); !ok {
			http.Error(w, `{"error":"device token required"}`, http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(strings.ToLower(h), "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	if t := r.URL.Query().Get("token"); t != "" {
		return t
	}
	return ""
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
