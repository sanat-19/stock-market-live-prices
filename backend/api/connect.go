package api

import (
	"encoding/json"
	"net/http"

	"stock-market/appconfig"
	"stock-market/pkg/hub"
	"stock-market/pkg/metrics"
)

// Connect tells a user which server to open the WebSocket to: this one.
// Nginx sends every /connect request to the next server (round robin), so users spread evenly.
// Prices then go directly from this server to the user, not through nginx.
func Connect(h *hub.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.Count() >= appconfig.MaxClients {
			metrics.ConnectFull.Inc()
			http.Error(w, "server full", http.StatusServiceUnavailable) // nginx tries the next server
			return
		}

		metrics.ConnectOK.Inc()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"server": appconfig.ServerID,
			"url":    appconfig.PublicURL,
		})
	}
}
