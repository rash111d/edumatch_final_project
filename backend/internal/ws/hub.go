package ws

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"edumatch/backend/internal/domain"
	"edumatch/backend/internal/services"
	"edumatch/backend/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Hub struct {
	auth           *services.AuthService
	messages       *services.MessageService
	mu             sync.RWMutex
	rooms          map[uint]map[*Client]bool
	allowedOrigins map[string]bool
}

type Client struct {
	hub       *Hub
	conn      *websocket.Conn
	projectID uint
	userID    uint
	send      chan any
}

type outbound struct {
	Type    string `json:"type"`
	Message any    `json:"message,omitempty"`
}

func NewHub(auth *services.AuthService, messages *services.MessageService, allowedOrigins []string) *Hub {
	origins := make(map[string]bool, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		origins[origin] = true
	}
	return &Hub{
		auth:           auth,
		messages:       messages,
		rooms:          map[uint]map[*Client]bool{},
		allowedOrigins: origins,
	}
}

func (h *Hub) HandleProjectSocket(c *gin.Context) {
	projectID64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || projectID64 == 0 {
		response.Error(c, domain.ErrValidation)
		return
	}
	token := c.GetHeader("Sec-WebSocket-Protocol")
	if strings.Contains(token, ",") {
		token = strings.TrimSpace(strings.Split(token, ",")[0])
	}
	claims, err := h.auth.ValidateAccessToken(token)
	if err != nil {
		response.Error(c, err)
		return
	}
	if !h.messages.CanAccess(claims.UserID, uint(projectID64)) {
		response.Error(c, domain.ErrForbidden)
		return
	}
	upgrader := projectUpgrader(token, h.allowedOrigins)
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	client := &Client{
		hub:       h,
		conn:      conn,
		projectID: uint(projectID64),
		userID:    claims.UserID,
		send:      make(chan any, 16),
	}
	h.register(client)
	go client.writePump()
	go client.readPump()
}

// The browser requires the server to select an offered subprotocol. The token
// has already been validated before it is passed to this upgrader.
func projectUpgrader(token string, allowedOrigins map[string]bool) websocket.Upgrader {
	return websocket.Upgrader{ReadBufferSize: 1024, WriteBufferSize: 1024, Subprotocols: []string{token}, CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		parsed, parseErr := url.Parse(origin)
		if parseErr != nil || parsed.Scheme == "" || parsed.Host == "" {
			return false
		}
		return allowedOrigins[parsed.Scheme+"://"+parsed.Host]
	}}
}

func (h *Hub) register(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[client.projectID] == nil {
		h.rooms[client.projectID] = map[*Client]bool{}
	}
	h.rooms[client.projectID][client] = true
}

func (h *Hub) unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if room := h.rooms[client.projectID]; room != nil {
		if room[client] {
			delete(room, client)
			close(client.send)
		}
		if len(room) == 0 {
			delete(h.rooms, client.projectID)
		}
	}
}

func (h *Hub) broadcast(projectID uint, payload any) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for client := range h.rooms[projectID] {
		select {
		case client.send <- payload:
		default:
			go h.unregister(client)
		}
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister(c)
		_ = c.conn.Close()
	}()
	c.conn.SetReadLimit(4096)
	_ = c.conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	})
	for {
		var input services.MessageInput
		if err := c.conn.ReadJSON(&input); err != nil {
			break
		}
		message, _, err := c.hub.messages.Create(c.userID, c.projectID, input)
		if err != nil {
			c.send <- outbound{Type: "error", Message: err.Error()}
			continue
		}
		c.hub.broadcast(c.projectID, outbound{Type: "message", Message: message})
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case payload, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteJSON(payload); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
