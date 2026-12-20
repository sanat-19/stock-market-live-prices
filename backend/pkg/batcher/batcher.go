// Package batcher reads price updates from Redis and sends one message per interval.
package batcher

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	log "github.com/sirupsen/logrus"

	"stock-market/appconfig"
	"stock-market/model"
	"stock-market/pkg/metrics"
)

// topic is the Redis pub/sub channel the feeder publishes to.
const topic = "prices"

type Batcher struct {
	interval time.Duration

	latest  map[int]model.PriceUpdate // newest price of every stock
	changed map[int]bool              // stocks that changed since the last batch
}

func New(interval time.Duration) *Batcher {
	return &Batcher{
		interval: interval,
		latest:   make(map[int]model.PriceUpdate),
		changed:  make(map[int]bool),
	}
}

func (b *Batcher) SubscribeToTopic(ctx context.Context) *redis.PubSub {
	sub := appconfig.Redis.Subscribe(ctx, topic)

	log.Infof("subscribed to redis topic %q", topic)
	return sub
}

// Run subscribes to the prices topic and sends one batch every interval. It runs forever.
// If Redis restarts, go-redis subscribes again on its own; prices published meanwhile are lost.
func (b *Batcher) Run() {
	sub := b.SubscribeToTopic(context.Background())
	defer sub.Close()

	messages := sub.Channel()

	ticker := time.NewTicker(b.interval)
	defer ticker.Stop()

	for {
		select {
		case m := <-messages:
			var u model.PriceUpdate
			if err := json.Unmarshal([]byte(m.Payload), &u); err != nil {
				log.Warn("bad price message, skipping: ", err)
				continue
			}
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
		metrics.PricesIgnored.Inc()
		return // older or duplicate update: ignore it
	}
	metrics.PricesAccepted.Inc()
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
		Server: appconfig.ServerID,
		Items:  items,
	}
	data, _ := json.Marshal(msg) // cannot fail: only ints and strings inside

	appconfig.Hub.Broadcast(data) // encoded once, same bytes go to every client

	clear(b.changed)
}
