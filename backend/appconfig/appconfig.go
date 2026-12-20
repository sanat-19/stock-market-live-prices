// Package appconfig loads the settings and shared connections once at startup.
package appconfig

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	log "github.com/sirupsen/logrus"

	"stock-market/db"
	"stock-market/pkg/hub"
)

var (
	Port       string        // HTTP port, from PORT
	ServerID   string        // name of this server, sent in every message, from SERVER_ID
	PublicURL  string        // address users open the WebSocket on, from PUBLIC_URL
	MaxClients int           // stop sending new users here after this many, from MAX_CLIENTS
	Redis      *redis.Client // shared Redis connection, from REDIS_ADDR
	Hub        *hub.Hub      // all connected WebSocket clients of this server
)

// Load reads .env and env vars, opens the Redis connection and creates the hub.
// Real env vars (shell, Docker) win over .env.
func Load() error {
	if err := godotenv.Load(); err != nil {
		log.Info("no .env file, using env vars and defaults")
	}

	Port = envOr("PORT", "8080")
	ServerID = envOr("SERVER_ID", "ws1")
	PublicURL = envOr("PUBLIC_URL", "ws://localhost:"+Port+"/ws")

	maxClients, err := strconv.Atoi(envOr("MAX_CLIENTS", "20000"))
	if err != nil {
		return fmt.Errorf("MAX_CLIENTS must be a number: %w", err)
	}
	MaxClients = maxClients

	redisAddr := envOr("REDIS_ADDR", "localhost:6376")

	rdb, err := db.ConnectRedis(redisAddr)
	if err != nil {
		return err
	}
	Redis = rdb
	log.Info("connected to redis ", redisAddr)

	Hub = hub.New()

	return nil
}

// envOr returns the env var, or def if it is not set.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
