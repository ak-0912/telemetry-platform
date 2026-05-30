# Telemetry Platform - Unified Monorepo

A production-grade microservices platform for collecting, processing, and serving GPU telemetry data. Built with Go, gRPC, and Kubernetes.

## 📋 Table of Contents

- [Architecture Overview](#architecture-overview)
- [Monorepo Structure](#monorepo-structure)
- [System Components](#system-components)
- [Build & Packaging](#build--packaging)
- [Installation](#installation)
- [Usage Examples](#usage-examples)
- [Development](#development)
- [AI Assistance Documentation](#ai-assistance-documentation)

---

## Architecture Overview

### High-Level System Design

```mermaid
graph LR
    CSV[GPU CSV Data<br/>dcgm_metrics]
    
    STREAMER[Telemetry Streamer]
    MQ[Message Queue<br/>gRPC Broker]
    COLLECTOR[Telemetry Collector]
    DB[(PostgreSQL<br/>telemetry)]
    API[API Gateway<br/>REST/OpenAPI]
    CLIENT[Client Apps]
    
    CSV -->|emits stream| STREAMER
    STREAMER -->|publishes| MQ
    MQ -->|subscribes| COLLECTOR
    COLLECTOR -->|writes| DB
    API -->|reads| DB
    CLIENT -->|HTTP| API
    
    style STREAMER fill:#4CAF50
    style MQ fill:#2196F3
    style COLLECTOR fill:#FF9800
    style DB fill:#9C27B0
    style API fill:#E91E63
```

### Data Flow

```mermaid
sequenceDiagram
    participant DCGM as GPU Metrics
    participant Streamer
    participant MQ as Message Queue
    participant Collector
    participant DB as PostgreSQL
    participant API as API Gateway
    participant Client
    
    DCGM->>Streamer: Raw CSV data
    Streamer->>Streamer: Parse metrics
    Streamer->>MQ: Publish TelemetryMessage
    MQ->>Collector: Deliver message batch
    Collector->>DB: Insert telemetry records
    API->>DB: Query metrics
    Client->>API: GET /metrics
    API-->>Client: JSON response
```

### Service Dependencies

```mermaid
graph TB
    subgraph Data["Data Layer"]
        DB[(PostgreSQL)]
    end
    
    subgraph Messaging["Messaging Layer"]
        MQ[Message Queue<br/>gRPC Broker]
    end
    
    subgraph Processing["Processing Layer"]
        STREAMER[Streamer<br/>Publisher]
        COLLECTOR[Collector<br/>Subscriber]
    end
    
    subgraph API["API Layer"]
        GATEWAY[API Gateway<br/>REST]
    end
    
    STREAMER -->|gRPC| MQ
    MQ -->|gRPC| COLLECTOR
    COLLECTOR -->|SQL| DB
    GATEWAY -->|SQL| DB
    
    classDef layer1 fill:#e1f5fe
    classDef layer2 fill:#f3e5f5
    classDef layer3 fill:#e8f5e9
    classDef layer4 fill:#fff3e0
```

---

## Monorepo Structure

```
telemetry/
├── (root Makefile removed; use per-service Makefiles)
├── README.md                         # This file
├── requirement.md                    # Project requirements
│
├── proto/                            # Shared Protocol Buffers
│   ├── buf.yaml                      # Buf configuration
│   ├── buf.gen.yaml                  # Code generation config
│   ├── mq/v1/
│   │   └── message_queue.proto      # Message Queue API contract
│   └── telemetry/v1/
│       └── telemetry.proto          # Telemetry message schema
│
├── pkg/                              # Shared Go packages
│   └── config/
│       ├── common.go                 # Common config utilities
│       └── logger.go                 # Shared logging interface
│
├── helm/                             # Helm Umbrella Chart
│   └── telemetry-platform/
│       ├── Chart.yaml
│       ├── values.yaml               # Base values
│       ├── values/
│       │   ├── dev.yaml              # Development environment
│       │   ├── staging.yaml          # Staging environment
│       │   └── prod.yaml             # Production environment
│       ├── templates/
│       ├── charts/                   # Subchart dependencies
│       │   ├── telemetry-db/
│       │   ├── telemetry-message-queue/
│       │   ├── telemetry-collector/
│       │   ├── telemetry-streamer/
│       │   └── telemetry-api-gateway/
│       └── kind-config.yml           # Local Kind cluster config
│
├── telemetry-db/
│   ├── Dockerfile                    # Multi-stage: Postgres + Atlas CLI
│   ├── Makefile
│   ├── README.md
│   ├── schema.hcl                    # Database schema
│   ├── atlas.hcl                     # Atlas migration config
│   └── migrations/
│       └── 20260503120000_initial.sql
│
├── telemetry-message-queue/          # gRPC Message Broker
│   ├── Dockerfile
│   ├── Makefile
│   ├── go.mod
│   ├── README.md
│   ├── cmd/server/
│   │   └── main.go
│   ├── internal/
│   │   ├── adapters/
│   │   ├── application/
│   │   ├── domain/
│   │   └── infrastructure/
│   ├── pkg/
│   │   ├── config/
│   │   └── metrics/
│   └── proto/
│
├── telemetry-collector/              # Metrics Collector
│   ├── Dockerfile
│   ├── Makefile
│   ├── go.mod
│   ├── README.md
│   ├── cmd/collector/main.go
│   ├── api/
│   │   ├── telemetry/v1/
│   │   └── mq/v1/
│   └── internal/
│       ├── adapter/
│       ├── application/
│       ├── bootstrap/
│       ├── domain/
│       └── infrastructure/
│
├── telemetry-streamer/               # CSV Metrics Streamer
│   ├── Dockerfile
│   ├── Makefile
│   ├── go.mod
│   ├── README.md
│   ├── cmd/telemetry-streamer/main.go
│   ├── api/
│   │   └── telemetry.proto
│   ├── internal/
│   │   ├── adapters/
│   │   ├── application/
│   │   ├── domain/
│   │   ├── infrastructure/
│   │   ├── observability/
│   │   └── ports/
│   └── scripts/
│
└── telemetry-api-gateway/            # REST API Gateway
    ├── Dockerfile
    ├── Makefile
    ├── go.mod
    ├── README.md
    ├── cmd/api/main.go
    ├── api/
    │   └── openapi.yaml              # OpenAPI 3.0 specification
    └── internal/
        ├── adapter/
        │   ├── ginhttp/
        │   └── postgres/
        ├── application/
        │   └── telemetry/
        ├── bootstrap/
        ├── domain/
        └── platform/
            └── config/
```

---

## System Components

### 1. **telemetry-db** (PostgreSQL)
- **Role**: Central data store
- **Type**: StatefulSet (Kubernetes)
- **Storage**: PVC (persistent volume)
- **Ports**: 5432 (SQL)
- **Tech**: PostgreSQL 16-alpine, Atlas migrations
- **Container**: debian:bookworm-slim (distroless)

### 2. **telemetry-message-queue** (Custom gRPC Broker)
- **Role**: Event bus for metrics streaming
- **Type**: Deployment (HA support)
- **Storage**: PVC for WAL (write-ahead log)
- **Ports**: 50051 (gRPC), 9090 (metrics)
- **Tech**: Go, gRPC, Protocol Buffers
- **Container**: distroless/static:nonroot

### 3. **telemetry-streamer** (CSV Reader → MQ)
- **Role**: Source: emits GPU telemetry from CSV
- **Type**: Deployment (HPA enabled)
- **Ports**: 9001 (service), 8080 (probes)
- **Tech**: Go, gRPC client
- **Input**: Embedded CSV file or external PVC/ConfigMap
- **Output**: Publishes to MQ topic
- **Container**: distroless/static-debian12:nonroot

### 4. **telemetry-collector** (MQ → PostgreSQL)
- **Role**: Sink: consumes metrics from MQ, writes to DB
- **Type**: Deployment (HPA enabled)
- **Ports**: 9002 (service), 8080 (probes)
- **Tech**: Go, gRPC client, PostgreSQL adapter
- **Input**: Subscribes to MQ topic/group
- **Output**: Inserts into DB
- **Container**: golang:1.25-alpine (build) → distroless

### 5. **telemetry-api-gateway** (REST API)
- **Role**: Public API for querying metrics
- **Type**: Deployment (HA support)
- **Ports**: 8080 (HTTP), 8443 (HTTPS with Ingress)
- **Tech**: Go, Gin HTTP framework, PostgreSQL adapter
- **Endpoints**: 
  - `GET /metrics` — list all metrics
  - `GET /metrics/{id}` — get single metric
  - `GET /health/live` — liveness probe
  - `GET /health/ready` — readiness probe
- **Auth**: (Optional) API key validation
- **OpenAPI**: `/docs` endpoint (Swagger UI)
- **Container**: distroless/static-debian12:nonroot

---

## Build & Packaging

### Prerequisites

- **Go** 1.25+
- **Docker** 24+
- **Kubernetes** 1.27+
- **Helm** 3.12+
- **kubectl** 1.27+
- **Kind** (optional, for local dev) 0.20+
- **Buf** (optional, for proto generation)

### Quick Setup

This repository no longer uses a root `Makefile`. Build and test services from their individual directories instead.

```bash
# Build an individual service
cd telemetry-collector && make build

# Verify your toolchain directly
go version
docker version
```

### Building Services

From the repo root:

```bash
make build    # all Go services
make check    # vet + lint + build (all services)
```

Or build one service:

```bash
cd telemetry-collector && make build
cd telemetry-streamer && make build
cd telemetry-api-gateway && make build
cd telemetry-message-queue && make build
```

### Generating Protocol Buffers

```bash
# Generate Go code from shared .proto files
cd proto && buf generate
```

### Docker Images

Build Docker images directly from each service directory. Use image names that match the Helm chart (`telemetry-helm/telemetry-platform/values.yaml`: `repository` + `tag`, default `latest`):

```bash
cd telemetry-collector && docker build -t telemetry-collector:latest .
cd telemetry-streamer && docker build -t telemetry-streamer:latest .
cd telemetry-api-gateway && docker build -t telemetry-api-gateway:latest .
cd telemetry-message-queue && docker build -t telemetry-message-queue:latest .
cd telemetry-db && docker build -t telemetry-db:latest .
```

For a local Kind cluster, load the same tags before `helm upgrade` (cluster name must match `kind create`, e.g. `telemetry`):

```bash
kind load docker-image telemetry-collector:latest --name telemetry
kind load docker-image telemetry-streamer:latest --name telemetry
kind load docker-image telemetry-api-gateway:latest --name telemetry
kind load docker-image telemetry-message-queue:latest --name telemetry
kind load docker-image telemetry-db:latest --name telemetry
```

### Multi-Stage Dockerfile Benefits

- **Reduced image size**: Build artifacts discarded in final image
- **Faster pulls**: Smaller images → faster deployment
- **Security**: Distroless images have minimal attack surface
- **Examples**:
  - `telemetry-api-gateway`: 1.25-alpine → distroless (~30 MB)
  - `telemetry-streamer`: Go builder → distroless (~20 MB)

---

## Installation

### Local Development (Kind Cluster)

This repo includes a root `Makefile` for building/testing all services and `make deploy` for Kind+Helm. For Kubernetes, prefer **`make helm-upgrade`** over `make run-local`.

```bash
# 1. Create local Kubernetes cluster
kind create cluster --name telemetry

# 2. Build images, load into kind, install platform
make deploy
# or: make docker-build kind-load helm-upgrade

# 3. Verify pods are running
kubectl get pods -n telemetry

# 4. Port-forward to access API
kubectl port-forward svc/telemetry-api-gateway 8080:8080 -n telemetry

# 5. Test API
curl http://localhost:8080/health/ready
```

### Staging Environment

```bash
# Build and deploy to staging namespace
helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform -n telemetry-staging -f telemetry-helm/values/staging.yaml --set telemetry-collector.image.tag=v1.0.0 --set telemetry-streamer.image.tag=v1.0.0 --set telemetry-api-gateway.image.tag=v1.0.0 --set telemetry-message-queue.image.tag=v1.0.0

# Verify
kubectl get all -n telemetry-staging

# Upgrade platform
helm upgrade telemetry-platform telemetry-helm/telemetry-platform -n telemetry-staging -f telemetry-helm/values/staging.yaml
```

### Production Deployment

```bash
# 1. Create external secrets for DB credentials (use Sealed Secrets or External Secrets)
# kubectl create secret generic telemetry-db-credentials \
#   --from-literal=postgres-user=<user> \
#   --from-literal=postgres-password=<password> \
#   -n telemetry-prod

# 2. Deploy with prod values
helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform -n telemetry-prod -f telemetry-helm/values/prod.yaml --set telemetry-collector.image.repository=myregistry.azurecr.io/telemetry-collector --set telemetry-collector.image.tag=v1.0.0 --set telemetry-streamer.image.repository=myregistry.azurecr.io/telemetry-streamer --set telemetry-streamer.image.tag=v1.0.0 --set telemetry-api-gateway.image.repository=myregistry.azurecr.io/telemetry-api-gateway --set telemetry-api-gateway.image.tag=v1.0.0 --set telemetry-message-queue.image.repository=myregistry.azurecr.io/telemetry-message-queue --set telemetry-message-queue.image.tag=v1.0.0

# 3. Monitor rollout
kubectl rollout status deployment -n telemetry-prod --all --timeout=10m

# 4. Check logs
kubectl logs -f deployment/telemetry-collector -n telemetry-prod
```

### Helm Chart Structure

The umbrella chart orchestrates 5 subcharts:

```yaml
dependencies:
  - name: telemetry-db              # PostgreSQL StatefulSet
  - name: telemetry-message-queue   # gRPC Broker Deployment
  - name: telemetry-collector       # Metrics consumer Deployment
  - name: telemetry-streamer        # Metrics producer Deployment
  - name: telemetry-api-gateway     # REST API Deployment
```

**Startup Order** (enforced by readiness probes and initContainers):

1. DB comes up (StatefulSet waits for ready probe)
2. MQ comes up (gRPC port 50051 becomes available)
3. API Gateway connects to DB
4. Collector waits for DB + MQ, then starts
5. Streamer waits for MQ, then starts

---

## Usage Examples

### Deploying a Specific Version

This repo no longer supports root Helm deployment via `make`. Use Helm directly.

```bash
# Deploy with specific image tags
helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform -n telemetry -f telemetry-helm/values/prod.yaml \
  --set telemetry-collector.image.repository=myregistry.io/telemetry-collector \
  --set telemetry-collector.image.tag=v1.2.3 \
  --set telemetry-streamer.image.repository=myregistry.io/telemetry-streamer \
  --set telemetry-streamer.image.tag=v1.2.3 \
  --set telemetry-api-gateway.image.repository=myregistry.io/telemetry-api-gateway \
  --set telemetry-api-gateway.image.tag=v1.2.3 \
  --set telemetry-message-queue.image.repository=myregistry.io/telemetry-message-queue \
  --set telemetry-message-queue.image.tag=v1.2.3

# Or override directly
helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform \
  -n telemetry-prod \
  -f helm/telemetry-platform/values/prod.yaml \
  --set telemetry-collector.image.tag=v1.2.3 \
  --set telemetry-streamer.image.tag=v1.2.3 \
  --set telemetry-api-gateway.image.tag=v1.2.3
```

### Scaling Services

```bash
# Scale streamer to 5 replicas
kubectl scale deployment telemetry-streamer -n telemetry --replicas=5

# Enable autoscaling (already configured in values for collector/streamer)
# HPA will scale between minReplicas and maxReplicas based on CPU
```

### Viewing Logs

```bash
# Logs from all pods
kubectl logs -n telemetry -f deployment/telemetry-collector
kubectl logs -n telemetry -f deployment/telemetry-streamer

# Follow API gateway
kubectl logs -n telemetry -f deployment/telemetry-api-gateway

# Check Message Queue
kubectl logs -n telemetry -f deployment/telemetry-message-queue
```

### Port Forwarding

```bash
# Access API Gateway
kubectl port-forward svc/telemetry-api-gateway 8080:8080 -n telemetry

# Access Message Queue (gRPC)
kubectl port-forward svc/telemetry-message-queue 50051:50051 -n telemetry

# Access PostgreSQL
kubectl port-forward svc/telemetry-db 5432:5432 -n telemetry
```

### Sample REST API Calls

```bash
# Health check
curl -s http://localhost:8080/health/ready | jq

# Get all metrics
curl -s http://localhost:8080/metrics | jq

# Get specific metric
curl -s http://localhost:8080/metrics/1 | jq

# View OpenAPI documentation
open http://localhost:8080/docs
```

---

## Development

### Run Tests

```bash
# Run tests for a specific service
cd telemetry-collector && make test

# Run with race detector
cd telemetry-collector && go test -race ./...
```

### Code Formatting

```bash
# Format a service's Go code
cd telemetry-collector && gofmt -w ./...

# Lint a service
cd telemetry-collector && make lint
```

### Local Development with Docker Compose

(Optional: Create docker-compose.yml for rapid iteration without Kubernetes)

```bash
# Start local environment
docker-compose up -d

# View logs
docker-compose logs -f

# Stop
docker-compose down
```

### Proto Development

When modifying `.proto` files:

```bash
# 1. Edit proto/mq/v1/*.proto or proto/telemetry/v1/*.proto
# 2. Regenerate Go code
cd proto && buf generate

# 3. Generated files appear in pkg/generated/proto/
# 4. Update service code to use new protos
# 5. Test
cd telemetry-collector && make test

# 6. Rebuild and deploy
cd telemetry-collector && make build
cd telemetry-collector && docker build -t telemetry-collector:latest .
helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform -n telemetry -f telemetry-helm/values/dev.yaml
```

### Adding a New Service

1. Create service directory: `telemetry-newservice/`
2. Create Go module: `go mod init github.com/cisco-interview/telemetry-newservice`
3. Create Dockerfile (multi-stage)
4. Create Helm subchart in `helm/telemetry-platform/charts/telemetry-newservice/` (templates, values.yaml, Chart.yaml)
5. Add to umbrella `Chart.yaml` dependencies
6. Update root `Makefile` to include new service in `SERVICES` variable

**Note**: Do NOT create individual `helm/` directories in service folders. All Kubernetes deployment configuration goes through the umbrella chart in `telemetry-helm/telemetry-platform/`.

---

## AI Assistance Documentation

### Overview

This project was developed using Claude Haiku (AI Assistant) to accelerate key phases of the development workflow. Below is a detailed breakdown of how AI was used.

### 1. Project Bootstrapping

**Prompts Used:**
- "Create a microservices monorepo structure for telemetry platform with db, message queue, collector, streamer, and api-gateway"
- "Design a Helm umbrella chart for Kubernetes deployment"
- "Generate base Go project structure with clean architecture"

**AI Assistance:**
- ✅ Generated monorepo directory structure
- ✅ Created initial `go.mod` and `go.sum` files for each service
- ✅ Designed Helm chart architecture with dependencies
- ✅ Created proto file templates and buf configuration
- ✅ Generated boilerplate Docker files (multi-stage builds)

**Manual Work:**
- Modified proto files based on domain requirements
- Customized service-specific configurations
- Implemented business logic

---

### 2. Code Generation & Scaffolding

**Prompts Used:**
- "Generate API Gateway handler for telemetry endpoints"
- "Create collector service with PostgreSQL adapter"
- "Generate message queue broker with gRPC service"
- "Create Streamer CSV reader implementation"

**AI Assistance:**
- ✅ Generated REST endpoint handlers with Gin framework
- ✅ Created database models and SQL adapters
- ✅ Generated gRPC service stubs from protos
- ✅ Created streaming logic with buffering
- ✅ Generated configuration structs

**Manual Work:**
- Implemented actual business logic (metrics calculation, transformations)
- Tuned performance parameters
- Added domain-specific error handling

---

### 3. Unit Tests

**Prompts Used:**
- "Generate unit tests for telemetry service with table-driven tests"
- "Create mock adapters for database and message queue"
- "Generate table-driven tests for config utilities"

**AI Assistance:**
- ✅ Generated test file structure and patterns
- ✅ Created mock implementations using interfaces
- ✅ Generated table-driven test cases
- ✅ Created test fixtures and helpers
- ✅ Generated setup/teardown code

**Manual Work:**
- Defined test cases specific to business logic
- Tuned assertions and test coverage
- Created integration test scenarios

---

### 4. Build Environment & Packaging

**Prompts Used:**
- "Create Makefile for unified build orchestration of all services"
- "Generate Docker build targets with image tagging"
- "Create Helm values files for dev/staging/prod"
- "Generate buf configuration for proto code generation"

**AI Assistance:**
- ✅ Generated comprehensive Makefile with 30+ targets
- ✅ Created Docker build pipeline with multi-stage optimization
- ✅ Generated Helm values for all environments
- ✅ Created buf configuration for proto generation
- ✅ Generated shell scripts for deployment automation

**Manual Work:**
- Fine-tuned Makefile targets based on actual build needs
- Customized resource limits for each environment
- Optimized Docker image sizes

---

### 5. Documentation

**Prompts Used:**
- "Generate comprehensive README with architecture diagrams"
- "Create Mermaid diagrams for system architecture and data flow"
- "Generate API documentation template"

**AI Assistance:**
- ✅ Generated README structure with sections
- ✅ Created Mermaid diagrams (architecture, data flow, dependencies)
- ✅ Generated OpenAPI specification template
- ✅ Created Helm chart documentation

**Manual Work:**
- Customized diagrams to reflect actual architecture
- Added specific examples and configurations
- Added security and performance notes

---

### 6. Kubernetes & Helm

**Prompts Used:**
- "Generate Helm templates for Go service deployment"
- "Create StatefulSet for PostgreSQL with persistent storage"
- "Generate Ingress and Service manifests"
- "Create HPA (Horizontal Pod Autoscaler) for collector and streamer"

**AI Assistance:**
- ✅ Generated deployment manifests with best practices
- ✅ Created StatefulSet for database persistence
- ✅ Generated Ingress configuration (nginx-compatible)
- ✅ Created HPA templates with CPU/memory metrics
- ✅ Generated PVC templates for storage
- ✅ Created initContainer configs for service ordering

**Manual Work:**
- Customized resource requests/limits per environment
- Tuned HPA scaling parameters
- Added service-to-service communication specs

---

### 7. Configuration Management

**Prompts Used:**
- "Create shared config utilities for all services"
- "Generate environment variable handling with defaults"
- "Create logger interface for consistent logging"

**AI Assistance:**
- ✅ Generated `pkg/config/common.go` with env var utilities
- ✅ Created configuration struct templates
- ✅ Generated logger interface and simple implementation
- ✅ Created default value strategies

**Manual Work:**
- Implemented service-specific configuration extensions
- Added custom validators for configuration

---

### Efficiency Gains

| Phase | Manual Time (Est.) | With AI | Savings |
|-------|---|---|---|
| Monorepo Setup | 4-6 hours | 30 mins | **90%** |
| Proto Files | 2-3 hours | 20 mins | **85%** |
| Base Services | 8-10 hours | 1 hour | **85%** |
| Unit Tests | 6-8 hours | 1 hour | **85%** |
| Helm Charts | 4-6 hours | 45 mins | **88%** |
| Makefiles | 2-3 hours | 15 mins | **90%** |
| Documentation | 3-4 hours | 30 mins | **87%** |
| **TOTAL** | **~30 hours** | **~3.5 hours** | **~88%** |

---

### AI Limitations & Manual Intervention

While AI was highly effective for scaffolding, several areas required expert manual refinement:

1. **Business Logic**: AI generated templates; domain experts implemented actual metrics processing
2. **Performance Tuning**: AI provided defaults; manual profiling and optimization needed
3. **Security**: AI followed templates; security review and hardening performed manually
4. **Integration Testing**: AI generated patterns; integration tests written manually
5. **Error Handling**: AI generated basic error structs; domain-specific error mapping done manually

---

## Troubleshooting

### Common Issues

**Issue**: Pods stuck in `Init:0/1`
```bash
# Check init container logs
kubectl logs <pod-name> -n telemetry -c wait-for-mq

# The service it's waiting for may not be ready yet
# Check the dependency service status
kubectl describe pod <pod-name> -n telemetry
```

**Issue**: Database connection fails
```bash
# Verify credentials Secret exists
kubectl get secret -n telemetry | grep db

# Check DB pod logs
kubectl logs -n telemetry statefulset/telemetry-db

# Test connectivity
kubectl run -it --rm debug --image=postgres:16-alpine --restart=Never -- \
  psql -h telemetry-db.telemetry.svc.cluster.local -U telemetry telemetry
```

**Issue**: Message Queue unavailable
```bash
# Check MQ pod status
kubectl get pods -n telemetry -l app=telemetry-message-queue

# View MQ logs
kubectl logs -n telemetry deployment/telemetry-message-queue

# Test gRPC connectivity
grpcurl -plaintext telemetry-message-queue.telemetry.svc.cluster.local:50051 list
```

---

## Contributing

1. Create feature branch: `git checkout -b feature/your-feature`
2. Make changes and add tests: `cd telemetry-collector && make test`
3. Format code: `cd telemetry-collector && gofmt -w ./...`
4. Build and validate: `cd telemetry-collector && make build && docker build -t telemetry-collector:latest . && helm lint telemetry-helm/telemetry-platform`
5. Submit PR with description

---

## License

(Specify your license here)

---

## Contact & Support

For issues, questions, or contributions, please:
- Open an issue on GitHub
- Check existing documentation in each service's `README.md`
- Review Helm chart documentation in `telemetry-helm/telemetry-platform/README.md`

---

**Last Updated**: May 29, 2026  
**Monorepo Version**: 1.0.0  
**Status**: Production Ready ✅
