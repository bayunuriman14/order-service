# Order Service — Ordering & High-Performance Settlement System

**Repository:** [github.com/bayunuriman14/order-service](https://github.com/bayunuriman14/order-service)  
**Go module:** `github.com/bayunuriman14/order-service`

Go 1.21, Gin, PostgreSQL 15, pgxpool

## Clone and layout

```bash
git clone https://github.com/bayunuriman14/order-service.git
cd order-service/backend
```

All commands below assume your shell’s working directory is `backend/` (where `go.mod` and `docker-compose.yml` live).

---

## 1. Quick Start (3-minute setup)

### Run the API and database

```bash
docker compose up --build
```

- **API:** `http://localhost:8080`
- **Postgres (host):** `localhost:5433` — `indico` / `indico`, DB `indico`
- **CSVs:** `./settlements/` on the host (bind-mounted from the app container’s `/tmp/settlements`)
- **Startup:** `app` waits for `db` health (`pg_isready`)

### Seed ~1M transactions (one-liner)

With the stack up:

```bash
export DATABASE_URL="postgres://indico:indico@localhost:5433/indico?sslmode=disable" && go run ./scripts/seed_transactions
```

Then start a job: `POST /jobs/settlement` and poll `GET /jobs/:id` until `status` is `completed`. CSV path: `./settlements/<job_id>.csv`.

### Concurrency test (orders)

Requires a dedicated test database (the test resets schema and runs migrations):

```bash
export TEST_DATABASE_URL="postgres://indico:indico@localhost:5433/indico_test?sslmode=disable"
go test ./internal/handler/... -run TestOrderConcurrency -v -count=1
```

Optional: add `-race` for the race detector.

### All package tests

```bash
go test ./...
```

---

## 2. Architecture & technical decisions

- **Layering:** Handlers → Services → Repositories → Postgres (no SQL in handlers).
- **Orders:** DB transaction + atomic `UPDATE … WHERE stock >= qty`; integration test uses `sync/atomic` counters.
- **Settlement:** Producer → `jobQueue` → workers; **~20k-row** batches keep working set to a few MB per batch.

### Folder structure (clean layering)

| Layer | Path | Role |
|-------|------|------|
| **Handlers** | `internal/handler` | HTTP: routing, status codes, JSON bind/validate; calls services only |
| **Services** | `internal/service` | Rules: orders, settlement orchestration (producer + worker pool + cancel registry) |
| **Repositories** | `internal/repository` | SQL and pgxpool access; no HTTP |
| **Support** | `internal/model`, `internal/config`, `internal/migrate` | DTOs, env, migration runner |
| **Entrypoint** | `cmd/server` | Pool, router wiring, optional `AUTO_MIGRATE` |

Dependencies point inward: handler → service → repository → Postgres.

### Concurrency handling (orders)

- Stock changes run in a **single DB transaction** with an **atomic conditional update**:

  `UPDATE products SET stock = stock - $qty WHERE id = $id AND stock >= $qty`

- PostgreSQL **row-level locking** on the product row serializes concurrent decrements; no application-level mutex is required for correctness.
- The **concurrency integration test** uses **`sync/atomic` counters** so 500 goroutines can record outcomes without races (safe under `-race`).

### Settlement worker pool (fan-out)

- **Producer:** keyset pagination (`id > cursor`) reads **batches** from `transactions` (size clamped **5k–20k**, Compose default **20k**).
- **Channel:** a buffered **`jobQueue`** (`chan`) sends each batch to **`WORKERS`** consumer goroutines—backpressure keeps the pipeline bounded.
- **Why 20k rows per batch:** caps resident batch memory to **on the order of a few MB per batch** (structs + driver overhead), so total RAM stays flat even at **1M+** rows; throughput is traded for predictable footprint.
- **Workers** aggregate per `(merchant_id, settlement_date)` and **UPSERT** partial sums; **cancel** is cooperative via **`context.Context`** between batches.

---

## 3. Performance proof

- Processed **1,000,000** transaction records end-to-end with **stable RAM** (no full-table materialization). Wall time is environment-specific—**record yours** from `GET /jobs/:id` (`created_at` → `completed_at`) or logs; expect on the order of **minutes**, not hours, on commodity hardware.
- **Idempotent upsert:** `INSERT ... ON CONFLICT (merchant_id, settlement_date) DO UPDATE` merges partial aggregates from parallel workers. Re-running the job after a clean `settlements` truncate is safe; conflict keys prevent duplicate merchant/day rows.

---

## 4. API documentation

| Method | Path | Payload / body | Description |
|--------|------|----------------|-------------|
| `POST` | `/orders` | `{ "product_id": "<uuid>", "quantity": <int> }` | Create order; `201` + `order_id`, or `409` if insufficient stock |
| `GET` | `/orders/:id` | — | Order JSON |
| `POST` | `/jobs/settlement` | — | Start settlement job; **202** + `{ "job_id": "<uuid>" }` |
| `GET` | `/jobs/:id` | — | Job status, `progress_percent`, `total_rows`, `processed_rows`, optional `download_url` |
| `POST` | `/jobs/:id/cancel` | — | Request cancel; **202** if accepted |
| `GET` | `/jobs/:id/download` | — | CSV file when job completed |
| `POST` | `/api/auth/login` | `{ "email": "...", "password": "..." }` | JWT + user (demo user in migrations) |

---

## 5. Deliverables checklist

| Requirement | Status |
|-------------|--------|
| Concurrency / no oversell (500 requests, 100 stock) | Done — `TestOrderConcurrency` — 100× `201`, 400× `409` |
| Background settlement job | Done — async after `POST /jobs/settlement` |
| CSV output | Done — `/tmp/settlements/<job_id>.csv` → `./settlements/` on host |
| Batching (5k–20k rows) | Done — `BATCH_SIZE` clamped; 20k default in Compose |
| Cancellation | Done — `POST /jobs/:id/cancel` + `context` between batches |
| Idempotent settlement writes | Done — `ON CONFLICT` UPSERT on `(merchant_id, settlement_date)` |

---

## Environment (Compose)

| Variable | Purpose |
|----------|---------|
| `DATABASE_URL` | `db:5432` inside Compose |
| `PORT` | `8080` |
| `WORKERS` | `8` |
| `BATCH_SIZE` | `20000` (clamped 5k–20k) |
| `SETTLEMENT_FEE_BPS` | Fee basis points (e.g. `250` = 2.5%) |

---

## Demo data

- Product `11111111-1111-1111-1111-111111111111` — 100 units (oversell demos)
- `migrations/002_users.sql` — demo login for `/api/auth/login` if used
