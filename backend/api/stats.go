package api

import (
	"encoding/json"
	"net/http"

	"stock-market/pkg/hub"
)

// Stats returns how many clients are connected to this server.
func Stats(h *hub.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]int{"clients": h.Count()})
	}
}
