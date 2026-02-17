# High-Performance URL Shortener in Go

A production-ready, low-latency URL shortener built with Go 1.22+, PostgreSQL, and Redis. This project was engineered with a focus on Zero-Allocation performance, Atomic Database operations, and Clean Architecture.

## 💎 Engineering Highlights

### Zero-Allocation Encoding Engine

- **The Tech:** A custom Base62 engine utilizing fixed-size stack buffers (`[11]byte`) instead of dynamic slices.
- **The Impact:** Achieved **0 B/op** and **0 allocs/op** during the encoding phase. This eliminates Heap pressure and prevents Garbage Collection (GC) pauses, allowing the service to handle extreme request spikes with consistent sub-millisecond latency.

### Atomic "Bootstrap" Upsert Logic

- **The Tech:** Leverages PostgreSQL `ON CONFLICT` with a "Post-Insert Update" strategy to handle the ID-to-Token lifecycle.
- **The Impact:** Guarantees data integrity and prevents race conditions at the database level. By performing a single-trip atomic operation, we reduce network overhead and eliminate the need for expensive application-level distributed locks (like Redis Redlock).

### Production-Ready Observability & Resilience

- **The Tech:** Integrated **Context propagation** with strict timeouts and **Asynchronous Cache Backfilling**.
- **The Impact:** Long-running database queries are automatically cancelled via context timeouts, preventing resource exhaustion. Redis updates are handled in non-blocking background goroutines, ensuring that cache-layer latency never degrades the user’s response time.

### Containerized Orchestration

- **The Tech:** Multi-stage Docker builds coupled with a task-automated `Makefile`.
- **The Impact:** Resulting in a minimal, attack-surface-reduced production binary. The automated "One-Command" infrastructure setup (PostgreSQL, Redis, Migrations) ensures a 100% reproducible development environment across macOS, Linux, and WSL2.

## 🏗️ Architecture & Design Decisions

1. **The Encoding Engine**<br> While many implementations use external libraries, I built a custom Base62 encoder to support the full range of `uint64` (18,446,744,073,709,551,615). <br>
   **Decision:** Used a fixed-size stack array instead of slices to achieve 0 B/op during the encoding phase, making it ideal for high-throughput environments.
2. **Database Strategy** <br>
   I chose PostgreSQL for persistence and Redis for the caching layer.Decision: Implemented a "Get or Create" pattern using a single SQL query. This reduces round-trips to the database and ensures that duplicate long URLs always map to the same short code.
3. **Dependency Injection** <br>
   The handlers are decoupled from the storage layer via Interfaces.Decision: This allows for seamless unit testing using Mocks, enabling us to simulate database failures and edge cases without needing a live database connection during the CI/CD pipeline.

## ⚡ Performance Benchmarks

To verify the "Zero-Allocation" claim, run:

```bash
    go test -bench=. -benchmem ./internal/shortener
```

```
    BenchmarkEncode-12    100000000    12.5 ns/op    0 B/op    0 allocs/op
```

## 🛠️ Tech Stack

- Language: Go (Golang)
- Database: PostgreSQL 16 (Persistence)
- Cache: Redis (LRU Caching Strategy)
- Logging: slog (Structured Logging)
- Deployment: Docker, Docker Compose, Makefile

## 🛡️ Middleware & Security

The application utilizes a **Chain of Responsibility** pattern to enforce security policies and request hygiene before reaching the business logic.

### 🚦 Distributed Rate Limiting

To protect the system from abuse and ensure fair usage, a custom **Redis-backed Rate Limiter** is implemented.

- **Global State:** Unlike in-memory limiters (which reset on restart and don't scale), this limiter synchronizes state across all application replicas using Redis.
- **Atomic Lua Scripting:** We utilize custom Lua scripts to execute `INCR` and `EXPIRE` commands atomically. This prevents race conditions during high-concurrency spikes and eliminates "Zombie Keys" (keys that never expire).
- **Fail-Open Strategy:** The system prioritizes availability. If Redis becomes unreachable, the limiter defaults to "Allow" mode, ensuring genuine users are never blocked due to cache infrastructure hiccups.

#### Response Headers

Clients receive standard HTTP headers to programmatically adjust their request pace:

| Header        | Description                                                             |
| :------------ | :---------------------------------------------------------------------- |
| `Retry-After` | Seconds to wait before retrying (sent only on `429 Too Many Requests`). |

## 🚀 Getting Started

### Environment Variables

The following environment variables must be configured before running the application:

| Variable          | Description                | Example                                |
| ----------------- | -------------------------- | -------------------------------------- |
| POSTGRES_USER     | DB administrative username | postgres                               |
| POSTGRES_PASSWORD | DB administrative password | mypassword                             |
| POSTGRES_DB       | Primary database name      | shortener_db                           |
| DATABASE_URL      | Full DSN for Go connection | postgres://user:pass@localhost:5432/db |
| REDIS_ADDR        | Redis host address         | localhost                              |
| REDIS_PORT        | Redis port                 | 6379                                   |
| APP_PORT          | HTTP Server port           | 8080                                   |
| APP_HOST          | HTTP Server host           | localhost                              |

---

### Example `.env`

```env
POSTGRES_USER=postgres
POSTGRES_PASSWORD=mypassword
POSTGRES_DB=shortener_db
DATABASE_URL=postgres://postgres:mypassword@localhost:5432/shortener_db?sslmode=disable
REDIS_ADDR=localhost
REDIS_PORT=6379
APP_HOST=localhost
APP_PORT=8080
```

### Prerequisites

- Docker & Docker Compose

- Go 1.22+ (for local development)

### How to run service

```bash
make dev
```

## 🛠️ Task Automation (Makefile)

To simplify the development lifecycle, a `Makefile` is provided. This ensures consistent commands across different environments and automates common infrastructure tasks.

### Core Commands

| Command      | Description                                                                                   |
| :----------- | :-------------------------------------------------------------------------------------------- |
| `make up`    | **Initialize:** Starts the entire infrastructure (Go App, Postgres, Redis) in the background. |
| `make dev`   | **Start App:** Running the service.                                                           |
| `make logs`  | **Observe:** Streams real-time logs from the application container for debugging.             |
| `make stop`  | **Shutdown:** Stops all running containers without deleting data.                             |
| `make clean` | **Reset:** Wipes all containers and **deletes all database volumes**. Use with caution!       |

## 💻 OS Compatibility & Development Notes

This project is optimized for **Unix-based environments** (macOS and Linux) using the provided `Makefile`.

### 🪟 Windows Users

The `Makefile` uses shell-specific commands (`env`, `cat`, `xargs`) that do not run natively in PowerShell or CMD. To run the project on Windows:

#### 1. Using WSL2 (Highly Recommended)

Run the project inside the Windows Subsystem for Linux. The `Makefile` will work out of the box.

#### 2. Native PowerShell (Manual Injection)

If you prefer not to use WSL2, you must manually set the environment variables in your session before running the app:

```powershell
# Set variables for the current session
$env:DATABASE_URL="postgres://user:pass@localhost:5432/db"
$env:REDIS_ADDR="localhost"
$env:REDIS_PORT="6379"

# Run the app
go run cmd/api/main.go
```
