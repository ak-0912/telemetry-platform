# syntax=docker/dockerfile:1
# Build from repo root: docker build -f telemetry-api-gateway/Dockerfile -t telemetry-api-gateway:latest .

ARG GO_VERSION=1.25
FROM golang:${GO_VERSION}-bookworm AS build

WORKDIR /src/telemetry-api-gateway

COPY telemetry-api-gateway/go.mod telemetry-api-gateway/go.sum ./
RUN go mod download

COPY telemetry-api-gateway/ .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot AS runtime

WORKDIR /

COPY --from=build /out/api /api

ENV HTTP_ADDR=0.0.0.0:8080

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/api"]
