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

There is no root repository setup target. Use each service README for service-specific setup and proto generation.

```bash
cd proto && buf generate
cd telemetry-collector && go test ./...
```

**Time**: ~2-3 minutes (first run includes go mod download)

---

## Local Development (No Kubernetes)

### Quick Build & Test

Build and test services from each service directory.

```bash
cd telemetry-collector && make build
cd telemetry-collector && make test
```

---

## Local Development with Kubernetes

### Quick 1-Click Deploy

This repo no longer provides a root `make` deployment pipeline. Deploy with Kind and Helm directly.

```bash
kind create cluster --name telemetry
helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform -n telemetry -f telemetry-helm/values/dev.yaml
```

### Access the API

```bash
# In another terminal, port-forward
kubectl port-forward svc/telemetry-api-gateway 8080:8080 -n telemetry

# Test in browser or curl
curl http://localhost:8080/health/ready
curl http://localhost:8080/metrics
```

### View Logs

```bash
# Follow collector logs
kubectl logs -f deployment/telemetry-collector -n telemetry

# Follow streamer logs
kubectl logs -f deployment/telemetry-streamer -n telemetry

# Follow API gateway logs
kubectl logs -f deployment/telemetry-api-gateway -n telemetry
```

### Clean Up

```bash
# Remove K8s deployment
helm uninstall telemetry-platform -n telemetry

# Remove local cluster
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
```

### Build & Push Docker Images

```bash
# Build images manually from each service directory
cd telemetry-collector && docker build -t myregistry.azurecr.io/telemetry-collector:v1.0.0 .
cd telemetry-streamer && docker build -t myregistry.azurecr.io/telemetry-streamer:v1.0.0 .
cd telemetry-api-gateway && docker build -t myregistry.azurecr.io/telemetry-api-gateway:v1.0.0 .
cd telemetry-message-queue && docker build -t myregistry.azurecr.io/telemetry-message-queue:v1.0.0 .

# Push to registry
docker push myregistry.azurecr.io/telemetry-collector:v1.0.0
```

### Update Proto Files

```bash
# Edit proto files
vim proto/telemetry/v1/telemetry.proto

# Regenerate Go code
cd proto && buf generate

# Rebuild affected services
cd telemetry-collector && make build
```

### Deploy to Staging

```bash
helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform -n telemetry-staging -f telemetry-helm/values/staging.yaml --set telemetry-collector.image.tag=v1.0.0
```

### Deploy to Production

```bash
# With specific namespace
helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform -n telemetry-prod -f telemetry-helm/values/prod.yaml --set telemetry-collector.image.tag=v1.0.0
```

---

## File Structure Reference

| Path | Purpose |
|------|---------|
| `(root Makefile removed)` | No root build orchestration — use per-service Makefiles |
| `README.md` | Full documentation with architecture diagrams |
| `MONOREPO.md` | Developer guide for monorepo conventions |
| `proto/` | Shared Protocol Buffer definitions |
| `pkg/config/` | Shared configuration utilities |
| `helm/telemetry-platform/` | Kubernetes deployment charts |
| `helm/telemetry-platform/values/` | Environment configs (dev/staging/prod) |

---

## Next Steps

1. **Read full documentation**: `cat README.md`
2. **Understand monorepo structure**: `cat MONOREPO.md`
3. **Make a code change**:
   ```bash
   # Edit a service
   vim telemetry-collector/cmd/collector/main.go
   
   # Test it
   cd telemetry-collector && make test

   # Deploy it
   cd telemetry-collector && make build && docker build -t telemetry-collector:latest . && helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform -n telemetry -f telemetry-helm/values/dev.yaml
4. **Deploy to your environment**: See "Common Tasks" above

---

## Useful Kubernetes Commands

```bash
# View all pods
kubectl get pods -n telemetry

# View pod details
kubectl describe pod <pod-name> -n telemetry

# View pod logs
kubectl logs <pod-name> -n telemetry

# Execute command in pod
kubectl exec -it <pod-name> -n telemetry -- /bin/sh

# Port-forward service
kubectl port-forward svc/<service> 8080:8080 -n telemetry

# View resource usage
kubectl top nodes
kubectl top pods -n telemetry

# Watch resources
kubectl get pods -n telemetry -w
```

---

## Troubleshooting

### Pod stuck in `Pending`

```bash
kubectl describe pod <pod-name> -n telemetry
# Check Events section for reason
```

### Container `CrashLoopBackOff`

```bash
# Check logs
kubectl logs <pod-name> -n telemetry

# Check previous logs (before crash)
kubectl logs <pod-name> -n telemetry --previous
```

### Service not accessible

```bash
# Check service endpoints
kubectl get endpoints -n telemetry

# Check service port-forward
kubectl port-forward svc/<service> <port>:8080 -n telemetry

# Test with curl
curl http://localhost:<port>/health/ready
```

---

## Need Help?

1. Check `README.md` for architecture and detailed documentation
2. Check `MONOREPO.md` for monorepo conventions and workflows
3. Check individual service `README.md` files for service-specific details
4. Use each service README for available targets

---

**Get started now**:

```bash
cd telemetry-collector && make build
kind create cluster --name telemetry
helm upgrade --install telemetry-platform telemetry-helm/telemetry-platform -n telemetry -f telemetry-helm/values/dev.yaml
```

✅ Your telemetry platform is ready!
