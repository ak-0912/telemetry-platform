{{- define "telemetry-db.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "telemetry-db.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{- define "telemetry-db.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | quote }}
app.kubernetes.io/name: {{ include "telemetry-db.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "telemetry-db.selectorLabels" -}}
app.kubernetes.io/name: {{ include "telemetry-db.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "telemetry-db.imagePullPolicy" -}}
{{- $g := .Values.global | default dict -}}
{{- coalesce .Values.imagePullPolicy $g.imagePullPolicy "IfNotPresent" }}
{{- end }}

{{- define "telemetry-db.postgresUser" -}}
{{- $g := .Values.global | default dict -}}
{{- $db := $g.db | default dict -}}
{{- coalesce $db.user .Values.auth.username "telemetry" }}
{{- end }}

{{- define "telemetry-db.postgresPassword" -}}
{{- $g := .Values.global | default dict -}}
{{- $db := $g.db | default dict -}}
{{- coalesce $db.password .Values.auth.password "telemetry" }}
{{- end }}

{{- define "telemetry-db.postgresDatabase" -}}
{{- $g := .Values.global | default dict -}}
{{- $db := $g.db | default dict -}}
{{- coalesce $db.database .Values.auth.database "telemetry" }}
{{- end }}

{{- define "telemetry-db.credentialsSecretName" -}}
{{- $g := .Values.global | default dict -}}
{{- $db := $g.db | default dict -}}
{{- coalesce .Values.auth.existingSecret $db.existingSecret (printf "%s-credentials" (include "telemetry-db.fullname" .)) }}
{{- end }}

{{- define "telemetry-db.secretKeyUser" -}}
{{- $keys := .Values.auth.secretKeys | default dict -}}
{{- default "postgres-user" $keys.userKey }}
{{- end }}

{{- define "telemetry-db.secretKeyPassword" -}}
{{- $keys := .Values.auth.secretKeys | default dict -}}
{{- default "postgres-password" $keys.passwordKey }}
{{- end }}

{{- define "telemetry-db.secretKeyDatabase" -}}
{{- $keys := .Values.auth.secretKeys | default dict -}}
{{- default "postgres-database" $keys.databaseKey }}
{{- end }}

{{- define "telemetry-db.manageCredentialsSecret" -}}
{{- $g := .Values.global | default dict -}}
{{- $db := $g.db | default dict -}}
{{- if or .Values.auth.existingSecret $db.existingSecret }}false{{- else }}true{{- end }}
{{- end }}
