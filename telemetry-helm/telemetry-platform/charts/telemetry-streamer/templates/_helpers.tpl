{{- define "telemetry-streamer.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "telemetry-streamer.fullname" -}}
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

{{- define "telemetry-streamer.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | quote }}
app.kubernetes.io/name: {{ include "telemetry-streamer.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "telemetry-streamer.selectorLabels" -}}
app.kubernetes.io/name: {{ include "telemetry-streamer.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "telemetry-streamer.imagePullPolicy" -}}
{{- $g := .Values.global | default dict -}}
{{- coalesce .Values.imagePullPolicy $g.imagePullPolicy "IfNotPresent" }}
{{- end }}

{{- define "telemetry-streamer.mqHost" -}}
{{- $g := .Values.global | default dict -}}
{{- $mq := $g.messageQueue | default dict -}}
{{- coalesce .Values.waitFor.mq.host $mq.host (printf "%s-telemetry-message-queue" .Release.Name) }}
{{- end }}

{{- define "telemetry-streamer.mqPort" -}}
{{- $g := .Values.global | default dict -}}
{{- $mq := $g.messageQueue | default dict -}}
{{- coalesce .Values.waitFor.mq.port $mq.port 50051 }}
{{- end }}

{{- define "telemetry-streamer.csvConfigMapName" -}}
{{- if .Values.csv.existingConfigMap }}
{{- .Values.csv.existingConfigMap }}
{{- else }}
{{- include "telemetry-streamer.fullname" . }}-csv
{{- end }}
{{- end }}

{{- define "telemetry-streamer.usePvcForCsv" -}}
{{- if .Values.csv.pvc.enabled }}true{{- end }}
{{- end }}

{{- define "telemetry-streamer.useConfigMapForCsv" -}}
{{- if and (not .Values.csv.pvc.enabled) (or .Values.csv.existingConfigMap (not (empty .Values.csv.data))) }}true{{- end }}
{{- end }}

{{- define "telemetry-streamer.pvcName" -}}
{{- printf "%s-csv" (include "telemetry-streamer.fullname" .) }}
{{- end }}

{{- define "telemetry-streamer.mqGRPCAddr" -}}
{{- printf "%s:%v" (include "telemetry-streamer.mqHost" .) (include "telemetry-streamer.mqPort" . | int) }}
{{- end }}

{{- define "telemetry-streamer.headlessServiceName" -}}
{{- printf "%s-headless" (include "telemetry-streamer.fullname" .) }}
{{- end }}

{{- define "telemetry-streamer.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "telemetry-streamer.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{- define "telemetry-streamer.maxReplicas" -}}
{{- .Values.sharding.maxReplicas | default 10 | int }}
{{- end }}
