# TaskFlow Engine — Architecture & Implementation Plan (v1.2)

**Project:** Distributed Job Processing System  
**Goal:** Build a reliable, PostgreSQL-backed background job processing system using Go.

---

## 1. High-Level Architecture

```text
Client / React Dashboard
        │  (Creates jobs, checks job status)
        ▼
Go REST API (cmd/api)
        │  (Validation · Auth · Job submission)
        ▼
Service Layer (internal/jobs/service)
        │  (Business logic · Idempotency · Job management)
        ▼
PostgreSQL — Durable Job Queue
        │  (Jobs · Attempts · Status · Leases · Retry schedule)
        ▼
Go Background Workers (cmd/worker)
        │  (Claim · Execute · Retry · Complete)
        ▼
External Services
        (Email · Invoice · Notifications · API integrations)
```

---

## 2. Project Folder Structure

### Target Layout (v1.2 Plan)

```text
taskflow-engine/
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── worker/
│       └── main.go
├── internal/
│   ├── config/              # (Currently: internal/platform/config)
│   ├── logger/              # (Currently: internal/platform/logger)
│   ├── api/                 # (Currently: internal/transport/http)
│   ├── job/                 # (Currently: internal/jobs/domain)
│   ├── service/             # (Currently: internal/jobs/service)
│   ├── store/postgres/      # (Currently: internal/platform/database + internal/jobs/repository)
│   └── worker/              # (Currently: internal/queue/* + internal/workers/*)
├── migrations/
├── integration/
├── deployments/
├── docs/
├── .env.example
├── .gitignore
├── docker-compose.yml       # (Pending)
├── go.mod
└── README.md
```

> **Note on current repository layout:** The repository was initialized with `internal/platform/{config,database,logger}`, `internal/transport/http`, `internal/jobs/{domain,repository,service}`, `internal/queue/{claim,recovery,scheduler}`, and `internal/workers/{executor,heartbeat,pool}`. Existing M1 packages currently live in those paths.

---

## 3. Job Lifecycle

Jobs transition through five primary states:

| State | Meaning |
| --- | --- |
| `PENDING` | Waiting to be claimed by a worker |
| `PROCESSING` | Currently leased/owned by an active worker |
| `COMPLETED` | Executed successfully |
| `DEAD` | Permanently failed or exhausted all retry attempts (DLQ) |
| `CANCELLED` | Cancellation requested and completed for eligible jobs |

---

## 4. Core Engineering Concepts

| Concept | Purpose |
| --- | --- |
| `FOR UPDATE SKIP LOCKED` | Safe concurrent job claiming across multiple workers |
| Idempotency | Prevent duplicate side effects on retries or duplicate requests |
| Lease | Time-bounded ownership to detect crashed/stalled workers |
| Heartbeat | Periodically renew an active worker's lease |
| Fencing token | Reject stale writes from a worker whose lease expired |
| Exponential backoff | Space out retries to avoid overwhelming downstream services |
| Recovery | Reclaim expired `PROCESSING` jobs back to `PENDING` or `DEAD` |
| Dead Letter Queue (`DEAD`) | Retain exhausted jobs for inspection and manual replay |

**Delivery Guarantee:** At-least-once execution. Exactly-once external side effects are not guaranteed by the queue alone and must rely on idempotent handlers/keys.

---

## 5. Implementation Roadmap

### M1 — Project Setup *(In Progress / Core Complete)*
- [x] Go module (`go.mod`) and `.env.example`
- [x] Environment configuration (`internal/platform/config/config.go`)
- [x] Structured logging with `log/slog` (`internal/platform/logger/logger.go`)
- [x] HTTP server with graceful shutdown (`cmd/api/main.go`, `internal/transport/http/server.go`)
- [x] `GET /health` endpoint with `200 OK` JSON & `405 Method Not Allowed` enforcement
- [x] `POST /jobs` request parsing and field validation (`internal/jobs/domain/job.go`, `internal/jobs/service/service.go`)
- [ ] `docker-compose.yml` for local PostgreSQL

### M2 — PostgreSQL Integration *(Pending)*
- [ ] Database connection pool via `pgxpool` (`internal/platform/database`)
- [ ] SQL migrations in `migrations/` (`jobs` table, indexes, `job_attempts`)
- [ ] Postgres job repository (`internal/jobs/repository`)

### M3 — Job API *(Pending)*
- [ ] Persist `POST /jobs` into PostgreSQL (with idempotency key support)
- [ ] `GET /jobs/{id}` — retrieve job status & attempt details
- [ ] `GET /jobs` — list/filter jobs with pagination
- [ ] `POST /jobs/{id}/cancel` — cancel eligible jobs
- [ ] `POST /jobs/{id}/retry` — requeue `DEAD` jobs

### M4 — Worker Engine *(Pending)*
- [ ] Concurrent worker pool (`cmd/worker/main.go`, `internal/workers/pool`)
- [ ] Atomic claiming using `FOR UPDATE SKIP LOCKED` (`internal/queue/claim`)
- [ ] Job handler registry & executor (`internal/workers/executor`)
- [ ] Retry scheduling with exponential backoff (`internal/queue/scheduler`)

### M5 — Reliability *(Pending)*
- [ ] Worker leases and periodic heartbeats (`internal/workers/heartbeat`)
- [ ] Fencing tokens to prevent stale worker updates
- [ ] Expired-lease recovery loop (`internal/queue/recovery`)
- [ ] Failure & crash-recovery tests

### M6 — Observability & Dashboard *(Pending)*
- [ ] Metrics & structured tracing
- [ ] End-to-end integration tests (`integration/`)
- [ ] React dashboard for job submission and monitoring

---

## 6. Recommended Next Order

1. Add `docker-compose.yml` for local PostgreSQL (and align `.env.example` / `config.go` if `APP_PORT` is preferred over `HTTP_ADDR`).
2. Set up PostgreSQL connection using `pgxpool`.
3. Create database migrations for `jobs` and `job_attempts`.
4. Implement the PostgreSQL repository and wire `POST /jobs` persistence.
5. Build the worker claiming, execution, retry, and recovery loop.

> **Guiding Rule:** Build the PostgreSQL-backed job queue thoroughly first before introducing Redis, Kafka, microservices, or Kubernetes.

