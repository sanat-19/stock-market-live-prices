// Command feeder makes up stock prices and publishes them to Redis.
package main

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"os"
	"time"

	log "github.com/sirupsen/logrus"

	"feeder/db"
)

const channel = "prices"

// Stock is one row of stocks.json.
type Stock struct {
	ID     int    `json:"id"`
	Symbol string `json:"symbol"`
	Name   string `json:"name"`
	Price  int64  `json:"price"` // start price in paise
}

// PriceUpdate is what we publish. Same shape the ws-server expects.
type PriceUpdate struct {
	ID    int   `json:"id"`
	Price int64 `json:"p"`  // in paise
	Seq   int64 `json:"s"`  // goes up by 1 for every update of this stock
	TS    int64 `json:"ts"` // publish time in unix nanoseconds
}

func main() {
	redisAddr := envOr("REDIS_ADDR", "localhost:6376")
	stocksFile := envOr("STOCKS_FILE", "../stocks.json") // shared file in the repo root

	stocks, err := loadStocks(stocksFile)
	if err != nil {
		log.Fatal("cannot read stocks file: ", err)
	}

	pub := db.NewPublisher(redisAddr)
	ctx := context.Background()

	// Start seq from the clock, not 0. After a restart it is still higher than before,
	// otherwise the ws-servers would ignore our prices as old.
	startSeq := time.Now().UnixMilli()
	seqs := make(map[int]int64) // stock id -> last seq
	for _, s := range stocks {
		seqs[s.ID] = startSeq
	}

	log.Infof("publishing %d stocks to redis %s, channel %q, every second", len(stocks), redisAddr, channel)

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		sent := 0
		for i := range stocks {
			s := &stocks[i]

			// move the price by -0.5% to +0.5%
			s.Price += s.Price * int64(rand.IntN(101)-50) / 10000
			if s.Price < 100 {
				s.Price = 100 // never below ₹1
			}
			seqs[s.ID]++

			data, _ := json.Marshal(PriceUpdate{
				ID:    s.ID,
				Price: s.Price,
				Seq:   seqs[s.ID],
				TS:    time.Now().UnixNano(),
			})

			if err := pub.Publish(ctx, channel, data); err != nil {
				log.Warn("publish failed (is redis running?): ", err)
				break // try again next second
			}
			sent++
		}
		log.Infof("published %d updates", sent)
	}
}

func loadStocks(path string) ([]Stock, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var stocks []Stock
	err = json.Unmarshal(data, &stocks)
	return stocks, err
}

// envOr returns the env var, or def if it is not set.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
