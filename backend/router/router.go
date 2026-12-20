package router

import (
	"net/http"

	"github.com/gorilla/mux"

	"stock-market/api"
	"stock-market/appconfig"
)

func New() *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/healthz", healthz).Methods("GET")
	r.HandleFunc("/connect", api.Connect(appconfig.Hub)).Methods("GET")
	r.HandleFunc("/ws", api.WS(appconfig.Hub)).Methods("GET")
	r.HandleFunc("/stats", api.Stats(appconfig.Hub)).Methods("GET")
	return r
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}
