package server

import (
	"crypto/subtle"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"mac-monitor/internal/auth"
)

const sessionCookie = "mac_monitor_session"

// loginFailureDelay is added to every failed login. Logins are serialized, so
// together with the hash cost this caps guessing at about one per second.
var loginFailureDelay = time.Second

var loginMu sync.Mutex

// requireAuth lets requests from this Mac through and requires a session
// cookie from anywhere else. Static files stay public so the login page can
// load; they contain no data.
func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/api/session" && !s.authorized(r) {
			http.Error(w, "login required", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authorized(r *http.Request) bool {
	if isLocal(r) {
		return true
	}
	hash := s.settings.Load().PasswordHash
	if hash == "" {
		return false
	}
	c, err := r.Cookie(sessionCookie)
	return err == nil && subtle.ConstantTimeCompare([]byte(c.Value), []byte(auth.SessionToken(hash))) == 1
}

// isLocal reports whether r comes from this Mac and was addressed to a
// loopback name. Checking Host defeats DNS rebinding, where a web page points
// its own domain at 127.0.0.1 to reach us as a "same-origin" site.
func isLocal(r *http.Request) bool {
	addr, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || !isLoopback(addr) {
		return false
	}
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return isLoopback(strings.Trim(host, "[]"))
}

func isLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// handleSession reports whether the caller may use the API: 204 or 401.
func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		http.Error(w, "login required", http.StatusUnauthorized)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleLogin takes {"password": "..."} and sets the session cookie.
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	hash := s.settings.Load().PasswordHash

	loginMu.Lock()
	ok := hash != "" && auth.CheckPassword(hash, body.Password)
	if !ok {
		time.Sleep(loginFailureDelay)
	}
	loginMu.Unlock()

	if !ok {
		http.Error(w, "wrong password", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    auth.SessionToken(hash),
		Path:     "/",
		MaxAge:   int((90 * 24 * time.Hour).Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	w.WriteHeader(http.StatusNoContent)
}
