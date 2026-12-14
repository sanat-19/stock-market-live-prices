package api

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	log "github.com/sirupsen/logrus"

	"stock-market/pkg/hub"
)

var upgrader = websocket.Upgrader{
	// allow connections from any website (fine for local dev)
	CheckOrigin: func(r *http.Request) bool { return true },
}

// WS upgrades the HTTP request to a WebSocket and adds the client to the hub.
func WS(h *hub.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Error("upgrade failed: ", err)
			return
		}

		client := hub.NewClient(conn)
		h.Add(client)
		log.Info("client connected: ", conn.RemoteAddr())

		go client.WriteLoop()

		defer func() {
			h.Remove(client)
			log.Info("client disconnected: ", conn.RemoteAddr())
		}()

		// If no pong arrives within PongWait, ReadMessage fails and the client is removed.
		conn.SetReadDeadline(time.Now().Add(hub.PongWait))
		conn.SetPongHandler(func(string) error {
			conn.SetReadDeadline(time.Now().Add(hub.PongWait))
			return nil
		})

		// Keep reading so we notice pongs and when the client goes away.
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			log.Info("received from client: ", string(msg))
		}
	}
}
