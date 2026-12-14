package model

// ServerID is the name of this server. Hardcoded for now, will come from env later.
const ServerID = "ws1"

// PriceUpdate is the latest price of one stock.
type PriceUpdate struct {
	ID    int   `json:"id"`
	Price int64 `json:"p"`  // in paise: ₹2931.50 = 293150
	Seq   int64 `json:"s"`  // goes up by 1 for every update of this stock
	TS    int64 `json:"ts"` // publish time in unix nanoseconds
}

// Message types sent to clients.
const (
	TypeSnapshot = "snapshot" // all latest prices, sent once on connect
	TypeBatch    = "batch"    // only the stocks that changed since the last batch
)

// Message is what clients receive over the WebSocket.
type Message struct {
	Type   string        `json:"t"`
	Server string        `json:"srv"`
	Items  []PriceUpdate `json:"items"`
}
