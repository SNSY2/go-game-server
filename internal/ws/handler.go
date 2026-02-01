package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

// Message：Day2 最小 JSON 信封协议
// 示例：{"type":"ping","data":{}}
type Message struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Day2：本地调试先放开跨域。后面上线再收紧。
	CheckOrigin: func(r *http.Request) bool { return true },
}

// HandleWS：升级到 WebSocket + 最小 ping/pong
func HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade error: %v", err)
		return
	}
	defer func() { _ = conn.Close() }()

	// 连接成功：先发 welcome
	_ = sendJSON(conn, map[string]any{
		"type": "welcome",
		"data": map[string]any{"msg": "connected"},
	})

	for {
		// 防止一直卡住：读超时
		_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))

		mt, payload, err := conn.ReadMessage()
		if err != nil {
			// 正常关闭/刷新页面也会触发这里
			log.Printf("ws read error: %v", err)
			return
		}

		// 1) 优先按 JSON 协议解析
		var msg Message
		if err := json.Unmarshal(payload, &msg); err == nil && msg.Type != "" {
			switch msg.Type {
			case "ping":
				_ = sendJSON(conn, map[string]any{"type": "pong"})
			default:
				_ = sendJSON(conn, map[string]any{
					"type": "error",
					"data": map[string]any{"error": "unknown type", "type": msg.Type},
				})
			}
			continue
		}

		// 2) 兼容 Day1 的纯文本消息（方便你调试）
		text := string(payload)
		switch text {
		case "ping":
			_ = conn.WriteMessage(mt, []byte("pong"))
		case "hello server":
			_ = conn.WriteMessage(mt, []byte("hello client"))
		default:
			_ = conn.WriteMessage(mt, []byte("echo: "+text))
		}
	}
}

func sendJSON(conn *websocket.Conn, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return conn.WriteMessage(websocket.TextMessage, b)
}
