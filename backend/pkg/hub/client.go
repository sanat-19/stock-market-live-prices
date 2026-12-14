package hub

import (
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second // max time for one write to a client
	PongWait   = 60 * time.Second // client must answer a ping within this time
	pingPeriod = 30 * time.Second // how often we ping (must be less than PongWait)
)

// Client is one connected user.
type Client struct {
	conn *websocket.Conn
	send chan []byte // messages waiting to be written to this client
}

func NewClient(conn *websocket.Conn) *Client {
	return &Client{
		conn: conn,
		send: make(chan []byte, 4),
	}
}

// WriteLoop is the only place that writes to the connection.
// It sends queued messages and a ping every pingPeriod.
func (c *Client) WriteLoop() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// hub closed the channel: say goodbye and stop
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
