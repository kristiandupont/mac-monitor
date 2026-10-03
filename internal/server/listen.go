package server

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"
)

// Settings controls whether, and to whom, the dashboard is served.
type Settings struct {
	Port    int
	Enabled bool
	// Listen on all interfaces rather than only loopback. Ignored without a
	// PasswordHash; requests from other devices must log in.
	Remote       bool
	PasswordHash string
}

// Apply stops serving and, if s.Enabled, listens again with the new settings.
// Open connections, including WebSockets, are closed so that revoking access
// takes effect immediately.
func (s *Server) Apply(settings Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stop()
	s.settings.Store(&settings)
	if !settings.Enabled {
		return nil
	}

	// Both loopback addresses, since "localhost" may resolve to either.
	hosts := []string{"127.0.0.1", "::1"}
	if settings.Remote && settings.PasswordHash != "" {
		hosts = []string{""}
	}
	var listeners []net.Listener
	for _, host := range hosts {
		ln, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(settings.Port)))
		if err != nil {
			if host == "::1" {
				continue // IPv6 may be disabled
			}
			for _, l := range listeners {
				l.Close()
			}
			return err
		}
		listeners = append(listeners, ln)
	}

	// WebSocket handlers end when their request context does. Shutdown
	// doesn't track hijacked connections, so it cancels the base context.
	ctx, cancel := context.WithCancel(context.Background())
	srv := &http.Server{
		Handler:     s.requireAuth(s.mux),
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	srv.RegisterOnShutdown(cancel)
	for _, ln := range listeners {
		go func() {
			if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
				log.Printf("server: %v", err)
			}
		}()
	}
	s.http = srv
	return nil
}

func (s *Server) stop() {
	if s.http == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := s.http.Shutdown(ctx); err != nil {
		s.http.Close()
	}
	s.http = nil
}
