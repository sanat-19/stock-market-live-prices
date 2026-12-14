package main

import (
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"

	"stock-market/appconfig"
	"stock-market/pkg/batcher"
	"stock-market/router"
)

func main() {
	if err := appconfig.Load(); err != nil {
		log.WithError(err).Fatal("failed to load app config")
	}
	defer appconfig.Redis.Close()

	batcher := batcher.New(1 * time.Second)

	go batcher.Run() // reads prices from redis, sends one batch per second to the hub

	mux := router.New()

	addr := ":" + appconfig.Port
	log.Infof("server %s listening on %s", appconfig.ServerID, addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.WithError(err).Fatal("server stopped")
	}
}
