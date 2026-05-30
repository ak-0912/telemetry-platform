# Monorepo Developer Guide

This guide explains the structure, conventions, and workflows for developing in the telemetry monorepo.

> **Root `Makefile`**: thin orchestration only (`make build`, `make test`, `make deploy`). Each service keeps its own `Makefile` for day-to-day work. **Running the full platform in Kubernetes → use Helm** (`make deploy` or `make helm-upgrade`), not `make run-local`.

## Quick Reference

| Task | Command |
|------|---------|
| Build all Go services | `make build` |
| Test all Go services | `make test` |
| Quality gate (all) | `make check` |
| Build one service | `cd telemetry-collector && make build` |
| Run tests for one service | `cd telemetry-collector && make test` |
| Build all Docker images + Kind + Helm | `make deploy` |
| Helm upgrade only | `make helm-upgrade` |
| Local host stack (DB + MQ) | `make run-local` |
| Build a Docker image | `cd telemetry-collector && docker build -t telemetry-collector:latest .` |
| Deploy Helm chart | `helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform -n telemetry -f telemetry-helm/telemetry-platform/values/dev.yaml` |
| Generate service proto code | `cd telemetry-collector && make proto` |

---

## Monorepo Structure

### Directory Hierarchy

```
telemetry/                           # Root monorepo
├── Makefile                         # Unified build orchestration
├── README.md                        # Main documentation
├── MONOREPO.md                      # This file
├── .dockerignore                    # Docker build context exclusions
│
├── proto/                           # 📦 Shared Protocol Buffers
│   ├── buf.yaml
│   ├── buf.gen.yaml
│   ├── mq/v1/message_queue.proto   # Message Queue service contract
│   └── telemetry/v1/telemetry.proto # Telemetry message schema
│
├── pkg/                             # 📦 Shared Go Packages
│   └── config/
│       ├── common.go               # Environment variable helpers
│       ├── logger.go               # Shared logging interface
│       └── (generated .pb.go alongside .proto in proto/mq/v1, proto/telemetry/v1)
│
├── telemetry-helm/                   # ☸️  Kubernetes Helm Charts
│   └── telemetry-platform/
│       ├── Chart.yaml              # Umbrella chart definition
│       ├── values.yaml             # Base values (all services)
│       ├── templates/              # Umbrella-level templates
│       ├── values/
│       │   ├── dev.yaml            # Development: 1 replica, IfNotPresent
│       │   ├── staging.yaml        # Staging: 2-3 replicas, HPA enabled
│       │   └── prod.yaml           # Production: 3 replicas, HA, SSD storage
│       ├── charts/                 # Subchart dependencies
│       │   ├── telemetry-db/
│       │   ├── telemetry-message-queue/
│       │   ├── telemetry-collector/
│       │   ├── telemetry-streamer/
│       │   └── telemetry-api-gateway/
│       └── kind-config.yml         # Local Kind cluster config
│
├── telemetry-db/                   # PostgreSQL Service
│   ├── Dockerfile
│   ├── Makefile
│   ├── go.mod
│   ├── schema.hcl
│   ├── atlas.hcl
│   └── migrations/
│
├── telemetry-message-queue/        # gRPC Message Broker Service
│   ├── Dockerfile
│   ├── Makefile
│   ├── go.mod
│   ├── cmd/
│   ├── internal/
│   ├── pkg/
│   └── proto/
│
├── telemetry-collector/            # Metrics Consumer Service
│   ├── Dockerfile
│   ├── Makefile
│   ├── go.mod
│   ├── cmd/
│   ├── api/
│   └── internal/
│
├── telemetry-streamer/             # Metrics Producer Service
│   ├── Dockerfile
│   ├── Makefile
│   ├── go.mod
│   ├── cmd/
│   ├── api/
│   ├── internal/
│   └── scripts/
│
└── telemetry-api-gateway/          # REST API Service
    ├── Dockerfile
    ├── Makefile
    ├── go.mod
    ├── cmd/
    ├── api/openapi.yaml            # OpenAPI specification
    └── internal/
```

---

## Shared Protocol Buffers

### Location
- **Directory**: `proto/`
- **Generated Code**: `proto/mq/v1/`, `proto/telemetry/v1/` (generated `.pb.go` alongside `.proto` sources)
- **Go module**: `github.com/cisco-interview/telemetry/proto` (imported by MQ, collector, streamer)

### Adding a New Proto Message

1. **Edit the proto file**:
   ```bash
   # Edit the appropriate file
   vim proto/telemetry/v1/telemetry.proto
   vim proto/mq/v1/message_queue.proto
   ```

2. **Generate Go code**:
   ```bash
   cd proto && buf generate
   ```

3. **Update services** to use new types:
   ```go
   // Import from shared location
   import "github.com/cisco-interview/telemetry/proto/telemetry/v1"
   
   msg := &telemetryv1.TelemetryMessage{...}
   ```

4. **Commit and deploy**:
   ```bash
   make build && make docker-build && make helm-upgrade
   ```

---

## Shared Configuration Package

### Location
- **Directory**: `pkg/config/`
- **Status**: Scaffolded at repo root; services use per-service config packages until Phase B adoption.
- **Files**: 
  - `common.go` — Environment variable helpers, CommonConfig struct
  - `logger.go` — Logger interface and simple implementation

### Using Shared Config in a Service

```go
// In telemetry-collector/cmd/collector/main.go
import "github.com/cisco-interview/telemetry/pkg/config"

func main() {
    cfg := config.NewCommonConfig("telemetry-collector")
    
    // Access common config
    log.Printf("Environment: %s", cfg.Environment)
    log.Printf("Log Level: %s", cfg.LogLevel)
    log.Printf("MQ Address: %s:%d", cfg.MessageQueueAddr, cfg.MessageQueuePort)
    
    // Use environment variable helpers
    timeout := config.GetEnvAsDuration("TIMEOUT", 30*time.Second)
    debug := config.GetEnvAsBool("DEBUG", false)
}
```

### Adding to Shared Config

1. Add field to `CommonConfig` struct in `pkg/config/common.go`
2. Add initialization in `NewCommonConfig()`
3. Add helper function if needed (e.g., `GetEnvAsSlice`)
4. Update all services to use it

---

## Helm Chart Management

### Values Files

**Base**: `telemetry-helm/telemetry-platform/values.yaml`
- Applies to all services
- Overridden by environment-specific files

**Environments**:

| File | Use Case | Key Differences |
|------|----------|-----------------|
| `telemetry-helm/telemetry-platform/values/dev.yaml` | Local development (kind) | 1 replica, IfNotPresent, ingress for `telemetry.local` |
| `telemetry-helm/telemetry-platform/values/staging.yaml` | Pre-prod testing | 2-3 replicas, HPA enabled |
| `telemetry-helm/telemetry-platform/values/prod.yaml` | Production | 3 replicas, HA, SSD storage |

### Deploying to Different Environments

```bash
# Development (local Kind cluster) — full pipeline
make deploy

# Or Helm only (images already in cluster/registry)
make helm-upgrade
make helm-upgrade HELM_VALUES=telemetry-helm/telemetry-platform/values/staging.yaml HELM_NAMESPACE=telemetry-staging

# Production example
helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform \
  -n telemetry-prod \
  -f telemetry-helm/telemetry-platform/values/prod.yaml \
  --set global.db.password=CHANGE_ME
```

### Adding a New Environment

1. Create new values file: `telemetry-helm/telemetry-platform/values/myenv.yaml`
2. Copy from `values/prod.yaml` and customize
3. Deploy: `make helm-upgrade HELM_VALUES=telemetry-helm/telemetry-platform/values/myenv.yaml HELM_NAMESPACE=telemetry-myenv`

### Service Dependency Order

Handled by Kubernetes primitives (not Helm):

```
┌─────────────────────────────────────────┐
│ Startup Sequence (enforced by waits)    │
├─────────────────────────────────────────┤
│ 1. PostgreSQL (StatefulSet)             │
│    ↓ TCP 5432 ready                     │
│ 2. Message Queue (Deployment)           │
│    ↓ TCP 50051 (gRPC) ready             │
│ 3. API Gateway (Deployment)             │
│    ↓ Connects to DB                     │
│ 4. Collector (Deployment)               │
│    ↓ waits for DB + MQ, then starts     │
│ 5. Streamer (StatefulSet)               │
│    ↓ waits for MQ, then starts          │
└─────────────────────────────────────────┘
```

---

## Makefile Conventions

Each Go service (`telemetry-api-gateway`, `telemetry-collector`, `telemetry-streamer`, `telemetry-message-queue`) ships its own `Makefile`. Run commands from the service directory:

```bash
cd telemetry-collector && make <target>
```

### Standard targets (all Go services)

| Target | Purpose |
|--------|---------|
| `make vet` | `go vet ./...` |
| `make lint` | [staticcheck](https://staticcheck.dev/) via `go run` (no global install) |
| `make test` | `go test ./...` |
| `make test-coverage` | Coverage on application code; fails below **70%** (`COVERAGE_MIN`) |
| `make build` | Compile the service binary |

**Coverage scope** (excludes `cmd/` and generated proto):

| Service | Packages |
|---------|----------|
| telemetry-api-gateway, telemetry-collector, telemetry-streamer | `./internal/...` |
| telemetry-message-queue | `./internal/... ./pkg/...` |

**Quality gate** — all Go services expose `make check` (vet + lint + build):

```bash
make check    # all four services
```

### Per-service examples

```bash
# Quality gate before commit
cd telemetry-api-gateway   && make check && make test-coverage
cd telemetry-collector     && make check && make test-coverage
cd telemetry-streamer      && make check && make test-coverage
cd telemetry-message-queue && make check && make test-coverage
```

### telemetry-db (no Go module)

Atlas/Postgres only — see `telemetry-db/Makefile` for `db-apply`, `db-reset`, etc.

### Environment variables

```bash
# Coverage floor (default 70)
COVERAGE_MIN=75 make test-coverage

# Streamer CLI args
cd telemetry-streamer && make run ARGS="-csv /path/to/metrics.csv"
```

---

## Service-Specific Details

### telemetry-db (PostgreSQL)

| Aspect | Details |
|--------|---------|
| **Type** | StatefulSet (persistent state) |
| **Port** | 5432 (SQL) |
| **Storage** | PVC (configurable size) |
| **Migrations** | Atlas-managed in `migrations/` |
| **Init** | ConfigMap with initial SQL (dev only) |

**Manual Database Operations**:
```bash
# Connect to DB
kubectl exec -it telemetry-platform-telemetry-db-0 -n telemetry -- \
  psql -U telemetry -d telemetry

# Backup
kubectl exec telemetry-platform-telemetry-db-0 -n telemetry -- \
  pg_dump -U telemetry telemetry > backup.sql

# Restore
kubectl exec -i telemetry-platform-telemetry-db-0 -n telemetry -- \
  psql -U telemetry telemetry < backup.sql
```

### telemetry-message-queue (gRPC Broker)

| Aspect | Details |
|--------|---------|
| **Type** | Deployment (stateless service with persistent WAL) |
| **gRPC Port** | 50051 |
| **Metrics Port** | 9090 |
| **Storage** | PVC for write-ahead log (WAL) |
| **Configuration** | ConfigMap in Helm chart |

**Scaling**:
```bash
kubectl scale deployment telemetry-platform-telemetry-message-queue -n telemetry --replicas=1
# MQ is typically single-replica; scale only if your broker design supports it
```

### telemetry-collector (Metrics Consumer)

| Aspect | Details |
|--------|---------|
| **Type** | Deployment (HPA enabled in staging/prod) |
| **Ports** | 9002 (app), 8080 (probes) |
| **Dependencies** | PostgreSQL (DB) + Message Queue |
| **Init Wait** | Waits for both DB and MQ before startup |

**Scaling with HPA**:
- Min replicas: 2 (staging), 3 (prod)
- Max replicas: 10 (staging), 50 (prod)
- CPU threshold: 70%

### telemetry-streamer (Metrics Producer)

| Aspect | Details |
|--------|---------|
| **Type** | StatefulSet (CSV sharding; max 10 replicas) |
| **Ports** | 9001 (probes) |
| **Input** | CSV file (embedded or external PVC/ConfigMap) |
| **Output** | Publishes to Message Queue |
| **Init Wait** | Waits for MQ before startup |

**CSV Configuration Options**:
1. **Embedded** (default): CSV inside Docker image
2. **ConfigMap**: External ConfigMap volume
3. **PVC**: Large file on persistent volume

**Scaling** (CSV sharding via `SHARD_INDEX` / `SHARD_TOTAL`):
```bash
helm upgrade telemetry-platform telemetry-helm/telemetry-platform -n telemetry \
  -f telemetry-helm/telemetry-platform/values/dev.yaml \
  --set global.db.password=telemetry \
  --set telemetry-streamer.replicaCount=3
# Prefer helm --set over kubectl scale (Helm owns replica count)
```

### telemetry-api-gateway (REST API)

| Aspect | Details |
|--------|---------|
| **Type** | Deployment (HA in staging/prod) |
| **Port** | 8080 (HTTP), 8443 (HTTPS via Ingress) |
| **Framework** | Gin HTTP framework |
| **OpenAPI** | Spec at `api/openapi.yaml` |
| **Endpoints** | `/metrics`, `/health/*` |

**Testing API Locally**:
```bash
# Port-forward
kubectl port-forward svc/telemetry-platform-telemetry-api-gateway 8080:8080 -n telemetry

# Test
curl http://localhost:8080/health/ready
curl http://localhost:8080/metrics | jq
```

---

## Development Workflow

### 1. Modifying a Service

```bash
# Make code changes in telemetry-collector/
vim telemetry-collector/internal/adapters/outbound/postgres/repository.go

# Run tests (service or all)
cd telemetry-collector && make test && make test-coverage
make test

# Build and deploy
make docker-build
make helm-upgrade
```

### 2. Adding a New Proto Message

```bash
# Edit proto file
vim proto/telemetry/v1/telemetry.proto

# Generate Go code
cd proto && buf generate

# Update service imports and usage
vim telemetry-collector/internal/domain/telemetry.go

# Build and deploy
make build && make docker-build && make helm-upgrade
```
```

### 3. Adding a New Configuration Option

```bash
# Add to shared config
vim pkg/config/common.go
# Add field + initialization logic

# Update services to use it
vim telemetry-collector/cmd/collector/main.go

# Build and deploy
make build && make docker-build && make helm-upgrade
```

### 4. Adding a New Kubernetes Environment

```bash
# Create values file
cp telemetry-helm/telemetry-platform/values/prod.yaml \
   telemetry-helm/telemetry-platform/values/myenv.yaml

# Customize
vim telemetry-helm/telemetry-platform/values/myenv.yaml

# Deploy
make helm-upgrade HELM_VALUES=telemetry-helm/telemetry-platform/values/myenv.yaml HELM_NAMESPACE=telemetry-myenv
```

---

## Troubleshooting Guide

### Pod Initialization Issues

```bash
# Check init container logs
kubectl logs <pod-name> -c wait-for-db -n telemetry
kubectl logs <pod-name> -c wait-for-mq -n telemetry

# Describe pod for detailed status
kubectl describe pod <pod-name> -n telemetry
```

### Build Failures

```bash
# Clean and rebuild
make clean
make build

# Check Go version
go version

# Download dependencies
cd telemetry-collector && go mod download && cd ..
```

### Docker Build Issues

```bash
# Rebuild without cache
docker build --no-cache -t telemetry-collector:latest telemetry-collector

# Inspect built image
docker image inspect telemetry-collector:v1.0.0

# Test image locally
docker run --rm telemetry-collector:v1.0.0 /collector --version
```

### Helm Chart Issues

```bash
# Validate chart
helm lint telemetry-helm/telemetry-platform

# Dry run to see what will be deployed
helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform \
  --dry-run --debug -n telemetry \
  -f telemetry-helm/telemetry-platform/values/dev.yaml

# Check current deployment
helm status telemetry-platform -n telemetry
```

---

## Best Practices

### 1. Commit Early and Often

```bash
git add -A
git commit -m "feat: add new telemetry endpoint"
git push
```

### 2. Run Tests Before Committing

```bash
# Per service (from each service directory)
make vet && make lint && make test && make test-coverage

# Or use build/check where available
cd telemetry-collector && make build && make test-coverage
cd telemetry-streamer      && make check && make test-coverage
```

### 3. Build and Tag Releases

```bash
make build
make docker-build IMAGE_TAG=v1.2.3
make kind-load IMAGE_TAG=v1.2.3
```

### 4. Use Version-Specific Deployments

```bash
make helm-upgrade HELM_VALUES=telemetry-helm/telemetry-platform/values/prod.yaml \
  --set telemetry-collector.image.tag=v1.2.3
# or pass --set flags on helm upgrade directly
```

### 5. Document Breaking Changes

- Update proto documentation when changing message schemas
- Update service README when changing configuration
- Update Helm values comments when adding new options

---

## Performance Tips

### Build Optimization

```bash
# Use --cache-from for faster rebuilds
docker build -t telemetry-collector:v1.0.0 \
  --cache-from telemetry-collector:latest \
  telemetry-collector/

# Use BuildKit for faster multi-stage builds
export DOCKER_BUILDKIT=1
make docker
```

### Testing Speed

```bash
# Run specific test only
cd telemetry-collector && go test -run TestMetrics ./... && cd ..

# Run with -count=1 to skip cache
go test -count=1 ./...
```

### Kubernetes Efficiency

```bash
# Use node affinity for resource clustering
kubectl label nodes <node> tier=telemetry
# (then add nodeAffinity to pod specs)

# Use PodDisruptionBudgets for HA (already in prod values)
```

---

## Contact & Support

- **Issues**: Create GitHub issues with component label
- **PRs**: Follow commit message conventions and add tests
- **Docs**: Update relevant README files for each service

---

**Last Updated**: May 29, 2026
