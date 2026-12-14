# Stock Market Live Prices: Build Plan

Real-time stock price updates over WebSockets (Go), built phase by phase.

```
feeder --PUBLISH prices--> Redis <--SUBSCRIBE prices-- ws-server x3
                                                          ^
frontend-sim --WebSocket--> nginx (load balancer) --------+
```

## Progress

Order changed on 2026-12-14: the feeder and Redis come first, and Docker / nginx / Grafana come after the frontend.

| # | Phase | Status |
|---|---|---|
| 1 | Go backend service skeleton | ✅ Done |
| 2 | APIs and the WebSocket endpoint | ✅ Done (slow-client unit test skipped: no test files) |
| 3 | The batcher | ✅ Done (snapshot dropped by choice) |
| 4 | Price feed simulator (feeder) | ✅ Done |
| 5 | Redis pub/sub | 🟡 Feeder publishes; backend subscriber next |
| 6 | Frontend simulator | ⬜ Not started |
| 7 | Docker | ⬜ Not started |
| 8 | Nginx load balancer | ⬜ Not started |
| 9 | Prometheus + Grafana | ⬜ Not started |
| 10 | Load test | ⬜ Not started |

## Rules (every phase)

- One phase at a time. Show the plan and wait for an OK. Run the "Done when" checks, show the output, and stop.
- Go, latest stable. Simple, human-readable code.
- Libraries chosen: `gorilla/mux`, `gorilla/websocket`, `logrus`, `go-redis/v9`, `godotenv`.
- Prices are int64 in paise (no floats).
- Config via env vars with defaults (`PORT`, `SERVER_ID`, `REDIS_ADDR`, ...). The backend also loads `backend/.env`.
- No `_test.go` files. Behaviour is proved with throwaway harnesses run with `-race`.
- backend, feeder and frontend-sim live in separate folders with separate `go.mod` / `main`, and none imports another.
- Redis code lives in a `db/` folder in each app.
- Ask before creating folders.

## Repository layout

```
stock-market-live-prices/
├── stocks.json        shared: 100 stocks (id, symbol, name, start price in paise)
├── backend/           ws-server (module stock-market)
│   ├── main.go        wires hub + batcher + router; loads .env
│   ├── api/           HTTP handlers: ws.go, stats.go
│   ├── router/        routes only
│   ├── model/         PriceUpdate, Message
│   ├── pkg/hub/       client list, Broadcast, per-client WriteLoop, ping/pong
│   ├── pkg/batcher/   latest price per stock, 1 batch per second
│   └── db/            (next) Redis subscriber
└── feeder/            price simulator (module feeder)
    ├── main.go        random walk every second
    └── db/redis.go    Redis publisher
```

Redis runs in Docker:
```bash
docker run -d --name stock-market-redis -p 6376:6379 redis:7
```

## What I want to learn

| Topic | Understand by the end |
|---|---|
| WebSocket | long-lived connections, hub, per-client writer goroutine, slow clients, ping/pong, reconnect with backoff + jitter |
| Redis pub/sub | publishers and subscribers don't know each other; channels; fire-and-forget delivery and why that's fine for prices |
| Nginx | load balancing WebSockets (`Upgrade` headers, `least_conn`, timeouts); what happens to open connections when a backend dies |
| Prometheus + Grafana | `/metrics`, scraping, counter/gauge/histogram, basic PromQL, building a Grafana panel |

---

## Phase 1: Go backend service skeleton ✅

**Goal:** a runnable ws-server with nothing real in it yet.

- [x] Repository layout: `backend/` for ws-server
- [x] `main.go` starts HTTP on `PORT` (default 8080)
- [x] `GET /healthz` → 200 `ok` (gorilla/mux)
- [ ] ~~Graceful shutdown~~ dropped by choice (plain `ListenAndServe`)
- [x] Makefile: `run`, `test`, `build`

## Phase 2: APIs and the WebSocket endpoint ✅

**Goal:** a client can connect over WebSocket and receive messages.

- [x] Library: `gorilla/websocket`
- [x] `GET /ws` upgrades to WebSocket
- [x] Hub: adds and removes clients on connect/disconnect
- [x] Per-client writer goroutine + `chan []byte` (cap 4)
- [x] Non-blocking `Broadcast`; a client whose queue is full gets disconnected
- [x] Ping every 30 s; clients with no pong within 60 s are closed
- [x] `GET /stats` → number of connected clients
- [x] Message format in `backend/model/message.go`

## Phase 3: The batcher ✅

**Goal:** turn many price updates into one message per second per client.

- Input: `{"id": 1, "p": 293150, "s": 1042, "ts": 1765650000000000000}`
- Batch: `{"t": "batch", "srv": "ws1", "items": [...]}`

- [x] Input channel; `latest map[id]Update`; accepts an update only if its `s` is newer
- [x] Every 1 s: encode the changed stocks once and broadcast
- [x] Empty interval: send nothing (ping keeps the connection alive)
- [ ] ~~Snapshot on connect~~ dropped by choice: new clients fill in from batches (~3 s for 98/100 stocks)

**Proved:** coalescing (3 updates → only the last is sent), ordering (seq 5 after 6 is ignored), empty interval → no message.

## Phase 4: Price feed simulator (feeder) ✅

**Goal:** a separate app that produces prices for 100 stocks.

- [x] `feeder/` with its own `go.mod`
- [x] Shared `stocks.json` at the repo root (id, symbol, name, start price in paise); `STOCKS_FILE` env, default `../stocks.json`
- [x] Every second, for every stock: random walk ±0.5%, increment `s`, set `ts`
- [x] Publishes each update to Redis channel `prices` (`feeder/db/redis.go`, `REDIS_ADDR` default `localhost:6376`)
- [x] If Redis is down: log a warning and retry next second

**Done:** `redis-cli SUBSCRIBE prices` shows 100 messages per second with `s` going up per stock.

## Phase 5: Redis pub/sub 🟡

**Goal:** all ws-servers show the same prices, coming from the feeder.

- [x] Redis in Docker: `stock-market-redis` on port 6376
- [x] Feeder: `PUBLISH prices <json>`
- [x] Backend: `PORT` and `SERVER_ID` env vars (+ `.env` via godotenv)
- [x] Remove the fake generator from the backend
- [ ] Backend `db/`: `SUBSCRIBE prices` → batcher input; reconnect/resubscribe when Redis drops
- [ ] `REDIS_ADDR` in `backend/.env`

**Done when:**
- `docker exec -it stock-market-redis redis-cli SUBSCRIBE prices` shows the raw messages. ✅
- Two backend servers (`PORT=8080 SERVER_ID=ws1` and `PORT=8081 SERVER_ID=ws2`) send the same price for the same stock within ~1 s.
- With Redis stopped, the servers keep running; with Redis started again, updates resume.

## Phase 6: Frontend simulator

**Goal:** see prices changing live in a browser.

- [ ] Static `index.html`, plain JS, served by a tiny static server for now (nginx later)
- [ ] Load `stocks.json` once, render 100 rows (symbol, name, price), keep `Map<id, rowElement>`
- [ ] Connect to `ws://localhost:8080/ws` (via nginx later); redraw changed rows once per `requestAnimationFrame`
- [ ] Ignore items whose `s` is not newer
- [ ] Green flash when the price goes up, red when it goes down
- [ ] Reconnect with backoff 1s, 2s, 4s … max 30s, + 0–1s jitter
- [ ] Status line: `SERVER_ID`, last update age, messages received

**Done when:** two tabs show the same prices every second, and stopping the server shows a reconnect and then the prices continue.

## Phase 7: Docker

**Goal:** everything runs with one command.

- [ ] Multi-stage `Dockerfile` for backend and feeder (golang → small runtime image)
- [ ] `docker-compose.yml`: redis, feeder, one backend

**Done when:** `docker compose up --build`, then `ws://localhost:8080/ws` gets batches and `/healthz` works.

## Phase 8: Nginx load balancer

**Goal:** 3 ws-servers behind nginx.

- [ ] Compose services: `ws1`, `ws2`, `ws3`, `nginx`
- [ ] `upstream` with `least_conn`, `proxy_http_version 1.1`, `Upgrade` / `Connection "upgrade"`, long `proxy_read_timeout`
- [ ] nginx also serves the frontend

**Done when:** 6 connections through `ws://localhost/ws` land on different servers (visible from `srv`), and stopping one server makes its clients reconnect to another.

## Phase 9: Prometheus + Grafana

**Goal:** see what each ws-server is doing. Explain the concepts first, and the PromQL for every panel.

- [ ] `/metrics`: `ws_connections` (gauge), `ws_messages_sent_total`, `ws_bytes_sent_total`, `ws_dropped_messages_total`, `broadcast_seconds` (histogram), Go runtime metrics
- [ ] `prometheus` scraping all 3 servers
- [ ] `grafana` with a provisioned dashboard: connections per server, messages/s, bytes/s, dropped messages, goroutines, memory

**Done when:** Grafana at `localhost:3000` shows live connections per server, and running `ws_connections` in Prometheus at `localhost:9090` shows one line per server.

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

## Blog notes so far

- One slow client used to block everyone → per-client queue + non-blocking send + disconnect when full.
- Ping/pong: writes "succeed" into the OS buffer even to a dead client; ping + read deadline finds it in ~60 s.
- Batching: ~100 updates/s in → ~60–65 stocks per 1 s batch out (coalescing).
- JSON batch ≈ 3.3 KB for ~65 stocks (~50 bytes per stock); encoded once for all clients.
- Without a snapshot, a new client fills 60/100 stocks after 1 s, 98/100 after 3 s.

## Visibility plan

- README: demo GIF, architecture diagram, results table, Grafana screenshot
- Blog/articles: Medium / Hashnode / dev.to, r/golang, Show HN
- Get feedback from engineers (e.g. at fintech brokers)
- Resume bullets with measured numbers
- After each phase, note what was learned, what broke and which screenshots to keep (blog material)
