# PostgreSQL for Kubernetes (Helm StatefulSet).
# Schema is applied on first empty data directory via docker-entrypoint-initdb.d.
# Build from repo root: docker build -f telemetry-db/Dockerfile -t telemetry-db:latest .

FROM postgres:16-bookworm

COPY telemetry-db/migrations/20260503120000_initial.sql /docker-entrypoint-initdb.d/01-schema.sql
