package http

import (
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/gofiber/contrib/websocket"
)

const (
	websocketWriteWait = 10 * time.Second
	websocketPongWait  = 60 * time.Second
	websocketPingEvery = websocketPongWait * 9 / 10
)

type proctorMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data,omitempty"`
}

type proctorClient struct {
	eventID  string
	userID   string
	role     string
	conn     *websocket.Conn
	send     chan []byte
	done     chan struct{}
	once     sync.Once
	lastSeen time.Time
}

type ProctorHub struct {
	mu      sync.RWMutex
	clients map[string]map[*proctorClient]struct{}
}

func NewProctorHub() *ProctorHub {
	return &ProctorHub{clients: make(map[string]map[*proctorClient]struct{})}
}

func (h *ProctorHub) register(eventID, userID, role string, conn *websocket.Conn) *proctorClient {
	client := &proctorClient{
		eventID:  eventID,
		userID:   userID,
		role:     role,
		conn:     conn,
		send:     make(chan []byte, 32),
		done:     make(chan struct{}),
		lastSeen: time.Now(),
	}
	h.mu.Lock()
	if h.clients[eventID] == nil {
		h.clients[eventID] = make(map[*proctorClient]struct{})
	}
	h.clients[eventID][client] = struct{}{}
	h.mu.Unlock()
	go client.writePump()
	return client
}

func (h *ProctorHub) IsOnline(eventID, userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for client := range h.clients[eventID] {
		if client.userID == userID && time.Since(client.lastSeen) <= websocketPongWait {
			return true
		}
	}
	return false
}

func (h *ProctorHub) Touch(client *proctorClient) {
	h.mu.Lock()
	client.lastSeen = time.Now()
	h.mu.Unlock()
}

func (h *ProctorHub) unregister(client *proctorClient) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients[client.eventID], client)
	lastConnection := true
	for active := range h.clients[client.eventID] {
		if active.userID == client.userID {
			lastConnection = false
			break
		}
	}
	if len(h.clients[client.eventID]) == 0 {
		delete(h.clients, client.eventID)
	}
	client.close()
	return lastConnection
}

func (h *ProctorHub) Broadcast(eventID, messageType string, data interface{}) {
	h.broadcast(eventID, "", "", messageType, data)
}

func (h *ProctorHub) BroadcastToProctors(eventID, messageType string, data interface{}) {
	h.broadcast(eventID, "", "proctor", messageType, data)
}

func (h *ProctorHub) SendToUser(eventID, userID, messageType string, data interface{}) {
	h.broadcast(eventID, userID, "", messageType, data)
}

func (h *ProctorHub) broadcast(eventID, userID, roleScope, messageType string, data interface{}) {
	message, err := json.Marshal(proctorMessage{Type: messageType, Data: data})
	if err != nil {
		slog.Error("failed to encode WebSocket event", "event_id", eventID, "type", messageType, "error", err)
		return
	}
	h.mu.RLock()
	clients := make([]*proctorClient, 0, len(h.clients[eventID]))
	for client := range h.clients[eventID] {
		if (userID == "" || client.userID == userID) &&
			(roleScope == "" || roleScope == "proctor" && client.role != "siswa") {
			clients = append(clients, client)
		}
	}
	h.mu.RUnlock()
	for _, client := range clients {
		client.enqueue(message)
	}
}

func (h *ProctorHub) Shutdown() {
	h.mu.Lock()
	clients := make([]*proctorClient, 0)
	for eventID, eventClients := range h.clients {
		for client := range eventClients {
			clients = append(clients, client)
		}
		delete(h.clients, eventID)
	}
	h.mu.Unlock()
	for _, client := range clients {
		client.close()
	}
}

func (c *proctorClient) close() {
	c.once.Do(func() {
		close(c.done)
		_ = c.conn.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseGoingAway, "server shutting down"),
			time.Now().Add(websocketWriteWait))
		_ = c.conn.Close()
	})
}

func (c *proctorClient) enqueue(message []byte) {
	select {
	case <-c.done:
	case c.send <- message:
	default:
		slog.Warn("closing WebSocket client with a full event queue",
			"event_id", c.eventID, "user_id", c.userID)
		c.close()
	}
}

func (c *proctorClient) writePump() {
	ticker := time.NewTicker(websocketPingEvery)
	defer ticker.Stop()
	for {
		select {
		case <-c.done:
			return
		case message := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(websocketWriteWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				c.close()
				return
			}
		case <-ticker.C:
			if err := c.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(websocketWriteWait)); err != nil {
				c.close()
				return
			}
		}
	}
}
