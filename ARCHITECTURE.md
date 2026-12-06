# Highly Available Three-Tier Web Application Architecture

Architecture specification for a highly available three-tier web application built with **React.js**, **Go (Gin)**, **PostgreSQL**, **Nginx**, **Docker**, **Docker Compose**, **Prometheus**, and **Grafana**.

---

## 1. High-Level System Architecture

```mermaid
flowchart TD
    Client["Client Browser"] -->|"HTTP/HTTPS :80 / :443"| EdgeLB["Nginx Edge Load Balancer"]

    subgraph EdgeNet["Network: edge_net"]
        EdgeLB -->|"Static Assets / SPA (/)"| Frontend["Presentation Tier: React SPA (Nginx Static)"]
    end

    subgraph AppNet["Network: app_net"]
        API1["Go/Gin Instance 1"]
        API2["Go/Gin Instance 2"]
        API3["Go/Gin Instance 3"]
    end

    EdgeLB -->|"Round-Robin / Least-Conn (/api/*)"| API1 & API2 & API3

    subgraph DBNet["Network: db_net (internal)"]
        PGPrimary[("PostgreSQL Primary")]
        PGStandby[("PostgreSQL Standby")]
        PGPrimary -->|"WAL Streaming Replication"| PGStandby
    end

    API1 & API2 & API3 -->|"Writes + Strong Reads"| PGPrimary
    API1 & API2 & API3 -.->|"Optional Read Queries"| PGStandby

    subgraph MonNet["Network: monitoring_net"]
        Prom["Prometheus"] -->|"Scrape /metrics"| API1 & API2 & API3
        Prom -->|"Scrape Metrics"| NginxExp["Nginx Exporter"]
        Prom -->|"Scrape Metrics"| PGExp1["Postgres Exporter (Primary)"]
        Prom -->|"Scrape Metrics"| PGExp2["Postgres Exporter (Standby)"]
        EdgeLB --- NginxExp
        PGPrimary --- PGExp1
        PGStandby --- PGExp2
        Grafana["Grafana (:3000)"] -->|"PromQL Queries"| Prom
    end
```

### Network Segmentation (Docker Compose Networks)

Isolating traffic across dedicated bridge networks prevents the presentation tier or external edge from directly accessing databases:

| Network | Purpose | Attached Services | Internal Only |
| :--- | :--- | :--- | :--- |
| `edge_net` | Public ingress & static web serving | `nginx-lb`, `frontend` | No |
| `app_net` | Reverse proxy to stateless API replicas | `nginx-lb`, `api-1`, `api-2`, `api-3` | Yes |
| `db_net` | Database access & WAL replication | `api-1..3`, `pg-primary`, `pg-standby`, `pg-exporter-*` | Yes |
| `monitoring_net` | Metrics collection & visualization | `prometheus`, `grafana`, `api-1..3`, `*-exporter` | Partially (`grafana` exposed) |

---

## 2. Component Responsibilities

### 1. Nginx Load Balancer (`nginx-lb`)
- **Single Ingress Point:** Exposes ports `80` / `443` to external clients and terminates TLS (when configured).
- **Path-Based Routing:**
  - `/` → proxies to the **Presentation Tier** (`frontend`).
  - `/api/*` → load-balances across the **Application Tier** (`api-1`, `api-2`, `api-3`).
- **Load Balancing & Passive Health Detection:** Distributes API traffic using `least_conn` (or `round_robin`) with `max_fails` and `fail_timeout` directives, plus `proxy_next_upstream` to transparently retry failed idempotent requests on healthy nodes.
- **Cross-Cutting Concerns:** Injects `X-Request-ID`, `X-Forwarded-For`, and security headers; handles gzip compression and optional rate limiting; exposes `/stub_status` internally for `nginx-exporter`.

### 2. Presentation Tier (`frontend` — React.js)
- **Stateless Static Delivery:** Multi-stage build compiles React into optimized static assets (`dist/`), served by a lightweight, non-root Nginx container.
- **SPA Routing:** Serves `index.html` fallback for client-side routes.
- **API Integration:** Calls relative `/api/...` endpoints through `nginx-lb`, avoiding CORS overhead and hardcoded backend hostnames.
- **Health Endpoint:** Exposes `/healthz` for container-level health checks.

### 3. Application Tier (`api-1`, `api-2`, `api-3` — Go / Gin)
- **Stateless Business Logic:** Multiple identical Go/Gin instances allow horizontal scaling and zero-downtime rolling updates.
- **Middleware Stack:** Request ID propagation, structured JSON logging, panic recovery, request timeouts, and Prometheus HTTP metrics instrumentation.
- **Connection Pooling:** Maintains bounded `pgx`/`database/sql` pools to PostgreSQL so concurrent requests across replicas do not exhaust `max_connections`.
- **Health & Readiness Endpoints:**
  - `/health/live`: Confirms the HTTP server process is responsive.
  - `/health/ready`: Verifies active database pool connectivity before accepting traffic.
- **Graceful Shutdown:** Catches `SIGTERM` to drain in-flight HTTP requests and close DB connections cleanly during restarts.
- **Metrics Endpoint:** Exposes `/metrics` with RED metrics (Request rate, Errors, Duration), Go runtime stats, and DB pool saturation metrics.

### 4 & 6. Database Tier & Replication (`pg-primary` & `pg-standby`)
- **PostgreSQL Primary (`pg-primary`):**
  - Source of truth for all writes (`INSERT`, `UPDATE`, `DELETE`), schema migrations, and strong-consistency reads.
  - Configured with `wal_level = replica`, `max_wal_senders`, physical replication slots (preventing premature WAL deletion before standby catches up), and a dedicated `replicator` role.
- **PostgreSQL Standby (`pg-standby`):**
  - Bootstrapped via `pg_basebackup` from `pg-primary` and runs in hot-standby mode (`standby.signal`) receiving continuous asynchronous WAL streaming.
  - Serves read-only queries (for lag-tolerant reads) and remains warm for rapid promotion.
- **Persistence:** Both nodes store data on dedicated Docker named volumes (`pg_primary_data`, `pg_standby_data`).
- **Failover Note:** In a 2-node Docker Compose setup, crashed containers recover automatically via Docker restart policies, while promoting `pg-standby` to primary on permanent primary loss is a manual/scripted step (`pg_ctl promote`) to avoid split-brain. Fully automated consensus leader election requires a 3-node quorum manager (e.g., Patroni + etcd).

### 5. Health Checks & Automatic Recovery
High availability is enforced at three layers:
1. **Docker `healthcheck` Probes:**
   - `pg-primary`: `pg_isready`
   - `pg-standby`: `pg_isready` + standby recovery check
   - `api-*`: HTTP probe to `/health/ready`
   - `frontend`: HTTP probe to `/healthz`
   - `nginx-lb`: HTTP probe to internal `/nginx-health`
2. **Ordered Startup (`depends_on` + `condition: service_healthy`):** Ensures `pg-standby` initializes after `pg-primary` is ready, and `api-*` instances wait for `pg-primary` before starting.
3. **Self-Healing:**
   - **Container level:** `restart: unless-stopped` restarts crashed services automatically.
   - **Traffic level:** Nginx drops failing Go/Gin instances after consecutive failed probes (`max_fails`) and re-admits them after `fail_timeout` once healthy again.

### 7. Monitoring & Observability (`prometheus`, `grafana`, exporters)
- **Exporters:**
  - `nginx-exporter`: Collects active connections, accepted/handled requests, and connection states from `nginx-lb`.
  - `postgres-exporter-primary` & `postgres-exporter-standby`: Collect connection counts, cache hit ratio, transaction rates, deadlocks, and **replication lag (bytes & seconds)**.
  - Go/Gin `/metrics`: Collects endpoint latency histograms, HTTP status codes, and DB connection pool wait counts.
- **Prometheus:** Periodically scrapes all targets over `monitoring_net` (e.g., every 15s) and evaluates alerting rules (instance down, high 5xx rate, replication lag threshold, DB connection saturation).
- **Grafana:** Pre-provisioned with Prometheus as a datasource and version-controlled JSON dashboards covering Edge Traffic, Go/Gin API Latency & Errors, and PostgreSQL Replication Health.

---

## 3. Communication Flows

1. **Initial Page Load (`GET /`)**
   - `Client` → `nginx-lb` → `frontend` → returns React HTML/JS/CSS bundle.
2. **Write Request (`POST / PUT / DELETE /api/...`)**
   - `Client` → `nginx-lb` → selects healthy `api-N` → executes transaction on `pg-primary` → commits to WAL → returns HTTP response → `pg-primary` streams WAL changes asynchronously to `pg-standby`.
3. **Read Request (`GET /api/...`)**
   - `Client` → `nginx-lb` → selects healthy `api-N` → queries `pg-standby` (for read-scaling endpoints, falling back to `pg-primary` if standby is unavailable) or `pg-primary` (for read-after-write consistency).
4. **Instance Failure & Recovery**
   - `api-2` crashes → `nginx-lb` detects failed connection/5xx, retries on `api-1`/`api-3`, and marks `api-2` down for `fail_timeout` → Docker detects failed `healthcheck` and restarts `api-2` → `/health/ready` passes after DB pool connects → `nginx-lb` resumes routing traffic to `api-2`.
5. **Telemetry Collection**
   - `prometheus` pulls metrics from `api-1..3`, `nginx-exporter`, and `postgres-exporter-*` → `grafana` queries `prometheus` via PromQL for live dashboards.

---

## 4. Project Folder Structure

```text
ha-three-tier-aws/
├── ARCHITECTURE.md                     # System architecture, diagrams, and design decisions
├── docker-compose.yml                  # Orchestrates all tiers, networks, volumes, and healthchecks
├── .env.example                        # Template for DB credentials, ports, and replication settings
├── Makefile                            # Convenience targets (up, down, logs, scale, db-promote)
├── README.md                           # Architecture overview and operational runbook
│
├── nginx/                              # Edge Load Balancer
│   ├── Dockerfile
│   ├── nginx.conf                      # Main config (worker limits, logging, gzip, upstreams)
│   └── conf.d/
│       └── default.conf                # Routing (/ -> frontend, /api -> backend), health & status endpoints
│
├── frontend/                           # Presentation Tier (React.js)
│   ├── Dockerfile                      # Multi-stage: Node build -> lightweight Nginx static server
│   ├── nginx.conf                      # SPA fallback routing (try_files) & /healthz
│   ├── package.json
│   └── src/
│       ├── api/                        # HTTP client targeting relative /api/* paths
│       ├── components/
│       └── pages/
│
├── backend/                            # Application Tier (Go / Gin)
│   ├── Dockerfile                      # Multi-stage: Go static binary -> minimal distroless/alpine image
│   ├── go.mod
│   ├── cmd/
│   │   └── server/
│   │       └── main.go                 # Entrypoint, server bootstrap, graceful shutdown
│   ├── internal/
│   │   ├── config/                     # Env config (primary DSN, standby DSN, server ports)
│   │   ├── database/                   # Primary/standby pool setup, readiness ping, migrations
│   │   ├── handler/                    # HTTP & health/readiness handlers
│   │   ├── middleware/                 # Request ID, structured logging, recovery, Prometheus metrics
│   │   ├── repository/                 # Data access layer (read/write DB routing)
│   │   └── service/                    # Business logic
│   └── migrations/                     # Versioned SQL schema migrations
│
├── postgres/                           # Database Tier (Primary & Standby)
│   ├── primary/
│   │   ├── postgresql.conf             # WAL level, max_wal_senders, replication slots
│   │   ├── pg_hba.conf                 # Replication auth rules restricted to db_net
│   │   └── init/
│   │       └── 01-create-replicator.sql
│   └── standby/
│       └── docker-entrypoint.sh        # Runs pg_basebackup on empty volume & starts hot standby
│
└── monitoring/                         # Observability Stack
    ├── prometheus/
    │   ├── prometheus.yml              # Scrape configs for Go/Gin, Nginx, and Postgres exporters
    │   └── alerts.yml                  # Alert rules (node down, high 5xx, replication lag)
    └── grafana/
        └── provisioning/
            ├── datasources/
            │   └── prometheus.yml      # Auto-configured Prometheus datasource
            └── dashboards/
                ├── dashboard.yml       # Dashboard provider config
                ├── api-overview.json   # Go/Gin RED metrics & runtime stats
                ├── postgres-ha.json    # Primary/standby connections & replication lag
                └── nginx-traffic.json  # Request rate, active connections, upstream errors
```
