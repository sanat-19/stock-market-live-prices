// Package fakegen makes up stock prices until the real feeder exists (Phase 7/8).
package fakegen

import (
	"math/rand/v2"
	"time"

	"stock-market/model"
)

const numStocks = 100

// Run sends random price updates to out forever.
// Every 200ms it moves 20 random stocks a little up or down.
func Run(out chan<- model.PriceUpdate) {
	// index = stock id, so index 0 is unused
	prices := make([]int64, numStocks+1)
	seqs := make([]int64, numStocks+1)

	for id := 1; id <= numStocks; id++ {
		prices[id] = int64(100_00 + rand.IntN(4900_00)) // ₹100 to ₹5000, in paise
	}

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		for range 20 {
			id := 1 + rand.IntN(numStocks)

			// move the price by -0.5% to +0.5%
			prices[id] += prices[id] * int64(rand.IntN(101)-50) / 10000
			if prices[id] < 100 {
				prices[id] = 100 // never below ₹1
			}
			seqs[id]++

			out <- model.PriceUpdate{
				ID:    id,
				Price: prices[id],
				Seq:   seqs[id],
				TS:    time.Now().UnixNano(),
			}
		}
	}
}
