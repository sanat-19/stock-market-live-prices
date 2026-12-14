package main

import (
	"bufio"
	"net/http"
	"os"

	log "github.com/sirupsen/logrus"

	"stock-market/pkg/hub"
	"stock-market/router"
)

func main() {
	h := hub.New()

	// For now: every line typed in this terminal is sent to all clients.
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			h.Broadcast(scanner.Bytes())
		}
		if err := scanner.Err(); err != nil {
			log.Error("reading stdin failed: ", err)
		}
	}()

	log.Info("server starting on :8080")

	err := http.ListenAndServe(":8080", router.New(h))
	if err != nil {
		log.Fatal(err)
	}
}
