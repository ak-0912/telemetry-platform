# Quick Start Guide

Get up and running with the telemetry monorepo in 10 minutes.

## Prerequisites

- macOS or Linux (Windows: use WSL2)
- Go 1.25+
- Docker 24+
- Kubernetes CLI (kubectl) 1.27+
- Helm 3.12+
- Kind 0.20+ (for local K8s)

## Setup (First Time)

### 1. Clone & Navigate

```bash
git clone <repo-url> telemetry
cd telemetry
```

### 2. Install Dependencies

Install required tools directly with your package manager and verify they are available.

```bash
# Example CLI checks
go version
docker version
kind version
helm version
```

### 3. Setup Development Environment

From the repo root:

```bash
make help          # list orchestration targets
make build         # compile all Go services
make test          # run unit tests

# Optional: generate shared protos
cd proto && buf generate
```

**Time**: ~2-3 minutes (first run includes go mod download)

---

## Local Development (No Kubernetes)

### Quick Build & Test

```bash
make build
make test

# Or one service
cd telemetry-collector && make build && make test
```

---

## Local Development with Kubernetes

### Quick deploy (Kind + Helm)

```bash
kind create cluster --name telemetry
make deploy
# equivalent to: make docker-build kind-load helm-upgrade
```

Or Helm only (if images are already in the cluster):

```bash
helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform \
  -n telemetry --create-namespace \
  -f telemetry-helm/telemetry-platform/values/dev.yaml \
  --set global.db.password=telemetry
```

### Verify deployment

After `make deploy` or `helm upgrade`, run this checklist. Replace `-n telemetry` with your namespace (`telemetry-staging`, `telemetry-prod`, etc.).

#### 1. Helm release

```bash
helm status telemetry-platform -n telemetry
```

Expect **STATUS: deployed** and no failed hooks.

#### 2. Workloads and pods

```bash
kubectl get deploy,sts,svc -n telemetry
kubectl get pods -n telemetry
```

All pods should be **Running** with **READY** `1/1` (or `N/N` if you scaled replicas):

| Component | Kind | Resource name |
|-----------|------|---------------|
| PostgreSQL | StatefulSet | `telemetry-platform-telemetry-db` |
| Message queue | Deployment | `telemetry-platform-telemetry-message-queue` |
| API gateway | Deployment | `telemetry-platform-telemetry-api-gateway` |
| Collector | Deployment | `telemetry-platform-telemetry-collector` |
| Streamer | StatefulSet | `telemetry-platform-telemetry-streamer` |

Confirm rollouts finished:

```bash
kubectl rollout status deployment/telemetry-platform-telemetry-api-gateway -n telemetry
kubectl rollout status deployment/telemetry-platform-telemetry-collector -n telemetry
kubectl rollout status statefulset/telemetry-platform-telemetry-streamer -n telemetry
```

#### 3. API health (port-forward)

In a separate terminal:

```bash
kubectl port-forward svc/telemetry-platform-telemetry-api-gateway 8080:8080 -n telemetry
```

```bash
curl -sv http://localhost:8080/health/live    # expect HTTP 200
curl -sv http://localhost:8080/health/ready   # expect HTTP 204
curl -s http://localhost:8080/api/v1/gpus     # expect {"gpus":[...]}
curl -s "http://localhost:8080/api/v1/gpus/0/telemetry" | head -c 500
```

**OpenAPI / Swagger UI:** [http://localhost:8080/docs](http://localhost:8080/docs) (macOS: `open http://localhost:8080/docs`)

#### 4. In-cluster smoke test (no port-forward)

```bash
kubectl run curl-test --rm -i --restart=Never -n telemetry \
  --image=curlimages/curl:8.5.0 -- \
  curl -s -o /dev/null -w "ready: %{http_code}\n" \
  http://telemetry-platform-telemetry-api-gateway:8080/health/ready
```

Expect `ready: 204`.

#### 5. Data pipeline

Wait ~30–60 seconds after pods are Ready, then confirm ingest is flowing:

```bash
kubectl logs telemetry-platform-telemetry-streamer-0 -n telemetry --tail=5
# expect: csv reader emitted records=...

kubectl logs deployment/telemetry-platform-telemetry-collector -n telemetry --tail=5
# expect: queue message saved: metric_name=...
```

With port-forward running, confirm data is queryable:

```bash
curl -s "http://localhost:8080/api/v1/gpus/0/telemetry" | head -c 300
```

#### 6. Ingress (optional, dev with kind)

If ingress-nginx is installed and `/etc/hosts` contains `127.0.0.1 telemetry.local`:

```bash
curl -s http://telemetry.local/health/ready -o /dev/null -w "%{http_code}\n"   # expect 204
curl -s http://telemetry.local/api/v1/gpus
open http://telemetry.local/docs
```

#### Troubleshooting

| Symptom | What to check |
|---------|---------------|
| Pod stuck in `Init` | Init container waiting on DB/MQ: `kubectl logs <pod> -c wait-for-db -n telemetry` |
| `ImagePullBackOff` | Rebuild and load images: `make docker-build kind-load IMAGE_TAG=latest` |
| `/health/ready` not 204 | DB not reachable; check `kubectl logs telemetry-platform-telemetry-db-0 -n telemetry` |
| Empty `gpus` list | Streamer/collector still warming up; repeat step 5 after ~1 minute |
| Helm upgrade failed | `helm status telemetry-platform -n telemetry` and recent events: `kubectl get events -n telemetry --sort-by='.lastTimestamp' \| tail -20` |

### View Logs

```bash
kubectl logs -f deployment/telemetry-platform-telemetry-collector -n telemetry
kubectl logs -f telemetry-platform-telemetry-streamer-0 -n telemetry
kubectl logs -f deployment/telemetry-platform-telemetry-api-gateway -n telemetry
```

### Clean Up

```bash
make helm-uninstall
kind delete cluster --name telemetry
```

---

## Common Tasks

### Build a Single Service

```bash
cd telemetry-collector && make build
cd telemetry-streamer && make build
cd telemetry-api-gateway && make build
```

### Run Tests for One Service

```bash
cd telemetry-collector && make test
cd telemetry-collector && make test-coverage
```

### Build All Docker Images

```bash
make docker-build
make docker-build IMAGE_TAG=v1.0.0
```

### Deploy to Staging / Prod

```bash
helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform \
  -n telemetry-staging \
  -f telemetry-helm/telemetry-platform/values/staging.yaml

helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform \
  -n telemetry-prod \
  -f telemetry-helm/telemetry-platform/values/prod.yaml
```

---

## Repository Layout

| Path | Purpose |
|------|---------|
| `Makefile` | Root orchestration: `build`, `test`, `docker-build`, `deploy`, `helm-upgrade` |
| `telemetry-helm/telemetry-platform/` | Kubernetes umbrella Helm chart |
| `telemetry-helm/telemetry-platform/values/` | Environment configs (dev/staging/prod) |
| `proto/` | Shared protobuf sources (buf; service adoption in progress) |
| `pkg/config/` | Shared config helpers (adoption in progress) |
| `telemetry-*/` | Individual service source, Dockerfile, Makefile |

---

## Useful Kubernetes Commands

```bash
kubectl get pods -n telemetry
kubectl describe pod <pod-name> -n telemetry
kubectl logs <pod-name> -n telemetry
kubectl port-forward svc/telemetry-platform-telemetry-api-gateway 8080:8080 -n telemetry
```

---

## Need Help?

1. [README.md](README.md) — architecture and detailed documentation
2. [MONOREPO.md](MONOREPO.md) — conventions and workflows
3. [telemetry-helm/telemetry-platform/README.md](telemetry-helm/telemetry-platform/README.md) — Helm chart details
4. Per-service `README.md` files

---

**Get started now**:

```bash
make deploy
helm status telemetry-platform -n telemetry
kubectl get pods -n telemetry
kubectl port-forward svc/telemetry-platform-telemetry-api-gateway 8080:8080 -n telemetry
curl -sv http://localhost:8080/health/ready
curl http://localhost:8080/api/v1/gpus
open http://localhost:8080/docs
```
