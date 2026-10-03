package server

import (
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func TestApplyClosesConnectionsAndPort(t *testing.T) {
	srv, _ := newTestServer(t)
	port := freePort(t)
	t.Cleanup(func() { srv.Apply(Settings{}) })
	if err := srv.Apply(Settings{Port: port, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	url := fmt.Sprintf("ws://localhost:%d/api/live", port)
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	// A cross-origin page must not be able to read the live stream.
	if _, resp, err := websocket.DefaultDialer.Dial(url, http.Header{"Origin": {"https://evil.example"}}); err == nil || resp == nil || resp.StatusCode != 403 {
		t.Errorf("cross-origin websocket: got %v", err)
	}

	if err := srv.Apply(Settings{Port: port}); err != nil {
		t.Fatal(err)
	}
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, _, err := conn.ReadMessage(); err == nil {
		t.Error("websocket still open after disabling the server")
	} else if ne, ok := err.(net.Error); ok && ne.Timeout() {
		t.Error("websocket not closed after disabling the server")
	}
	if c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
		c.Close()
		t.Error("port still open after disabling the server")
	}
}
