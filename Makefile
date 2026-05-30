# Root orchestration Makefile — delegates to per-service Makefiles.
# Does not replace Helm for running the full platform in Kubernetes.

ROOT        := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
GO_SERVICES := telemetry-api-gateway telemetry-collector telemetry-streamer telemetry-message-queue
IMAGE_SERVICES := telemetry-db telemetry-message-queue telemetry-collector telemetry-streamer telemetry-api-gateway

IMAGE_TAG      ?= latest
KIND_CLUSTER   ?= telemetry
HELM_RELEASE   ?= telemetry-platform
HELM_NAMESPACE ?= telemetry
HELM_CHART     := $(ROOT)/telemetry-helm/telemetry-platform
HELM_VALUES    ?= $(HELM_CHART)/values/dev.yaml
DB_PASSWORD    ?= telemetry

.DEFAULT_GOAL := help

.PHONY: help proto build check test test-coverage vet lint \
        docker-build kind-load helm-upgrade helm-uninstall \
        db-up db-down db-apply run-local stop-local

help: ## Show targets
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z0-9_.-]+:.*?## / {printf "  %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo ""
	@echo "Go services: $(GO_SERVICES)"
	@echo "Helm chart:  $(HELM_CHART)"
	@echo "Helm values: $(HELM_VALUES)"

# --- Protobuf (shared contract) ---

proto: ## Generate Go code from root proto/ (buf)
	cd $(ROOT)/proto && go run github.com/bufbuild/buf/cmd/buf@v1.50.0 generate

# --- Build & quality (all Go services) ---

build: ## Compile all Go service binaries (per-service make build)
	@$(foreach svc,$(GO_SERVICES),\
		$(MAKE) -C $(ROOT)/$(svc) build || exit 1;)

check: ## vet + lint + build for all Go services
	@$(foreach svc,$(GO_SERVICES),\
		$(MAKE) -C $(ROOT)/$(svc) check || exit 1;)

vet: ## go vet for all Go services
	@$(foreach svc,$(GO_SERVICES),\
		$(MAKE) -C $(ROOT)/$(svc) vet || exit 1;)

lint: ## staticcheck for all Go services
	@$(foreach svc,$(GO_SERVICES),\
		$(MAKE) -C $(ROOT)/$(svc) lint || exit 1;)

test: ## go test ./... for all Go services
	@$(foreach svc,$(GO_SERVICES),\
		$(MAKE) -C $(ROOT)/$(svc) test || exit 1;)

test-coverage: ## Coverage gate (70%+) for all Go services
	@$(foreach svc,$(GO_SERVICES),\
		$(MAKE) -C $(ROOT)/$(svc) test-coverage || exit 1;)

# --- Kubernetes / Helm (preferred way to run the full platform) ---

docker-build: ## Build all service Docker images (tags match Helm defaults)
	@$(foreach svc,$(IMAGE_SERVICES),\
		echo "==> docker build $(svc):$(IMAGE_TAG)" && \
		docker build -f $(ROOT)/$(svc)/Dockerfile -t $(svc):$(IMAGE_TAG) $(ROOT) || exit 1;)

kind-load: ## Load locally built images into a kind cluster
	@$(foreach svc,$(IMAGE_SERVICES),\
		kind load docker-image $(svc):$(IMAGE_TAG) --name $(KIND_CLUSTER) || exit 1;)

deploy: docker-build kind-load helm-upgrade ## Build images, load into kind, helm upgrade

helm-upgrade: ## helm upgrade --install (requires cluster + images)
	helm upgrade --install $(HELM_RELEASE) $(HELM_CHART) \
		-n $(HELM_NAMESPACE) --create-namespace \
		-f $(HELM_VALUES) \
		--set global.db.password=$(DB_PASSWORD)

helm-uninstall: ## Remove Helm release
	helm uninstall $(HELM_RELEASE) -n $(HELM_NAMESPACE)

# --- Local host stack (without Kubernetes) ---
# Order: Postgres → migrations → message queue → (collector, streamer, gateway in other terminals)

db-up: ## Start Postgres via telemetry-db devcontainer compose (:5433 on host)
	$(MAKE) -C $(ROOT)/telemetry-db db-up

db-down: ## Stop Postgres compose stack
	$(MAKE) -C $(ROOT)/telemetry-db db-down

db-apply: ## Apply Atlas migrations to local Postgres
	$(MAKE) -C $(ROOT)/telemetry-db db-apply

run-mq: ## Start message queue in background (telemetry-message-queue make run)
	$(MAKE) -C $(ROOT)/telemetry-message-queue run

stop-mq: ## Stop background message queue
	-$(MAKE) -C $(ROOT)/telemetry-message-queue stop

run-local: db-up db-apply run-mq ## Start DB + migrations + MQ; print next steps for other apps
	@echo ""
	@echo "Local stack: Postgres (:5433) + message queue (gRPC :50051, HTTP :8080) are up."
	@echo "Start the remaining services in separate terminals (startup order):"
	@echo "  1. cd telemetry-collector   && QUEUE_BACKEND=grpc MQ_GRPC_ADDR=127.0.0.1:50051 make run"
	@echo "  2. cd telemetry-streamer    && QUEUE_BACKEND=grpc MQ_GRPC_ADDR=127.0.0.1:50051 make run"
	@echo "  3. cd telemetry-api-gateway && make run-local"
	@echo ""
	@echo "Stop: make stop-local"

stop-local: stop-mq db-down ## Stop MQ and Postgres
