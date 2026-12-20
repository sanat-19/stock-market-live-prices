package router

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"stock-market/api"
	"stock-market/appconfig"
)

func New() *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/healthz", healthz).Methods("GET")
	r.HandleFunc("/connect", api.Connect(appconfig.Hub)).Methods("GET")
	r.HandleFunc("/ws", api.WS(appconfig.Hub)).Methods("GET")
	r.HandleFunc("/stats", api.Stats(appconfig.Hub)).Methods("GET")
	r.Handle("/metrics", promhttp.Handler()).Methods("GET") // prometheus reads this every 1s
	return r
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}
