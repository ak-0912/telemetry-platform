# Telemetry message queue — multi-stage build (mq-server only).
# Build from repo root: docker build -f telemetry-message-queue/Dockerfile -t telemetry-message-queue:latest .

FROM golang:1.25-alpine AS builder

RUN apk add --no-cache ca-certificates

WORKDIR /src

COPY proto/ ./proto/
COPY telemetry-message-queue/go.mod telemetry-message-queue/go.sum ./telemetry-message-queue/
WORKDIR /src/telemetry-message-queue
RUN go mod download

COPY telemetry-message-queue/ .

RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" -o /out/mq-server ./cmd/server

FROM gcr.io/distroless/static:nonroot

ENV MQ_DATA_DIR=/data/mq \
    MQ_GRPC_PORT=50051 \
    MQ_HTTP_PORT=8080

COPY --from=builder /out/mq-server /mq-server

USER nonroot:nonroot

EXPOSE 50051/tcp 8080/tcp

ENTRYPOINT ["/mq-server"]
