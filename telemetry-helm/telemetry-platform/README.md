# telemetry-platform (Helm v3 umbrella)

Umbrella chart that installs **telemetry-db** (PostgreSQL), **telemetry-message-queue** (gRPC broker + WAL PVC), **telemetry-collector**, **telemetry-streamer**, and **telemetry-api-gateway** as subcharts under `charts/`.

## Deployment order (logical vs Helm)

A single `helm install` applies **all** manifests in one revision; Kubernetes does **not** guarantee creation order across unrelated resources. Treat the sequence below as the **intended runtime dependency chain**, enforced by **StatefulSet rollout**, **readiness probes**, and **initContainers** (`nc` waits), not by Helm alone.

1. **telemetry-db** — StatefulSet starts first in practice because dependent workloads block until TCP `5432` is open. Optional **init SQL ConfigMap** (`telemetry-db.initSql.enabled`, default `true`) mounts under `/docker-entrypoint-initdb.d` and runs on **first empty data directory only**. If you apply schema with a **migration tool** instead, set `telemetry-db.initSql.enabled: false` so no DB ConfigMap is created or mounted. For **versioned migrations** on upgrades, use a migration Job, operator, or CI; do not rely on `initdb.d` alone for ongoing changes.
2. **telemetry-message-queue** — Broker Deployment becomes Ready when probes pass; **gRPC is reachable** when pods are Ready and the ClusterIP Service fronts port `50051` (collector/streamer initContainers wait on that TCP port).
3. **telemetry-api-gateway** — Waits for PostgreSQL via initContainer (`telemetry-api-gateway.waitFor.db`, default on), then serves HTTP with DB env wired from the DB credentials Secret.
4. **telemetry-collector** — initContainers wait for **DB** and **MQ** before the app container starts.
5. **telemetry-streamer** — initContainer waits for **MQ**. Runs as a **StatefulSet** with CSV sharding (`SHARD_INDEX` / `SHARD_TOTAL`). Default values use a CSV **inside the streamer image** (`telemetry-streamer.csv.embedded.envOnly` sets `TELEMETRY_CSV_PATH`). If you use a **ConfigMap** or **PVC** instead, create resources / align values before install.

For GitOps tools that support explicit waves (e.g. Argo CD sync waves), you can mirror this sequence with annotations; plain Helm users rely on the waits above.

## Prerequisites

- Kubernetes cluster (tested with generic ClusterIP services; examples use [kind](https://kind.sigs.k8s.io/)).
- [Helm 3](https://helm.sh/docs/intro/install/)
- [Ingress NGINX](https://kubernetes.github.io/ingress-nginx/deploy/) (or compatible controller) if you enable Ingress for the API gateway.

## Quick start (kind, local dev)

0. **Create the cluster** (optional [`kind-config.yml`](kind-config.yml): ingress-ready label + host ports `80`/`443`):

   ```bash
   kind create cluster --config kind-config.yml --name telemetry
   kubectl apply -f https://raw.githubusercontent.com/kubernetes/ingress-nginx/main/deploy/static/provider/kind/deploy.yaml
   ```

   Add `127.0.0.1 telemetry.local` to `/etc/hosts` so the dev Ingress host resolves.

1. **Build service images** (your application Dockerfiles) and tag them consistently with the values you will pass to Helm.

2. **Load images into kind** (replace tags; cluster name must match `kind create`, e.g. `telemetry`):

   ```bash
   kind load docker-image telemetry-message-queue:latest --name telemetry
   kind load docker-image telemetry-collector:latest --name telemetry
   kind load docker-image telemetry-streamer:latest --name telemetry
   kind load docker-image telemetry-api-gateway:latest --name telemetry
   kind load docker-image telemetry-db:latest --name telemetry
   ```

3. **Create namespace**:

   ```bash
   kubectl create namespace telemetry
   ```

4. **Streamer CSV** — default is **file in the image** only (`COPY` into the path in `telemetry-streamer.csv.embedded.envOnly.path`; app reads `TELEMETRY_CSV_PATH`). Skip this step unless you use a ConfigMap:

   ```bash
   kubectl -n telemetry create configmap telemetry-csv-data \
     --from-file=dcgm_metrics_20250718_134233.csv=./path/to/dcgm_metrics_20250718_134233.csv
   ```

   Then set `telemetry-streamer.csv.existingConfigMap` and turn off `csv.embedded.envOnly.enabled`.

5. **Build chart dependencies** (from this directory):

   ```bash
   cd telemetry-platform
   helm dependency build
   ```

6. **Install / upgrade** (release name `telemetry` matches the default Secret name pattern for the DB credentials):

   ```bash
   helm upgrade --install telemetry . -n telemetry \
     --values values/dev.yaml \
     --set telemetry-db.image.repository=postgres \
     --set telemetry-db.image.tag=16-alpine \
     --set telemetry-message-queue.image.repository=your-registry/telemetry-message-queue \
     --set telemetry-message-queue.image.tag=dev \
     --set telemetry-collector.image.repository=your-registry/telemetry-collector \
     --set telemetry-collector.image.tag=dev \
     --set telemetry-streamer.image.repository=your-registry/telemetry-streamer \
     --set telemetry-streamer.image.tag=dev \
     --set telemetry-api-gateway.image.repository=your-registry/telemetry-api-gateway \
     --set telemetry-api-gateway.image.tag=dev
   ```

   For a minimal Postgres password override at install time (do **not** commit real credentials):

   ```bash
   --set global.db.password='your-temporary-password'
   ```

## Overriding image tags with `--set`

Images default to placeholders `REPLACE_WITH_IMAGE_REPO` / `REPLACE_WITH_IMAGE_TAG` in `values.yaml`. Override per subchart:

```bash
helm upgrade --install telemetry . -n telemetry \
  --set telemetry-collector.image.repository=myrepo/collector \
  --set telemetry-collector.image.tag=1.2.3
```

Use `global.imagePullPolicy` (or per-chart `imagePullPolicy` where defined) for pull policy; `values/dev.yaml` sets `IfNotPresent` for local clusters.

## Security notes

- **Do not store real database passwords or TLS keys in this repository.** The chart ships with placeholder credentials for convenience only.
- For production, use a secrets manager or GitOps-friendly secret controllers such as [Sealed Secrets](https://github.com/bitnami-labs/sealed-secrets) or [External Secrets Operator](https://external-secrets.io/), and inject credentials via `Secret` references or your platform’s preferred mechanism.
- The API gateway loads `TELEMETRY_DB_PASSWORD` from the Secret created by the **telemetry-db** subchart by default (`<release>-telemetry-db-credentials`, key `postgres-password`). Override `telemetry-api-gateway.env.dbPasswordSecretName` if you rename that Secret.

### Pre-created DB credentials Secret (no password in Helm values)

1. Create the Secret **before** install (same namespace as the release). Default keys expected by Postgres and the API gateway password ref:

   ```bash
   kubectl -n telemetry create secret generic telemetry-pg-creds \
     --from-literal=postgres-user=telemetry \
     --from-literal=postgres-password='YOUR_PASSWORD' \
     --from-literal=postgres-database=telemetry
   ```

2. Point Helm at it so the chart **does not** render its own credentials `Secret`:

   ```bash
   helm upgrade --install telemetry . -n telemetry \
     --set global.db.existingSecret=telemetry-pg-creds
   ```

   The **telemetry-db** StatefulSet and **telemetry-api-gateway** both read `global.db.existingSecret`. If your Secret uses different key names, set `telemetry-db.auth.secretKeys` (e.g. `passwordKey`) and `telemetry-api-gateway.env.dbPasswordSecretKey` to match.

## Streamer CSV: ConfigMap vs PVC (large files in image)

- **ConfigMap** — fine for small files (`telemetry-streamer.csv.existingConfigMap` or inline `csv.data`). Kubernetes limits ConfigMap size (~1 MiB).
- **PVC + initContainer** — for **large CSV shipped inside the streamer image**: enable `telemetry-streamer.csv.pvc.enabled` and `telemetry-streamer.csv.initCopy.enabled`, set `initCopy.sourcePath` to the path **inside your image**, and align `csv.fileName` / `csv.mountPath` with where the app reads the file. An initContainer (same image as the app) copies `sourcePath` → `$mountPath/$fileName` on the PVC after `wait-for-mq`. Clear the PVC or set `initCopy.skipIfDestinationExists: false` to force a fresh copy.
- **Image only** — set `csv.pvc.enabled: false`, leave ConfigMap unset, and use `telemetry-streamer.csv.embedded.envOnly` so the app reads `TELEMETRY_CSV_PATH` (or your env name) with no volume.

## Verify install

After `helm upgrade --install`, confirm the release and data path. Use namespace `telemetry` (or your install namespace).

```bash
helm status telemetry-platform -n telemetry
kubectl get pods -n telemetry
kubectl rollout status deployment/telemetry-platform-telemetry-api-gateway -n telemetry
```

Port-forward and hit the API:

```bash
kubectl port-forward svc/telemetry-platform-telemetry-api-gateway 8080:8080 -n telemetry
curl -sv http://localhost:8080/health/ready   # expect HTTP 204
curl -s http://localhost:8080/api/v1/gpus
open http://localhost:8080/docs
```

Confirm ingest (wait ~30–60s after pods are Ready):

```bash
kubectl logs telemetry-platform-telemetry-streamer-0 -n telemetry --tail=5
kubectl logs deployment/telemetry-platform-telemetry-collector -n telemetry --tail=5
```

Full checklist and troubleshooting: [QUICKSTART.md — Verify deployment](../../QUICKSTART.md#verify-deployment).

## Linting

```bash
helm dependency build
helm lint .
```

## Provider assumptions

Templates use standard **ClusterIP** Services and an optional **Ingress** with `ingressClassName: nginx`. No cloud-specific resources are required beyond a default `StorageClass` if you enable PVCs.
