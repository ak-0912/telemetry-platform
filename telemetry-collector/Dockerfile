# syntax=docker/dockerfile:1
# Build from repo root: docker build -f telemetry-collector/Dockerfile -t telemetry-collector:latest .

ARG GO_VERSION=1.25

FROM golang:${GO_VERSION}-alpine AS deps
WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY proto/ ./proto/
COPY telemetry-collector/go.mod telemetry-collector/go.sum ./telemetry-collector/
WORKDIR /src/telemetry-collector
ENV GOTOOLCHAIN=auto
RUN go mod download

FROM golang:${GO_VERSION}-alpine AS builder
WORKDIR /src

RUN apk add --no-cache ca-certificates git

ENV GOTOOLCHAIN=auto
COPY --from=deps /go/pkg/mod /go/pkg/mod
COPY proto/ ./proto/
COPY telemetry-collector/ ./telemetry-collector/
WORKDIR /src/telemetry-collector

ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath \
    -ldflags="-s -w" \
    -o /out/collector \
    ./cmd/collector

FROM alpine:3.20 AS runtime

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -g 65532 -S app \
    && adduser -u 65532 -S -G app -h /nonexistent -s /sbin/nologin app

WORKDIR /app

COPY --from=builder /out/collector /app/collector

USER app:app
ENTRYPOINT ["/app/collector"]
