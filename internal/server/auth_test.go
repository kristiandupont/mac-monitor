package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mac-monitor/internal/auth"
)

// serve sends a request through the full handler chain, including auth.
// httptest requests come from 192.0.2.1 (another device) for example.com.
func serve(srv *Server, req *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	srv.requireAuth(srv.mux).ServeHTTP(w, req)
	return w
}

func local(req *http.Request) *http.Request {
	req.RemoteAddr = "127.0.0.1:50000"
	req.Host = "localhost:8080"
	return req
}

func TestAccessRules(t *testing.T) {
	srv, _ := newTestServer(t)
	for _, tc := range []struct {
		name       string
		remoteAddr string
		host       string
		want       int
	}{
		{"local", "127.0.0.1:1", "localhost:8080", 200},
		{"local IPv6", "[::1]:1", "[::1]:8080", 200},
		{"vite proxy", "127.0.0.1:1", "localhost:5173", 200},
		{"DNS rebinding", "127.0.0.1:1", "evil.example:8080", 401},
		{"other device", "192.168.1.20:1", "localhost:8080", 401},
	} {
		req := httptest.NewRequest("GET", "/api/config", nil)
		req.RemoteAddr, req.Host = tc.remoteAddr, tc.host
		if code := serve(srv, req).Code; code != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, code, tc.want)
		}
	}

	// The page itself must load so other devices can show the login form.
	if code := serve(srv, httptest.NewRequest("GET", "/", nil)).Code; code == 401 {
		t.Error("static files should not require login")
	}
}

func TestLogin(t *testing.T) {
	loginFailureDelay = 0
	srv, _ := newTestServer(t)
	login := func(password string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/session", strings.NewReader(`{"password":"`+password+`"}`))
		req.Header.Set("Content-Type", "application/json")
		return serve(srv, req)
	}
	withCookies := func(req *http.Request, w *httptest.ResponseRecorder) *http.Request {
		for _, c := range w.Result().Cookies() {
			req.AddCookie(c)
		}
		return req
	}

	if code := login("").Code; code != 401 {
		t.Errorf("login without a password configured: got %d", code)
	}

	hash, err := auth.HashPassword("hunter22")
	if err != nil {
		t.Fatal(err)
	}
	srv.settings.Store(&Settings{Remote: true, PasswordHash: hash})

	if code := serve(srv, httptest.NewRequest("GET", "/api/session", nil)).Code; code != 401 {
		t.Errorf("session before login: got %d", code)
	}
	if w := login("wrong"); w.Code != 401 || len(w.Result().Cookies()) != 0 {
		t.Errorf("wrong password: got %d, cookies %v", w.Code, w.Result().Cookies())
	}
	ok := login("hunter22")
	if ok.Code != 204 {
		t.Fatalf("login: got %d", ok.Code)
	}
	for _, path := range []string{"/api/session", "/api/processes"} {
		req := withCookies(httptest.NewRequest("GET", path, nil), ok)
		if code := serve(srv, req).Code; code/100 != 2 {
			t.Errorf("%s with session: got %d", path, code)
		}
	}

	newHash, err := auth.HashPassword("hunter22")
	if err != nil {
		t.Fatal(err)
	}
	srv.settings.Store(&Settings{Remote: true, PasswordHash: newHash})
	if code := serve(srv, withCookies(httptest.NewRequest("GET", "/api/config", nil), ok)).Code; code != 401 {
		t.Errorf("old session after password change: got %d", code)
	}
}
