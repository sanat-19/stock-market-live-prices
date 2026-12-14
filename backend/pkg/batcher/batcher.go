// Package batcher turns many price updates into one message per interval.
package batcher

import (
	"encoding/json"
	"time"

	"stock-market/model"
	"stock-market/pkg/hub"
)

type Batcher struct {
	hub      *hub.Hub
	interval time.Duration
	input    chan model.PriceUpdate

	latest  map[int]model.PriceUpdate // newest price of every stock
	changed map[int]bool              // stocks that changed since the last batch
}

func New(h *hub.Hub, interval time.Duration) *Batcher {
	return &Batcher{
		hub:      h,
		interval: interval,
		input:    make(chan model.PriceUpdate, 1000),
		latest:   make(map[int]model.PriceUpdate),
		changed:  make(map[int]bool),
	}
}

// Input is where price updates go in.
func (b *Batcher) Input() chan<- model.PriceUpdate {
	return b.input
}

// Run collects updates and sends one batch every interval. It runs forever.
func (b *Batcher) Run() {
	ticker := time.NewTicker(b.interval)
	defer ticker.Stop()

	for {
		select {
		case u := <-b.input:
			b.apply(u)
		case <-ticker.C:
			b.flush()
		}
	}
}

// apply stores an update, but only if it is newer than what we have.
func (b *Batcher) apply(u model.PriceUpdate) {
	old, ok := b.latest[u.ID]
	if ok && u.Seq <= old.Seq {
		return // older or duplicate update: ignore it
	}
	b.latest[u.ID] = u // a second update in the same interval simply overwrites the first
	b.changed[u.ID] = true
}

// flush sends the stocks that changed since the last batch to the hub.
func (b *Batcher) flush() {
	if len(b.changed) == 0 {
		return // nothing changed: send nothing
	}

	var items []model.PriceUpdate
	for id := range b.changed {
		items = append(items, b.latest[id])
	}

	msg := model.Message{
		Type:   model.TypeBatch,
		Server: model.ServerID,
		Items:  items,
	}
	data, _ := json.Marshal(msg) // cannot fail: only ints and strings inside

	b.hub.Broadcast(data) // encoded once, same bytes go to every client

	clear(b.changed)
}
