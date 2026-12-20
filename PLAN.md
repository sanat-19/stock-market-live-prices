# Stock Market Live Prices: Build Plan

Real-time stock price updates over WebSockets (Go), built phase by phase.

```
feeder --PUBLISH prices--> Redis <--SUBSCRIBE prices-- ws-server x3
                                                          ^
frontend-sim --WebSocket--> nginx (load balancer) --------+
```

## Progress

Order changed twice: the feeder and Redis came first, and from 2026-12-15 Docker comes next.

| # | Phase | Status |
|---|---|---|
| 1 | Go backend service skeleton | ✅ Done |
| 2 | APIs and the WebSocket endpoint | ✅ Done |
| 3 | The batcher | ✅ Done (snapshot dropped by choice) |
| 4 | Price feed simulator (feeder) | ✅ Done |
| 5 | Redis pub/sub | ✅ Pipeline works end to end (two-server + Redis-stop checks move to Phase 7) |
| 6 | Docker | ✅ Stack runs with one command (~20,000 connections on half a core) |
| 7 | Nginx load balancer + multiple servers | ✅ Done (30,000 connections through nginx, 60,000 direct with `/connect`) |
| 8 | Frontend simulator | ⬜ Next |
| 9 | Prometheus + Grafana | ✅ Done |
| 10 | Load test | ⬜ Not started |

## Rules (every phase)

- One phase at a time. Show the plan and wait for an OK. Run the "Done when" checks, show the output, and stop.
- Go, latest stable. Simple, human-readable code.
- Libraries chosen: `gorilla/mux`, `gorilla/websocket`, `logrus`, `go-redis/v9`, `godotenv`.
- Prices are int64 in paise (no floats).
- Backend structure:
  - `appconfig` loads first and holds config and shared connections (env, Redis, ...).
  - `main.go` loads appconfig, starts workers, builds the router and serves.
  - `wire.go` is added only when there is real dependency injection to do.
- Redis code lives in a `db/` folder in each app.
- No `_test.go` files. Behaviour is proved with throwaway harnesses run with `-race`.
- backend, feeder and frontend-sim live in separate folders with separate `go.mod` / `main`, and none imports another.
- Ask before creating folders.

## Repository layout

```
stock-market-live-prices/
├── stocks.json          shared: 100 stocks (id, symbol, name, start price in paise)
├── PLAN.md
├── backend/             ws-server (module stock-market)
│   ├── main.go          appconfig.Load → batcher.Run → router → ListenAndServe
│   ├── .env             PORT, SERVER_ID (loaded by godotenv)
│   ├── appconfig/       Port, ServerID, Redis client, Hub (loaded once at startup)
│   ├── db/redis.go      ConnectRedis (open + PING)
│   ├── api/             ws.go (upgrade, add to hub, ping/pong), stats.go
│   ├── router/          /healthz, /ws, /stats
│   ├── model/           PriceUpdate {id,p,s,ts}, Message {t,srv,items}
│   ├── pkg/hub/         client list, non-blocking Broadcast, per-client WriteLoop
│   └── pkg/batcher/     SUBSCRIBE prices → latest per stock → 1 batch per second → hub
└── feeder/              price simulator (module feeder)
    ├── main.go          every second: random walk for 100 stocks → PUBLISH prices
    └── db/redis.go      Redis publisher
```

## How to run it today

```bash
docker start stock-market-redis
```
```bash
cd feeder && go run .
```
```bash
cd backend && go run .
```
Then connect to `ws://localhost:8080/ws`. To see raw pub/sub:
```bash
docker exec -it stock-market-redis redis-cli SUBSCRIBE prices
```

Redis was created once with:
```bash
docker run -d --name stock-market-redis -p 6376:6379 redis:7
```

| setting | app | default |
|---|---|---|
| `PORT` | backend | 8080 |
| `SERVER_ID` | backend | ws1 |
| `REDIS_ADDR` | backend, feeder | localhost:6376 |
| `STOCKS_FILE` | feeder | ../stocks.json |

## What I want to learn

| Topic | Understand by the end |
|---|---|
| WebSocket | long-lived connections, hub, per-client writer goroutine, slow clients, ping/pong, reconnect with backoff + jitter |
| Redis pub/sub | publishers and subscribers don't know each other; channels; fire-and-forget delivery and why that's fine for prices |
| Nginx | load balancing WebSockets (`Upgrade` headers, `least_conn`, timeouts); what happens to open connections when a backend dies |
| Prometheus + Grafana | `/metrics`, scraping, counter/gauge/histogram, basic PromQL, building a Grafana panel |

---

## Phase 1: Go backend service skeleton ✅

- [x] `backend/` with gorilla/mux, `GET /healthz` → `ok`
- [x] `PORT` env (default 8080), Makefile `run` / `test` / `build`
- [ ] ~~Graceful shutdown~~ dropped by choice (plain `ListenAndServe`)

## Phase 2: APIs and the WebSocket endpoint ✅

- [x] `GET /ws` with `gorilla/websocket`
- [x] Hub: add/remove clients; per-client writer goroutine + `chan []byte` (cap 4)
- [x] Non-blocking `Broadcast`; a client whose queue is full gets disconnected
- [x] Ping every 30 s; no pong within 60 s → closed. Write deadline 10 s
- [x] `GET /stats` → number of connected clients

**Proved:** a slow client is kicked while a fast client gets 20/20 messages; Broadcast never waits.

## Phase 3: The batcher ✅

- [x] `latest map[id]Update`; accepts an update only if its `s` is newer
- [x] Every 1 s: encode the changed stocks once and broadcast `{"t":"batch","srv":...,"items":[...]}`
- [x] Empty interval: send nothing
- [ ] ~~Snapshot on connect~~ dropped by choice

**Proved:** coalescing (3 updates → only the last is sent), ordering (seq 5 after 6 is ignored), empty interval → no message.

## Phase 4: Price feed simulator (feeder) ✅

- [x] `feeder/` with its own `go.mod`; shared `stocks.json` at the repo root
- [x] Every second, for all 100 stocks: random walk ±0.5%, `s++`, `ts`
- [x] `PUBLISH prices <json>`; if Redis is down it warns and retries next second

**Proved:** `redis-cli SUBSCRIBE prices` shows 100 messages per second with `s` going up per stock.

## Phase 5: Redis pub/sub ✅

- [x] Redis in Docker: `stock-market-redis` on port 6376
- [x] Backend `appconfig` opens Redis (fatal at startup if it's down)
- [x] Batcher subscribes to `prices`, decodes, applies, broadcasts each second
- [x] Fake generator removed from the backend

**Proved:** feeder → Redis → backend → client: one batch per second with all 100 stocks, price age ≈ 0.5 s, race detector clean.

Moved to Phase 7: two servers showing the same prices, and stopping/starting Redis while running.

## Phase 6: Docker ✅

**Goal:** the whole system starts with one command.

- [x] Multi-stage `Dockerfile` for backend and for feeder (golang build → alpine, ~31-34 MB images)
- [x] `docker-compose.yml`: `redis` (1 CPU), `feeder` (1 CPU), `ws1` (0.5 CPU)
- [x] Config through env vars in compose; `stocks.json` mounted read-only into the feeder

**Proved:** `docker compose up --build` starts everything; `/healthz` is ok and `/ws` sends batches.

**First load numbers** (2026-12-20, one run, ws1 at 0.5 CPU, load tool on the same Mac inside the Docker network, 300 new connections/s):

| connections | batches delivered | price age p50 / p99 | ws1 CPU (avg) | ws1 memory |
|---|---|---|---|---|
| 1,000 | 100% | 636 / 649 ms | ~0.04 core | ~48 MB |
| 4,000 | 100% | 647 / 666 ms | ~0.08 core | ~155 MB |
| 6,000 | 100% | 660 / 774 ms | ~0.13 core | ~215 MB |
| 8,000 | 100% | 668 / 1151 ms | ~0.16 core | ~283 MB |
| 10,000 | 100% | 674 / 866 ms | ~0.21 core | ~370 MB |

That run was stopped on the way to 12,000.

**Breakpoint run** (2026-12-20, one run, same limits, 500 new connections/s, 6.4 KB per batch):

| connections | batches delivered | price age p50 / p99 | MB/s sent |
|---|---|---|---|
| 10,000 | 100% | 499 / 770 ms | 64 |
| 20,000 | 100% | 694 / 1091 ms | 128 |
| 25,000 | 98.9% | 783 / 1387 ms | 158 |
| 30,000 | 91.1% | 1003 / 2391 ms | 147 |
| 40,000 | 75.0% | 1988 / 6597 ms | 88 |

**Result:** half a core handles ~20,000 connections cleanly; it starts to slip at 25,000 and is overloaded by 30,000. No connection failed or was kicked. ws1 memory peaked at 1.6 GB (~40 KB per connection at 40,000).

**Bug found and fixed:** restarting the feeder reset `s` to 1, so the batcher ignored every price as old and clients got nothing. Now `s` starts from the current time in ms, so it's higher after a restart.

## Phase 7: Nginx load balancer + multiple servers ✅

**Goal:** 3 ws-servers behind nginx, all showing the same prices.

- [x] Compose services: `ws1`, `ws2`, `ws3` (same image, 0.5 CPU each), `nginx` (1 CPU, port 80, the only one reachable from the Mac)
- [x] `nginx.conf`: `least_conn`, `max_conns=20000` per server, `Upgrade` headers, connect timeout 2 s, read timeout 90 s

**Proved** (6 test clients through `ws://localhost/ws`):
- They land 2 / 2 / 2 on ws1, ws2, ws3.
- Same stock + same `s` on different servers: 0 price differences.
- Killing ws2: its 2 clients were back on ws1 and ws3 with prices after ~3.5 s (2 s of it is the connect timeout). The others noticed nothing.
- After ws2 returns, new clients use it; existing clients are not moved back.
- Stopping Redis for ~10 s: no client disconnected, prices paused, then resumed on their own.

**Load through nginx** (2026-12-20, one run, 3 servers at 0.5 CPU, nginx at 1 CPU with 1 worker, 500 new connections/s, load tool on the same Mac):

| target | connected | batches delivered (of target) | price age p50 / p99 | nginx CPU | each ws-server CPU |
|---|---|---|---|---|---|
| 20,000 | 20,000 | 100% | 253 / 454 ms | ~43% | ~11% |
| 30,000 | 30,000 | 99.7% | 332 / 642 ms | ~65% | ~17% |
| 40,000 | 38,112 | 97.4% | 532 / 1463 ms | ~85-97% | ~24% |
| 50,000 | 40,020 | 80.8% | 513 / 998 ms | ~97% | ~27% |
| 60,000 | 34,673 | 10.2% | 4211 / 17914 ms | ~97% | collapsed, ~40,700 slow clients kicked |

**Result:** clean to 30,000; nginx's single worker is the bottleneck, at a full core while the ws-servers use about half of their limit. The 20,000-per-server cap was never reached.

### Direct connections (nginx out of the data path)

`GET /connect` through nginx (round robin) returns one server's address; the user opens the WebSocket to that server directly. A server with `MAX_CLIENTS` users (20,000) answers 503 and nginx asks the next one.

**Same load test, same CPU limits** (2026-12-20, one run):

| target | through nginx: connected / delivered | direct: connected / delivered | nginx CPU, before → direct | each ws-server CPU, direct (limit 50%) |
|---|---|---|---|---|
| 30,000 | 30,000 / 99.7% | 30,000 / 100% | ~65% → ~0% | ~22-35% |
| 40,000 | 38,112 / 97.4% | 40,000 / 100% | ~85-97% → ~0% | ~28-31% |
| 50,000 | 40,020 / 80.8% | 50,000 / 96.7% | ~97% → ~0% | ~37-50% |
| 60,000 | 34,673 / 10.2% | 60,000 / 98.8% | ~97% → ~0% | ~37-50% |

nginx uses ~4-8% CPU while users are joining. At 61,000, 936 users got a 503 and 60,064 stayed connected. No drops or kicks. The ws-servers are the limit now.

**Second direct run, read from Prometheus** (2026-12-21, one run, 500 new connections/s, Apple M1 Pro with 16 GB, Docker limited to 8 CPUs and 8.3 GB, load tool on the same machine). Each row is the last 10 s of a step:

| users | batches sent/s | sent on time | delivery p50 / p99 | CPU per server (limit 50%) | memory, highest server | MB/s sent |
|---|---|---|---|---|---|---|
| 6,000 | 6,002 | 100% | 14 / 201 ms | 6% | 84 MB | 38 |
| 15,000 | 15,004 | 100% | 24 / 237 ms | 11% | 181 MB | 96 |
| 30,000 | 30,000 | 100% | 95 / 459 ms | 19% | 332 MB | 192 |
| 45,000 | 44,992 | 100% | 190 / 498 ms | 30% | 514 MB | 288 |
| 60,000 | 59,875 | 99.8% | 310 / 979 ms | 40% | 709 MB | 383 |

Exactly 20,000 users per server, 60,000 `/connect` answers ok, 0 full, 0 slow users disconnected. p99 rose to ~1.8 s for a moment while users were joining around 50,000.

- "Sent" is what the servers wrote, not what users received (the load tool's own output was not saved).
- "Delivery" starts when the batch is ready, so it is not the same as the price age in the tables above.
- 60,000 is also our own cap (3 × `MAX_CLIENTS`), so this is not the breaking point. Repeat before quoting.

Don't compare absolute price age between runs: it includes a fixed offset between the feeder's and batcher's ticks that changes on every restart (~0.2 s in the nginx run, ~0.9 s in the direct run).

**Cost:** every server is reachable by users (own address, own TLS in production), and clients need one extra request.

## Phase 8: Frontend simulator

**Goal:** see prices changing live in a browser.

- [ ] Static `index.html`, plain JS, served by nginx
- [ ] Load `stocks.json` once, render 100 rows (symbol, name, price), keep `Map<id, rowElement>`
- [ ] `fetch('/connect')`, then open the WebSocket to the returned url; redraw changed rows once per `requestAnimationFrame`
- [ ] Ignore items whose `s` is not newer; green/red flash
- [ ] Reconnect (call `/connect` again) with backoff 1s, 2s, 4s … max 30s, + 0–1s jitter
- [ ] Status line: `SERVER_ID`, last update age, messages received

**Done when:** two tabs show the same prices every second (maybe on different servers), and killing a tab's server shows a reconnect and then prices continue.

## Phase 9: Prometheus + Grafana

**Goal:** see what each ws-server is doing. Explain the concepts first, and the PromQL for every panel.

- [x] `prometheus` (port 9090) scraping all 3 servers every 1s; `grafana` (port 3000) with Prometheus added automatically
- [x] `/metrics` on every server, defined in `backend/pkg/metrics`:

| stat | type | added in |
|---|---|---|
| `ws_connections` | gauge | hub.go |
| `ws_messages_sent_total` | counter | client.go |
| `ws_bytes_sent_total` | counter | client.go |
| `ws_delivery_seconds` (batch ready → written to a user) | histogram | client.go |
| `ws_slow_clients_total` | counter | hub.go |
| `prices_received_total{result="accepted\|ignored"}` | counter | batcher.go |
| `connect_requests_total{result="ok\|full"}` | counter | connect.go |
| CPU, memory, goroutines | free from the Go library | |

- [x] Dashboard, loaded automatically from `monitoring/grafana/dashboard.json` (12 panels, opens at `localhost:3000`)

**Done when:** Grafana at `localhost:3000` shows live connections per server, and running `ws_connections` in Prometheus shows one line per server.

## Phase 10: Load test

**Goal:** numbers for the README, blog and resume.

- [ ] Go load generator: N connections through nginx at a set ramp rate
- [ ] Latency = now − `ts`; cross-server price consistency check
- [ ] CSV per run: connections, msgs/s, p50/p95/p99, errors, reconnects, per-server spread
- [ ] Runs: steady (raise N until p99 > 1.5 s), ramp ("9:15 market open"), kill a server mid-run

**Done when:** CSVs and Grafana screenshots are saved, and the README has a results table, machine specs and any OS limits changed.

---

## What each remaining phase proves

| Phase | Claim it lets you make |
|---|---|
| 6 Docker | The whole system is reproducible: one command starts it anywhere, configured only by env vars. |
| 7 Nginx + 3 servers | WebSocket fan-out **scales horizontally**: add servers to add capacity; every server shows the same data (Redis), and a dead server's clients recover on the others. |
| 8 Frontend | A real user sees it working, and the client handles ordering and reconnects (backoff + jitter, no reconnect storm). |
| 9 Prometheus + Grafana | You can **operate** it: see connections, throughput and drops per server live. |
| 10 Load test | The **numbers**: max connections per server, p99 latency, reconnect time after a failure. |

## Later (only if asked)

- Binary message format vs JSON (size/CPU)
- Blog post draft and resume bullets (measured numbers only)

## Blog notes so far

- One slow client used to block everyone → per-client queue + non-blocking send + disconnect when full.
- Ping/pong: writes "succeed" into the OS buffer even to a dead client; ping + read deadline finds it in ~60 s.
- Batching: coalescing merges repeated updates of one stock inside a second.
- JSON batch ≈ 3.3 KB for ~65 stocks (~50 bytes per stock); encoded once for all clients.
- End-to-end price age ≈ 0.5 s: about half the 1 s batch interval, because feeder and batcher ticks aren't in sync.
- Redis pub/sub is fire-and-forget: fine for prices, because the next second brings a newer price anyway.

## Visibility plan

- README: demo GIF, architecture diagram, results table, Grafana screenshot
- Blog/articles: Medium / Hashnode / dev.to, r/golang, Show HN
- Get feedback from engineers (e.g. at fintech brokers)
- Resume bullets with measured numbers
- After each phase, note what was learned, what broke and which screenshots to keep (blog material)
