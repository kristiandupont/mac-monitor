package server

import (
	"context"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"mac-monitor/internal/collector"
	"mac-monitor/internal/storage"

	"github.com/gorilla/websocket"
)

// The default CheckOrigin rejects cross-origin pages. Requests from this Mac
// skip authentication, so without it any web page open in a local browser
// could stream the live metrics.
var upgrader = websocket.Upgrader{}

type wsClient struct {
	send chan *collector.Snapshot
}

type Hub struct {
	mu      sync.Mutex
	clients map[*wsClient]struct{}
	// Sent to clients as they connect, so the dashboard has data right away
	// instead of waiting for the next collection.
	latest *collector.Snapshot
}

func NewHub() *Hub {
	return &Hub{clients: make(map[*wsClient]struct{})}
}

func (h *Hub) add(c *wsClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c] = struct{}{}
	if h.latest != nil {
		select {
		case c.send <- h.latest:
		default:
		}
	}
}

func (h *Hub) remove(c *wsClient) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
}

func (h *Hub) Broadcast(s *collector.Snapshot) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.latest = s
	for c := range h.clients {
		select {
		case c.send <- s:
		default:
		}
	}
}

type Server struct {
	db        *storage.DB
	hub       *Hub
	mux       *http.ServeMux
	retention time.Duration
	alerts    AlertService

	settings atomic.Pointer[Settings] // read by requireAuth on every request
	mu       sync.Mutex               // guards http
	http     *http.Server             // nil while not serving
}

// New creates a server that isn't listening yet; see Apply.
func New(db *storage.DB, hub *Hub, static fs.FS, retention time.Duration, alerts AlertService) *Server {
	s := &Server{db: db, hub: hub, mux: http.NewServeMux(), retention: retention, alerts: alerts}
	s.settings.Store(&Settings{})
	s.mux.HandleFunc("GET /api/session", s.handleSession)
	s.mux.HandleFunc("POST /api/session", s.handleLogin)
	s.mux.HandleFunc("/api/config", s.handleConfig)
	s.mux.HandleFunc("GET /api/alerts", s.handleAlerts)
	s.mux.HandleFunc("PATCH /api/alerts/settings", s.handleAlertSettings)
	s.mux.HandleFunc("POST /api/alerts/test", s.handleAlertTest)
	s.mux.HandleFunc("POST /api/alerts/ignore", s.handleIgnore)
	s.mux.HandleFunc("DELETE /api/alerts/ignore", s.handleUnignore)
	s.mux.HandleFunc("/api/live", s.handleLive)
	s.mux.HandleFunc("/api/history", s.handleHistory)
	s.mux.HandleFunc("/api/latest", s.handleLatest)
	s.mux.HandleFunc("/api/processes", s.handleProcesses)
	s.mux.HandleFunc("POST /api/processes/signal", s.handleSignal)
	s.mux.Handle("/", http.FileServer(http.FS(static)))
	return s
}

func (s *Server) handleLive(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade: %v", err)
		return
	}
	defer conn.Close()

	client := &wsClient{send: make(chan *collector.Snapshot, 16)}
	s.hub.add(client)
	defer s.hub.remove(client)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	go func() {
		defer cancel()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case snap := <-client.send:
			if err := conn.WriteJSON(snap); err != nil {
				return
			}
		}
	}
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	to, _ := strconv.ParseInt(q.Get("to"), 10, 64)
	from, _ := strconv.ParseInt(q.Get("from"), 10, 64)
	if to == 0 {
		to = time.Now().Unix()
	}
	if from == 0 {
		from = to - 3600
	}

	// step > 1 downsamples to one averaged snapshot per step seconds.
	step, _ := strconv.ParseInt(q.Get("step"), 10, 64)

	snaps, err := s.db.QueryDownsampled(from, to, step)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if snaps == nil {
		snaps = []*collector.Snapshot{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(snaps)
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		RetentionSeconds int64 `json:"retention_seconds"`
	}{RetentionSeconds: int64(s.retention / time.Second)})
}

// decodeJSON decodes the request body into v, or writes an error and returns
// false. Requiring a JSON content type means browsers preflight cross-origin
// requests (which we don't allow), so other web pages can't silently POST.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		http.Error(w, "expected application/json", http.StatusUnsupportedMediaType)
		return false
	}
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}

func (s *Server) handleLatest(w http.ResponseWriter, r *http.Request) {
	snap, err := s.db.Latest()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(snap)
}
