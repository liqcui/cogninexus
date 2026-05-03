{{/*
Expand the name of the chart.
*/}}
{{- define "cogninexus.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
*/}}
{{- define "cogninexus.fullname" -}}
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

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "cogninexus.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "cogninexus.labels" -}}
helm.sh/chart: {{ include "cogninexus.chart" . }}
{{ include "cogninexus.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "cogninexus.selectorLabels" -}}
app.kubernetes.io/name: {{ include "cogninexus.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "cogninexus.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "cogninexus.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/*
API Gateway labels
*/}}
{{- define "cogninexus.apiGateway.labels" -}}
{{ include "cogninexus.labels" . }}
app: api-gateway
component: gateway
tier: gateway
{{- end }}

{{/*
API Gateway selector labels
*/}}
{{- define "cogninexus.apiGateway.selectorLabels" -}}
app: api-gateway
release: {{ .Release.Name }}
{{- end }}

{{/*
Backend service labels template
*/}}
{{- define "cogninexus.service.labels" -}}
{{ include "cogninexus.labels" . }}
app: {{ .serviceName }}
component: backend
tier: application
{{- end }}

{{/*
Backend service selector labels template
*/}}
{{- define "cogninexus.service.selectorLabels" -}}
app: {{ .serviceName }}
release: {{ .Release.Name }}
{{- end }}

{{/*
PostgreSQL connection string
*/}}
{{- define "cogninexus.postgresql.host" -}}
{{- if .Values.postgresql.enabled }}
{{- printf "%s-postgresql" .Release.Name }}
{{- else }}
{{- .Values.externalDatabase.host }}
{{- end }}
{{- end }}

{{/*
Redis connection string
*/}}
{{- define "cogninexus.redis.host" -}}
{{- if .Values.redis.enabled }}
{{- printf "%s-redis-master" .Release.Name }}
{{- else }}
{{- .Values.externalRedis.host }}
{{- end }}
{{- end }}

{{/*
Consul address
*/}}
{{- define "cogninexus.consul.address" -}}
{{- if .Values.consul.enabled }}
{{- printf "%s-consul-server:8500" .Release.Name }}
{{- else }}
{{- .Values.externalConsul.address }}
{{- end }}
{{- end }}
