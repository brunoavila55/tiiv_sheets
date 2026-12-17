// Package auth implementa login por senha única + cookie assinado (HMAC-SHA256).
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const CookieName = "tiiv_session"
const ttl = 7 * 24 * time.Hour

type Auth struct {
	password []byte
	secret   []byte
	secure   bool

	mu       sync.Mutex
	failures map[string][]time.Time
}

func New(password, secret string, secure bool) *Auth {
	return &Auth{password: []byte(password), secret: []byte(secret), secure: secure, failures: map[string][]time.Time{}}
}

func (a *Auth) sign(payload string) string {
	m := hmac.New(sha256.New, a.secret)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (a *Auth) token() string {
	exp := strconv.FormatInt(time.Now().Add(ttl).Unix(), 10)
	return exp + "." + a.sign(exp)
}

func (a *Auth) valid(tok string) bool {
	exp, sig, ok := strings.Cut(tok, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(a.sign(exp))) {
		return false
	}
	n, err := strconv.ParseInt(exp, 10, 64)
	return err == nil && time.Now().Unix() < n
}

// Authenticated diz se a requisição tem sessão válida.
func (a *Auth) Authenticated(r *http.Request) bool {
	c, err := r.Cookie(CookieName)
	return err == nil && a.valid(c.Value)
}

func clientIP(r *http.Request) string {
	if f := r.Header.Get("X-Forwarded-For"); f != "" {
		parts := strings.Split(f, ",")
		return strings.TrimSpace(parts[len(parts)-1]) // último salto = IP visto pelo Caddy
	}
	host := r.RemoteAddr
	if i := strings.LastIndex(host, ":"); i > 0 {
		host = host[:i]
	}
	return host
}

// TooManyAttempts limita a 10 tentativas erradas por IP a cada 15 minutos.
func (a *Auth) TooManyAttempts(r *http.Request) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	ip := clientIP(r)
	cut := time.Now().Add(-15 * time.Minute)
	keep := a.failures[ip][:0]
	for _, t := range a.failures[ip] {
		if t.After(cut) {
			keep = append(keep, t)
		}
	}
	a.failures[ip] = keep
	return len(keep) >= 10
}

// Login confere a senha e grava o cookie.
func (a *Auth) Login(w http.ResponseWriter, r *http.Request, password string) bool {
	if subtle.ConstantTimeCompare([]byte(password), a.password) != 1 {
		a.mu.Lock()
		ip := clientIP(r)
		a.failures[ip] = append(a.failures[ip], time.Now())
		a.mu.Unlock()
		return false
	}
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: a.token(), Path: "/", HttpOnly: true,
		Secure: a.secure, SameSite: http.SameSiteLaxMode, MaxAge: int(ttl.Seconds()),
	})
	return true
}

func (a *Auth) Logout(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "", Path: "/", HttpOnly: true, Secure: a.secure, MaxAge: -1})
}

// Require protege um handler.
func (a *Auth) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.Authenticated(r) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"faça login"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}
