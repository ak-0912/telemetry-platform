.PHONY: build build-binaries check test test-coverage proto run vet lint precommit-checks

APP_CMD := ./cmd/telemetry-streamer
BIN_DIR := bin
BUF_VERSION ?= v1.50.0
CACHE_ENV := XDG_CACHE_HOME="$(CURDIR)/.cache" GOCACHE="$(CURDIR)/.cache/go-build"

# Compile only → ./bin/telemetry-streamer
build: build-binaries

# Vet + lint + compile (use in CI or before release)
check: vet lint build-binaries

build-binaries:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/telemetry-streamer $(APP_CMD)

test:
	go test ./...

COVERAGE_PKGS := ./internal/...
COVERAGE_MIN    ?= 70

test-coverage:
	go test $(COVERAGE_PKGS) -coverprofile=coverage.out -covermode=atomic
	@go tool cover -func=coverage.out | grep '^total:'
	@pct=$$(go tool cover -func=coverage.out | grep '^total:' | awk '{print $$NF}' | tr -d '%'); \
	awk -v p="$$pct" -v m="$(COVERAGE_MIN)" 'BEGIN { \
		if (p+0 < m) { printf "error: coverage %.1f%% < required %.1f%%\n", p, m; exit 1 } \
		printf "ok: coverage %.1f%% (minimum %.1f%%)\n", p, m \
	}'

proto:
	go run github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION) generate

# Optional ARGS: -addr host:port -csv path -topic name (see README)
run:
	go run $(APP_CMD) $(ARGS)

vet:
	go vet ./...

# Uses staticcheck via go run (no global install required).
lint:
	$(CACHE_ENV) go run honnef.co/go/tools/cmd/staticcheck@latest ./...

precommit-checks:
	./scripts/precommit-checks.sh
