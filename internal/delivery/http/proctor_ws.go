package http

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"strings"
	"time"

	"tesonline/internal/delivery/http/middleware"
	"tesonline/internal/domain"
	"tesonline/internal/pkg/jwt"
	"tesonline/internal/pkg/response"
	"tesonline/internal/usecase"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

func websocketAuth(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !websocket.IsWebSocketUpgrade(c) {
			return response.Error(c, fiber.StatusUpgradeRequired, "Koneksi WebSocket diperlukan", nil)
		}
		if !validWebsocketOrigin(c.Get("Origin"), c.Get("Host")) {
			return response.Error(c, fiber.StatusForbidden, "Origin WebSocket tidak diizinkan", nil)
		}
		token := c.Query("token")
		if token == "" {
			authorization := strings.Fields(c.Get("Authorization"))
			if len(authorization) == 2 && strings.EqualFold(authorization[0], "Bearer") {
				token = authorization[1]
			}
		}
		if token == "" {
			return response.Error(c, fiber.StatusUnauthorized, "Token autentikasi diperlukan", nil)
		}
		claims, err := jwt.ValidateToken(token, secret)
		if err != nil {
			return response.Error(c, fiber.StatusUnauthorized, "Token tidak valid atau kedaluwarsa", nil)
		}
		c.Locals(middleware.LocalUserID, claims.UserID)
		c.Locals(middleware.LocalUsername, claims.Username)
		c.Locals(middleware.LocalRole, claims.Role)
		return c.Next()
	}
}

func validWebsocketOrigin(origin, requestHost string) bool {
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Hostname() == "" || parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	originHost := strings.ToLower(parsed.Hostname())
	requestAuthority := strings.ToLower(requestHost)
	requestHostname := requestAuthority
	if host, _, splitErr := net.SplitHostPort(requestHost); splitErr == nil {
		requestHostname = strings.ToLower(host)
	}
	requestHostname = strings.Trim(requestHostname, "[]")
	originIP := net.ParseIP(originHost)
	requestIP := net.ParseIP(requestHostname)
	if (originHost == "localhost" || originIP != nil && originIP.IsLoopback()) &&
		(requestHostname == "localhost" || requestIP != nil && requestIP.IsLoopback()) {
		return true
	}
	return strings.EqualFold(parsed.Host, requestAuthority)
}

type websocketIdentity struct {
	userID   string
	username string
	role     domain.Role
}

func newWebsocketIdentity(conn *websocket.Conn) (websocketIdentity, bool) {
	userID, userOK := conn.Locals(middleware.LocalUserID).(string)
	username, nameOK := conn.Locals(middleware.LocalUsername).(string)
	role, roleOK := conn.Locals(middleware.LocalRole).(string)
	return websocketIdentity{userID: userID, username: username, role: domain.Role(role)},
		userOK && nameOK && roleOK
}

func NewProctorWebsocketHandler(hub *ProctorHub, proctor usecase.ProctorUsecase) fiber.Handler {
	return websocket.New(func(conn *websocket.Conn) {
		identity, ok := newWebsocketIdentity(conn)
		if !ok {
			_ = conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "identitas tidak valid"),
				time.Now().Add(websocketWriteWait))
			return
		}
		eventID := conn.Params("eventID")
		participant, err := proctor.AuthorizeConnection(context.Background(), eventID,
			identity.userID, identity.role)
		if err != nil {
			_ = conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "akses event ditolak"),
				time.Now().Add(websocketWriteWait))
			return
		}

		client := hub.register(eventID, identity.userID, string(identity.role), conn)
		defer func() {
			if hub.unregister(client) && identity.role == domain.RoleSiswa {
				hub.BroadcastToProctors(eventID, "STUDENT_OFFLINE", fiber.Map{
					"user_id": identity.userID, "participant_id": participantID(participant),
				})
			}
		}()
		if identity.role == domain.RoleSiswa {
			hub.BroadcastToProctors(eventID, "STUDENT_ONLINE", fiber.Map{
				"user_id": identity.userID, "username": identity.username,
				"name": participantName(participant), "participant_id": participantID(participant),
			})
			client.enqueue(encodeWebsocketMessage("EXAM_CONNECTED", fiber.Map{
				"participant_id": participantID(participant),
				"status":         participant.Status,
				"deadline":       participantDeadline(participant),
			}))
		}

		conn.SetReadLimit(1024)
		_ = conn.SetReadDeadline(time.Now().Add(websocketPongWait))
		conn.SetPongHandler(func(string) error {
			hub.Touch(client)
			return conn.SetReadDeadline(time.Now().Add(websocketPongWait))
		})
		var awaySince time.Time
		var awayType domain.TipeViolation
		for {
			var message struct {
				Type string `json:"type"`
			}
			if err := conn.ReadJSON(&message); err != nil {
				if !websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					return
				}
				return
			}
			hub.Touch(client)
			switch message.Type {
			case "HEARTBEAT":
				client.enqueue(encodeWebsocketMessage("HEARTBEAT_ACK", fiber.Map{"at": time.Now().UTC()}))
			case "TAB_LEAVE", "BLUR":
				if identity.role != domain.RoleSiswa {
					continue
				}
				if awaySince.IsZero() {
					awaySince = time.Now()
					awayType = domain.ViolationTabLeave
					if message.Type == "BLUR" {
						awayType = domain.ViolationBlur
					}
					recordAndNotifyViolation(hub, proctor, client, eventID, identity.userID,
						awayType, 0)
				}
			case "TAB_RETURN", "FOCUS":
				if identity.role != domain.RoleSiswa || awaySince.IsZero() {
					continue
				}
				duration := int(time.Since(awaySince).Seconds())
				if duration < 0 {
					duration = 0
				}
				returnType := domain.ViolationTabReturn
				if awayType == domain.ViolationBlur {
					returnType = domain.ViolationFocus
				}
				recordAndNotifyViolation(hub, proctor, client, eventID, identity.userID,
					returnType, duration)
				awaySince = time.Time{}
				awayType = ""
			default:
				client.enqueue(encodeWebsocketMessage("ERROR", fiber.Map{
					"message": "Tipe pesan WebSocket tidak dikenal.",
				}))
			}
		}
	}, websocket.Config{HandshakeTimeout: 10 * time.Second})
}

func recordAndNotifyViolation(
	hub *ProctorHub,
	proctor usecase.ProctorUsecase,
	client *proctorClient,
	eventID, userID string,
	violationType domain.TipeViolation,
	duration int,
) {
	participant, blocked, err := proctor.RecordViolation(context.Background(),
		eventID, userID, violationType, time.Now(), duration)
	if err != nil {
		if !errors.Is(err, usecase.ErrProctorAccessDenied) {
			client.enqueue(encodeWebsocketMessage("ERROR", fiber.Map{
				"message": "Pelanggaran ujian gagal dicatat.",
			}))
		}
		return
	}
	hub.BroadcastToProctors(eventID, "VIOLATION_RECORDED", fiber.Map{
		"participant": participant, "type": violationType, "duration_seconds": duration,
	})
	if violationType == domain.ViolationTabLeave || violationType == domain.ViolationBlur {
		client.enqueue(encodeWebsocketMessage("WARNING", fiber.Map{
			"count": participant.TotalViolations,
			"limit": participant.Event.ToleransiTabSwitch,
		}))
	}
	if blocked {
		hub.BroadcastToProctors(eventID, "PARTICIPANT_BLOCKED", participant)
		client.enqueue(encodeWebsocketMessage("EXAM_BLOCKED", fiber.Map{
			"message": "Ujian dihentikan otomatis karena batas pelanggaran tercapai.",
		}))
	}
}

func encodeWebsocketMessage(messageType string, data interface{}) []byte {
	message, _ := json.Marshal(proctorMessage{Type: messageType, Data: data})
	return message
}

func participantID(participant *domain.EventPeserta) string {
	if participant == nil {
		return ""
	}
	return participant.ID
}

func participantName(participant *domain.EventPeserta) string {
	if participant == nil || participant.Siswa == nil || participant.Siswa.User == nil {
		return ""
	}
	return participant.Siswa.User.NamaLengkap
}

func participantDeadline(participant *domain.EventPeserta) *time.Time {
	if participant == nil || participant.Event == nil || participant.WaktuMulai == nil {
		return nil
	}
	deadline := participant.WaktuMulai.Add(
		time.Duration(participant.Event.DurasiMenit)*time.Minute +
			time.Duration(participant.TambahanWaktuDetik)*time.Second,
	)
	return &deadline
}
