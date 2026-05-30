📁 Deliverables
Submit a Git repository containing
Source Code
• Applications that make up the full software stack
✅ Testing
• Unit tests are required
• System tests are a bonus (not mandatory)
✅ Packaging & Deployment
• Dockerfiles for containerizing your applications
• Helm charts to install your stack on Kubernetes
✅ API Documentation
• OpenAPI (Swagger) specification for your REST APIs
✅ README
A comprehensive README with:
o Clear and detailed writeup of system architecture and design considerations
o Build and packaging instructions
o Installation workflow
o Sample user workflow
o Description of how AI assistance was used
✅ Document your use of AI
Detailed description of the development workflow to illustrate which aspects of the
workflow were accelerated / aided by AI vs manually. Aspects like:
• How was the project / repo bootstrapped? If AI was used, document the prompts.
• How was the code bootstrapped? If AI was used, document the prompts.
• How was the unit test developed? If AI was used, document the prompts.
• How was the build env bootstrapped? If AI was used, document the prompts.


# Monorepo Implementation

✅ **Single Repository Structure**
- All 5 telemetry services (db, mq, collector, streamer, api-gateway) contained in one monorepo
- Shared protocol buffers: `proto/mq/v1/`, `proto/telemetry/v1/`
- Shared configuration utilities: `pkg/config/` (common.go, logger.go)
- Per-service build orchestration: use each service's `Makefile` in its folder

**Key Monorepo Features:**

| Component | Location | Purpose |
|-----------|----------|---------|
| **Shared Protos** | `proto/` | Message Queue & Telemetry contracts (buf-managed) |
| **Shared Config** | `pkg/config/` | Common configuration utilities, logging interface |
| **Helm Umbrella Chart** | `helm/telemetry-platform/` | Single deployment entry point for all services |
| **Helm Environments** | `values/{dev,staging,prod}.yaml` | Environment-specific configurations |
| **Build Orchestration** | `Makefile` | Unified targets for build, test, docker, deploy |

---

## Build & Deployment

**Unified Makefile Targets** (30+):
```bash
# Build all services
make build

# Build Docker images  
make docker TAG=v1.0.0

# Run tests
make test

# Deploy to Kubernetes
make k8s-deploy ENVIRONMENT=prod
```

**Helm Deployment**:
- Single `helm install` deploys all 5 services
- Service dependencies managed through readiness probes & initContainers
- Orchestrated startup: DB → MQ → API/Collector → Streamer

---
