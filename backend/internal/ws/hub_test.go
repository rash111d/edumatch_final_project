package ws

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func TestProjectUpgraderNegotiatesOfferedProtocol(t *testing.T) {
	const token = "header.payload.signature"
	const origin = "https://example.vercel.app"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := projectUpgrader(token, map[string]bool{origin: true})
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			defer conn.Close()
		}
	}))
	defer server.Close()

	dialer := websocket.Dialer{Subprotocols: []string{token}}
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := dialer.Dial(url, http.Header{"Origin": []string{origin}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if got := conn.Subprotocol(); got != token {
		t.Fatalf("negotiated protocol = %q, want offered protocol", got)
	}
}

func TestProjectUpgraderRejectsUnlistedOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := projectUpgrader("token", map[string]bool{"https://example.vercel.app": true})
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			conn.Close()
		}
	}))
	defer server.Close()

	dialer := websocket.Dialer{Subprotocols: []string{"token"}}
	conn, response, err := dialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), http.Header{"Origin": []string{"https://other.example"}})
	if conn != nil {
		conn.Close()
	}
	if err == nil || response == nil || response.StatusCode != http.StatusForbidden {
		t.Fatalf("expected forbidden handshake, got response %v, error %v", response, err)
	}
	response.Body.Close()
}
