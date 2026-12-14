package model

// ServerID is the name of this server, sent in every message. main sets it from SERVER_ID.
var ServerID = "ws1"

// PriceUpdate is the latest price of one stock.
type PriceUpdate struct {
	ID    int   `json:"id"`
	Price int64 `json:"p"`  // in paise: ₹2931.50 = 293150
	Seq   int64 `json:"s"`  // goes up by 1 for every update of this stock
	TS    int64 `json:"ts"` // publish time in unix nanoseconds
}

// TypeBatch is the message type sent to clients: only the stocks that changed since the last batch.
const TypeBatch = "batch"

// Message is what clients receive over the WebSocket.
type Message struct {
	Type   string        `json:"t"`
	Server string        `json:"srv"`
	Items  []PriceUpdate `json:"items"`
}
