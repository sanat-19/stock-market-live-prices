package main

import (
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"

	"stock-market/pkg/batcher"
	"stock-market/pkg/fakegen"
	"stock-market/pkg/hub"
	"stock-market/router"
)

func main() {
	h := hub.New()
	b := batcher.New(h, 1*time.Second)

	go fakegen.Run(b.Input()) // fake prices go into the batcher
	go b.Run()                // batcher sends one batch per second to the hub

	log.Info("server starting on :8080")

	err := http.ListenAndServe(":8080", router.New(h))
	if err != nil {
		log.Fatal(err)
	}
}
