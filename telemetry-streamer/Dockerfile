# Multi-stage build for telemetry-streamer (cmd/telemetry-streamer).
# Build from repo root: docker build -f telemetry-streamer/Dockerfile -t telemetry-streamer:latest .

FROM golang:1.25 AS builder

WORKDIR /src

COPY proto/ ./proto/
COPY telemetry-streamer/go.mod telemetry-streamer/go.sum ./telemetry-streamer/
WORKDIR /src/telemetry-streamer
RUN go mod download

COPY telemetry-streamer/ .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" \
    -o /out/telemetry-streamer ./cmd/telemetry-streamer

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /out/telemetry-streamer /app/telemetry-streamer
COPY --chown=nonroot:nonroot telemetry-streamer/dcgm_metrics_20250718_134233.csv /app/dcgm_metrics_20250718_134233.csv

ENV CSV_PATH=/app/dcgm_metrics_20250718_134233.csv

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/app/telemetry-streamer"]
