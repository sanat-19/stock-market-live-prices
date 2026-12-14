// Package db talks to Redis.
package db

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// Publisher sends messages to a Redis pub/sub channel.
type Publisher struct {
	client *redis.Client
}

func NewPublisher(addr string) *Publisher {
	return &Publisher{
		client: redis.NewClient(&redis.Options{Addr: addr}),
	}
}

// Publish runs "PUBLISH <channel> <msg>" in Redis.
// Every subscriber of the channel gets a copy. If nobody is subscribed, the message is gone.
func (p *Publisher) Publish(ctx context.Context, channel string, msg []byte) error {
	return p.client.Publish(ctx, channel, msg).Err()
}
