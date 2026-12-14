# Stock Market Live Prices: Build Plan

Real-time stock price updates over WebSockets (Go), built phase by phase.

```
feeder --PUBLISH prices--> Redis <--SUBSCRIBE prices-- ws-server x3
                                                          ^
frontend-sim --WebSocket--> nginx (load balancer) --------+
```

## Progress

| # | Phase | Status |
|---|---|---|
| 1 | Go backend service skeleton | ✅ Done |
| 2 | APIs and the WebSocket endpoint | ✅ Done (slow-client unit test skipped: no test files) |
| 3 | The batcher | ✅ Done (proved with scratchpad harness, no test files) |
| 4 | Docker | ⬜ Not started |
| 5 | Nginx load balancer | ⬜ Not started |
| 6 | Prometheus + Grafana | ⬜ Not started |
| 7 | Price feed simulator (feeder) | ⬜ Not started |
| 8 | Redis pub/sub | ⬜ Not started |
| 9 | Frontend simulator | ⬜ Not started |
| 10 | Load test | ⬜ Not started |

## Rules (every phase)

- One phase at a time. Show the plan and wait for an OK. Run the "Done when" checks, show the output, and stop.
- Go, latest stable. Standard library first. `log/slog` for logs.
- Prices are int64 in paise (no floats).
- Config via env vars with defaults (`PORT`, `REDIS_ADDR`, `BATCH_INTERVAL`, ...).
- `go test -race ./...` passes at the end of every phase that has Go code.
- ws-server, feeder and frontend-sim live in separate folders with separate `main` packages, and none imports another.
- Ask before creating folders.

## What I want to learn

| Topic | Understand by the end |
|---|---|
| WebSocket | long-lived connections, hub, per-client writer goroutine, slow clients, ping/pong, reconnect with backoff + jitter |
| Redis pub/sub | publishers and subscribers don't know each other; channels; fire-and-forget delivery and why that's fine for prices |
| Nginx | load balancing WebSockets (`Upgrade` headers, `least_conn`, timeouts); what happens to open connections when a backend dies |
| Prometheus + Grafana | `/metrics`, scraping, counter/gauge/histogram, basic PromQL, building a Grafana panel |

---

## Phase 1: Go backend service skeleton

**Goal:** a runnable ws-server with nothing real in it yet.

- [x] Decide the repository layout (`backend/` for ws-server)
- [x] `go mod init`; `main.go` starts HTTP on `PORT` (default 8080)
- [x] `GET /healthz` → 200 `ok`
- [x] Graceful shutdown on SIGINT/SIGTERM using `context`
- [x] Makefile: `run`, `test`, `build`

**Done when:** `make run` and then `curl localhost:8080/healthz` prints `ok`, and Ctrl+C shuts down cleanly with a log line.

## Phase 2: APIs and the WebSocket endpoint

**Goal:** a client can connect over WebSocket and receive messages.

- [x] Choose the library: `gorilla/websocket` (matches gorilla/mux, most examples)
- [x] `GET /ws` upgrades to WebSocket
- [x] Hub: adds and removes clients on connect/disconnect
- [x] Per-client writer goroutine + `chan []byte` (cap 4)
- [x] Non-blocking `Broadcast` that drops the message when a client's buffer is full
- [x] Ping every 30 s; close clients that don't answer
- [x] ~~Fake ticker~~ replaced by: lines typed in the server terminal are broadcast (stdin reader in main.go)
- [x] `GET /stats` → number of connected clients
- [x] Message format in `backend/model/message.go` (PriceUpdate, Message with `t`, `srv`, `items`)

**Done when:** a client gets a message every second, two clients both get messages and `/stats` shows 2, and a slow-client unit test proves `Broadcast` does not block.

## Phase 3: The batcher

**Goal:** turn many price updates into one message per second per client.

- Input: `{"id": 1, "p": 293150, "s": 1042, "ts": 1765650000000000000}`
- Batch: `{"t": "batch", "items": [...]}`
- Snapshot: `{"t": "snapshot", "items": [...]}`

- [x] Batcher with an input channel; `latest map[id]Update`; accepts an update only if its `s` is newer
- [x] Every 1s (hardcoded): encode the changed stocks once and broadcast
- [ ] ~~Keep a full snapshot~~ dropped by choice: new clients fill in from batches (~3 s for 98/100 stocks)
- [ ] ~~Send the snapshot on each new connection~~ dropped by choice
- [x] Empty interval: send nothing (ping keeps the connection alive)
- [x] Slow client (queue full) is disconnected
- [x] In-process fake generator `pkg/fakegen` (100 stocks, random walk) until Phase 7

**Done when:** a client gets a snapshot on connect and then one batch per second. Unit tests cover coalescing, ordering, and the empty interval (document which choice was made).

## Phase 4: Docker

**Goal:** ws-server runs in a container.

- [ ] Multi-stage `Dockerfile` (golang → distroless/alpine)
- [ ] `docker-compose.yml` with one ws-server

**Done when:** `docker compose up --build`, then `ws://localhost:8080/ws` gets a snapshot + batches and `/healthz` works.

## Phase 5: Nginx load balancer

**Goal:** 3 ws-servers behind nginx.

- [ ] Compose services: `ws1`, `ws2`, `ws3`, `nginx`
- [ ] `upstream` with `least_conn`, `proxy_http_version 1.1`, `Upgrade` / `Connection "upgrade"`, long `proxy_read_timeout`
- [ ] `SERVER_ID` in every message

**Done when:** 6 connections through `ws://localhost/ws` land on different servers, and stopping one server makes its clients reconnect to another.

*Note: prices differ between servers until Phase 8.*

## Phase 6: Prometheus + Grafana

**Goal:** see what each ws-server is doing. Explain the concepts first, and the PromQL for every panel.

- [ ] `/metrics`: `ws_connections` (gauge), `ws_messages_sent_total`, `ws_bytes_sent_total`, `ws_dropped_messages_total`, `broadcast_seconds` (histogram), Go runtime metrics
- [ ] `prometheus` scraping all 3 servers
- [ ] `grafana` with a provisioned dashboard: connections per server, messages/s, bytes/s, dropped messages, goroutines, memory

**Done when:** Grafana at `localhost:3000` shows live connections per server, and running `ws_connections` in Prometheus at `localhost:9090` shows one line per server.

## Phase 7: Price feed simulator (feeder)

**Goal:** a separate app that produces prices for 100 stocks.

- [ ] 100 stocks (ids 1..100, symbol, start price in paise)
- [ ] Every second: random walk, increment `s`, set `ts`, emit an update to stdout
- [ ] `RATE` (default 1), `STOCKS` (default 100)
- [ ] `stocks.json` (id, symbol, name) for the frontend-sim

**Done when:** `go run ./<feeder>` prints 100 updates per second with `s` increasing per stock.

## Phase 8: Redis pub/sub

**Goal:** all ws-servers show the same prices, coming from the feeder.

- [ ] Compose: `redis` (`redis:7`) + `feeder`
- [ ] Feeder: `go-redis/v9`, `PUBLISH prices <json>`
- [ ] ws-server: `SUBSCRIBE prices` → batcher; reconnect/resubscribe when Redis drops
- [ ] Remove the fake generator

**Done when:**
- Clients on two different `SERVER_ID`s see the same price within ~1 s.
- `redis-cli SUBSCRIBE prices` shows the raw messages.
- With Redis stopped, the servers keep serving the last snapshot; with Redis started again, updates resume.

## Phase 9: Frontend simulator

**Goal:** see prices changing live in a browser.

- [ ] Static `index.html`, plain JS, served by nginx or a tiny server (explain the choice)
- [ ] Load `stocks.json`, render 100 rows, keep `Map<id, rowElement>`
- [ ] Connect to `ws://localhost/ws`; redraw changed rows once per `requestAnimationFrame`
- [ ] Ignore items whose `s` is not newer
- [ ] Green flash when the price goes up, red when it goes down
- [ ] Reconnect with backoff 1s, 2s, 4s … max 30s, + 0–1s jitter
- [ ] Status line: `SERVER_ID`, last update age, messages received

**Done when:** two tabs show the same prices every second, and stopping the tab's server shows a reconnect and then the prices continue.

## Phase 10: Load test

**Goal:** numbers for the README, blog and resume.

- [ ] Go load generator: N connections through nginx at a set ramp rate
- [ ] Latency = now − newest `ts` in each batch
- [ ] Check that clients on different `SERVER_ID`s get the same prices for the same `s`
- [ ] CSV per run: connections, msgs/s, p50/p95/p99, errors, reconnects, per-server spread
- [ ] Run 1, steady: raise N until p99 > 1.5 s or errors appear
- [ ] Run 2, ramp ("9:15 market open"): connect N clients as fast as possible
- [ ] Run 3: kill a ws-server mid-run and record the reconnect time

**Done when:** CSVs and Grafana screenshots are saved, and the README has a results table, machine specs and any OS limits changed.

---

## Later (only if asked)

- Binary message format vs JSON (size/CPU)
- Gateway that hands out server addresses (direct connections, no nginx in the data path)
- Blog post draft and resume bullets (measured numbers only)

## Visibility plan

- README: demo GIF, architecture diagram, results table, Grafana screenshot
- Blog/articles: Medium / Hashnode / dev.to, r/golang, Show HN
- Get feedback from engineers (e.g. at fintech brokers)
- Resume bullets with measured numbers
- After each phase, note what was learned, what broke and which screenshots to keep (blog material)
