package hub

import (
	"time"

	"github.com/gorilla/websocket"

	"stock-market/pkg/metrics"
)

const (
	writeWait  = 10 * time.Second // max time for one write to a client
	PongWait   = 60 * time.Second // client must answer a ping within this time
	pingPeriod = 30 * time.Second // how often we ping (must be less than PongWait)
)

// message is one batch waiting in a client's queue.
type message struct {
	data    []byte
	readyAt time.Time // when the batch was ready, to measure how long delivery takes
}

// Client is one connected user.
type Client struct {
	conn *websocket.Conn
	send chan message // messages waiting to be written to this client
}

func NewClient(conn *websocket.Conn) *Client {
	return &Client{
		conn: conn,
		send: make(chan message, 4),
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
			if err := c.conn.WriteMessage(websocket.TextMessage, msg.data); err != nil {
				return
			}
			metrics.MessagesSent.Inc()
			metrics.BytesSent.Add(float64(len(msg.data)))
			metrics.DeliverySeconds.Observe(time.Since(msg.readyAt).Seconds())

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
