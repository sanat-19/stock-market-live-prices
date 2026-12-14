package main

import (
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"

	"stock-market/model"
	"stock-market/pkg/batcher"
	"stock-market/pkg/hub"
	"stock-market/router"
)

func main() {
	// Load .env into the environment. Real env vars (shell, Docker) are not overwritten.
	if err := godotenv.Load(); err != nil {
		log.Info("no .env file, using env vars and defaults")
	}

	port := envOr("PORT", "8080")
	model.ServerID = envOr("SERVER_ID", "ws1")

	h := hub.New()
	b := batcher.New(h, 1*time.Second)

	go b.Run() // batcher sends one batch per second to the hub

	log.Infof("server %s starting on :%s", model.ServerID, port)

	err := http.ListenAndServe(":"+port, router.New(h))
	if err != nil {
		log.Fatal(err)
	}
}

// envOr returns the env var, or def if it is not set.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
