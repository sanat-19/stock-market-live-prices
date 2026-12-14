package router

import (
	"net/http"

	"github.com/gorilla/mux"

	"stock-market/api"
	"stock-market/pkg/hub"
)

func New(h *hub.Hub) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/healthz", healthz).Methods("GET")
	r.HandleFunc("/ws", api.WS(h)).Methods("GET")
	r.HandleFunc("/stats", api.Stats(h)).Methods("GET")
	return r
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}
