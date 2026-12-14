// Package db opens connections to our data stores.
package db

import (
	"context"

	"github.com/redis/go-redis/v9"
)

const topic = "prices"

// ConnectRedis opens a Redis client and checks it with PING, like sql.Open + db.Ping.
// The client keeps a pool of connections and reconnects on its own if Redis restarts.
func ConnectRedis(addr string) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{Addr: addr})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}
	return client, nil
}
