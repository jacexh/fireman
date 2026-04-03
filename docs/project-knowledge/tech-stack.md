---
last_updated: 2026-04-03
updated_by: superpowers-memory:update
triggered_by_plan: "2026-04-03-plan5-pod-runner.md"
---

# Tech Stack

## Languages & Runtime

- **Go 1.25.5** — primary language
- Module: `github.com/jacexh/fireman`

## Key Dependencies

| Package | Version | Purpose |
|---------|---------|---------|
| `github.com/go-chi/chi/v5` | v5.2.5 | HTTP router |
| `xorm.io/xorm` | v1.3.11 | ORM (MySQL) |
| `go.uber.org/fx` | v1.24.0 | Dependency injection / lifecycle |
| `github.com/golang-jwt/jwt/v5` | v5.3.1 | JWT auth tokens (HS256) |
| `github.com/google/uuid` | v1.6.0 | UUIDv7 generation |
| `github.com/samber/oops` | v1.21.0 | Structured error wrapping |
| `github.com/go-jimu/components` | v0.7.1 | mediator (domain events) |
| `golang.org/x/crypto` | v0.49.0 | bcrypt password hashing |
| `github.com/go-sql-driver/mysql` | v1.9.3 | MySQL driver |
| `gopkg.in/yaml.v3` | v3.0.1 | YAML config parsing |
| `google.golang.org/grpc` | latest | gRPC framework (Runner ↔ API Server) |
| `google.golang.org/protobuf` | latest | Protobuf serialization |
| `github.com/gorilla/websocket` | latest | WebSocket (frontend ↔ API Server) |
| `k8s.io/client-go` | latest | Kubernetes API client |

## Infrastructure

- **Database:** MySQL (utf8mb4, bigint timestamps, UUIDv7 PKs)
- **Auth:** JWT HS256 tokens, 24h expiry (configurable)
- **Encryption:** AES-256-GCM for env variable values
- **Config:** YAML file at `configs/default.yml`, overridable via `FIREMAN_CONFIG` env var

## Infrastructure

- **Database:** MySQL (utf8mb4, bigint timestamps, UUIDv7 PKs)
- **Container Orchestration:** Kubernetes (client-go for Pod/PVC lifecycle)
- **Internal Protocol:** gRPC bidirectional streaming (API Server ↔ Pod Runner)
- **Frontend Protocol:** REST + WebSocket (browser ↔ API Server)
- **AI Engine:** Claude Code CLI (`--json` mode, sandboxed in K8s pods)
- **Runner Image:** Two-stage Docker build (Go builder → Node 22 alpine + CC CLI + runner binary)

## Build & Run

```bash
go build ./cmd/server/     # build API server
go build ./cmd/runner/     # build runner binary
make proto                 # regenerate protobuf/gRPC code
go test ./...              # run all tests
```

## Future Stack (per design spec, not yet implemented)

- **Frontend:** React + TypeScript
- **Cache:** Redis
- **Object Storage:** S3 / OSS
