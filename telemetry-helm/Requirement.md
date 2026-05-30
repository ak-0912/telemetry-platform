Generate a Helm v3 umbrella chart named telemtry-platform that deploys five services as subcharts:
-   telemetry-db(Postgress, statefulset, headless + clusterIP service, init SQL ConfigMap, Secret for credentials)
- telemetry-message-queue(gRPC broker, Deployment, PVC for WAL service)
- telemetry-collector( Deployment, service, HPA, initContainers wait for DB + MQ)
- telemetry-streamer( StatefulSet, Service + headless Service, ConfigMap mount for CSV, CSV sharding, initContainer wait for MQ)
- telemetry-api-gateway (Deployment, Service, Ingress rule, health endpoints, DB env)

Requirements and constraint:Produce an umbrella Chart.yaml referencing each subchart in charts/.

- Produce an umbrella Chart.yaml referencing each subchart in charts/.

- Provide a top-level values.yaml with global settings (global.db, global.messageQueue, imagePullPolicy) and per-subchart blocks to override image repository/tag, resources, replicaCount, and service/ingress settings.

For each subchart generate:
- Chart.yaml, values.yaml (with a minimal sensible default), templates/_helpers.tpl.

- templates/deployment.yaml (use StatefulSet for telemetry-db), templates/service.yaml, templates/configmap.yaml (where applicable), templates/secret.yaml (for DB), templates/pvc.yaml (when storage needed), and templates/hpa.yaml for collector/streamer.

- Liveness/readiness probes and resource requests/limits in deployments.

- Use Helm best-practice templating: include helpers, toYaml, nindent.

- Use values.yaml placeholders for image repo/tag and expose --set overrides.

telemetry-db specifics:
    Use Postgres image placeholder, StatefulSet with PVC template, headless service + clusterIP service.
    Add configmap containing SQL schema (simple telemetry table and parse function).
    Add secret template deriving credentials from global.db but document using real secrets.

telemetry-message-queue specifics:
    Deployment mounts PVC for WAL (RWO), exposes gRPC port (50051) and metrics port (9090).
    Provide ConfigMap-driven config (partitions, retention, fetchBatchSize).

telemetry-collector & telemetry-streamer specifics:
    Add initContainers that wait for DB and/or MQ using nc before app container starts.
    Mount CSV as ConfigMap for streamer; document alternate PVC option.

telemetry-api-gateway specifics:
    Expose via ClusterIP service + Ingress rule. Use values.yaml options for enabling ingress and host name.

Add top-level README.md describing:
    Quick start for local dev with kind: build images, kind load docker-image ..., create namespace, create CSV ConfigMap, helm dependency build, helm upgrade --install telemetry . -n telemetry --values values/dev.yaml.
    How to override image tags with --set.
    Notes: do NOT store real secrets in repo; recommend SealedSecrets/ExternalSecrets.


Include a small values/dev.yaml override example for local testing (IfNotPresent imagePullPolicy, telemetry-csv-data configmap name).
Keep templates minimal but functional and idempotent (Helm install/upgrade safe).
Add helm lint friendly structure; include basic comments explaining key values.
Do not add provider-specific assumptions beyond kind compatibility (ClusterIP, nginx ingress).

Outputs expected (file tree; create these files in the generated chart):

    telemetry-platform/Chart.yaml
    telemetry-platform/values.yaml
    telemetry-platform/values/dev.yaml
    telemetry-platform/charts/telemetry-db/{Chart.yaml,values.yaml,templates/*}
    telemetry-platform/charts/telemetry-message-queue/{...}
    telemetry-platform/charts/telemetry-collector/{...}
    telemetry-platform/charts/telemetry-streamer/{...}
    telemetry-platform/charts/telemetry-api-gateway/{...}
    telemetry-platform/README.md
Keep the generated YAML concise (no >400-line single files), and use clear placeholders like REPLACE_WITH_IMAGE_REPO and REPLACE_WITH_IMAGE_TAG where appropriate.


