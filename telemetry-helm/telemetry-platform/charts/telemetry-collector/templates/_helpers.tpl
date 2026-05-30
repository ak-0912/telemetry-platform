{{- define "telemetry-collector.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "telemetry-collector.fullname" -}}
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

{{- define "telemetry-collector.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | quote }}
app.kubernetes.io/name: {{ include "telemetry-collector.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "telemetry-collector.selectorLabels" -}}
app.kubernetes.io/name: {{ include "telemetry-collector.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "telemetry-collector.imagePullPolicy" -}}
{{- $g := .Values.global | default dict -}}
{{- coalesce .Values.imagePullPolicy $g.imagePullPolicy "IfNotPresent" }}
{{- end }}

{{- define "telemetry-collector.dbHost" -}}
{{- $g := .Values.global | default dict -}}
{{- $db := $g.db | default dict -}}
{{- coalesce .Values.waitFor.db.host $db.host (printf "%s-telemetry-db" .Release.Name) }}
{{- end }}

{{- define "telemetry-collector.mqHost" -}}
{{- $g := .Values.global | default dict -}}
{{- $mq := $g.messageQueue | default dict -}}
{{- coalesce .Values.waitFor.mq.host $mq.host (printf "%s-telemetry-message-queue" .Release.Name) }}
{{- end }}

{{- define "telemetry-collector.mqPort" -}}
{{- $g := .Values.global | default dict -}}
{{- $mq := $g.messageQueue | default dict -}}
{{- coalesce .Values.waitFor.mq.port $mq.port 50051 }}
{{- end }}

{{- define "telemetry-collector.dbPort" -}}
{{- $g := .Values.global | default dict -}}
{{- $db := $g.db | default dict -}}
{{- coalesce .Values.waitFor.db.port $db.port 5432 }}
{{- end }}

{{- define "telemetry-collector.dbName" -}}
{{- $g := .Values.global | default dict -}}
{{- $db := $g.db | default dict -}}
{{- coalesce .Values.env.dbName $db.database "telemetry" }}
{{- end }}

{{- define "telemetry-collector.dbUser" -}}
{{- $g := .Values.global | default dict -}}
{{- $db := $g.db | default dict -}}
{{- coalesce .Values.env.dbUser $db.user "telemetry" }}
{{- end }}

{{- define "telemetry-collector.dbPasswordSecretName" -}}
{{- $g := .Values.global | default dict -}}
{{- $db := $g.db | default dict -}}
{{- coalesce .Values.env.dbPasswordSecretName $db.existingSecret (printf "%s-%s-credentials" .Release.Name "telemetry-db") }}
{{- end }}

{{- define "telemetry-collector.dbPasswordSecretKey" -}}
{{- coalesce .Values.env.dbPasswordSecretKey "postgres-password" }}
{{- end }}

{{- define "telemetry-collector.mqGRPCAddr" -}}
{{- printf "%s:%v" (include "telemetry-collector.mqHost" .) (include "telemetry-collector.mqPort" . | int) }}
{{- end }}

{{- define "telemetry-collector.maxReplicas" -}}
{{- .Values.scaling.maxReplicas | default 10 | int }}
{{- end }}
