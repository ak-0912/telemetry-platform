# PostgreSQL for Kubernetes (Helm StatefulSet).
# Schema is applied on first empty data directory via docker-entrypoint-initdb.d.
# For Atlas migrations against an existing DB, use: make db-apply (local dev).

FROM postgres:16-bookworm

COPY migrations/20260503120000_initial.sql /docker-entrypoint-initdb.d/01-schema.sql
