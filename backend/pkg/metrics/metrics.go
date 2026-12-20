// Package metrics defines the stats Prometheus reads from /metrics.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Connections is a gauge: it goes up when a user joins and down when they leave.
var Connections = promauto.NewGauge(prometheus.GaugeOpts{
	Name: "ws_connections",
	Help: "Users connected to this server right now.",
})

// MessagesSent is a counter: it only goes up. One batch written to one user = 1.
var MessagesSent = promauto.NewCounter(prometheus.CounterOpts{
	Name: "ws_messages_sent_total",
	Help: "Price batches written to users.",
})

// BytesSent is a counter of the price data written to users.
var BytesSent = promauto.NewCounter(prometheus.CounterOpts{
	Name: "ws_bytes_sent_total",
	Help: "Bytes of price batches written to users.",
})

// DeliverySeconds is a histogram: it counts how many deliveries took up to 10ms, 25ms, 50ms, ...
// From that, Grafana can work out p50 and p99.
var DeliverySeconds = promauto.NewHistogram(prometheus.HistogramOpts{
	Name:    "ws_delivery_seconds",
	Help:    "Time from a batch being ready to it being written to a user.",
	Buckets: []float64{0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2, 3, 5, 10},
})

// SlowClients is a counter of users disconnected because they could not keep up.
var SlowClients = promauto.NewCounter(prometheus.CounterOpts{
	Name: "ws_slow_clients_total",
	Help: "Users disconnected for being too slow.",
})

// Prices received from Redis. Ignored means older than the price we already have.
var (
	prices = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "prices_received_total",
		Help: "Prices received from Redis, by result.",
	}, []string{"result"})

	PricesAccepted = prices.WithLabelValues("accepted")
	PricesIgnored  = prices.WithLabelValues("ignored")
)

// Answers given by /connect. Full means this server had no room for another user.
var (
	connects = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "connect_requests_total",
		Help: "Answers given by /connect, by result.",
	}, []string{"result"})

	ConnectOK   = connects.WithLabelValues("ok")
	ConnectFull = connects.WithLabelValues("full")
)
