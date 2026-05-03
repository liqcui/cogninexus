#!/usr/bin/env bash

# Generate Helm Templates for CogniNexus

set -euo pipefail

TEMPLATE_DIR="helm/cogninexus/templates"

echo "Generating Helm templates..."

# Generate Service template for API Gateway
cat > "$TEMPLATE_DIR/api-gateway-service.yaml" << 'YAML'
{{- if .Values.apiGateway.enabled -}}
apiVersion: v1
kind: Service
metadata:
  name: {{ include "cogninexus.fullname" . }}-api-gateway
  namespace: {{ .Values.namespace.name }}
  labels:
    {{- include "cogninexus.apiGateway.labels" . | nindent 4 }}
spec:
  type: {{ .Values.apiGateway.service.type }}
  ports:
  - port: {{ .Values.apiGateway.service.port }}
    targetPort: http
    protocol: TCP
    name: http
  selector:
    {{- include "cogninexus.apiGateway.selectorLabels" . | nindent 4 }}
{{- end }}
YAML

# Generate ConfigMap for API Gateway
cat > "$TEMPLATE_DIR/api-gateway-configmap.yaml" << 'YAML'
{{- if .Values.apiGateway.enabled -}}
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ include "cogninexus.fullname" . }}-api-gateway-config
  namespace: {{ .Values.namespace.name }}
  labels:
    {{- include "cogninexus.apiGateway.labels" . | nindent 4 }}
data:
  config.yaml: |
    gateway:
      port: "{{ .Values.apiGateway.service.port }}"
      timeout: {{ .Values.apiGateway.config.timeout }}
      retry: {{ .Values.apiGateway.config.retry }}
    consul:
      enabled: {{ .Values.consul.enabled }}
      address: {{ include "cogninexus.consul.address" . | quote }}
    logger:
      level: "info"
      format: "json"
      output: "stdout"
{{- end }}
YAML

# Generate HPA for API Gateway
cat > "$TEMPLATE_DIR/api-gateway-hpa.yaml" << 'YAML'
{{- if and .Values.apiGateway.enabled .Values.apiGateway.autoscaling.enabled -}}
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: {{ include "cogninexus.fullname" . }}-api-gateway
  namespace: {{ .Values.namespace.name }}
  labels:
    {{- include "cogninexus.apiGateway.labels" . | nindent 4 }}
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: {{ include "cogninexus.fullname" . }}-api-gateway
  minReplicas: {{ .Values.apiGateway.autoscaling.minReplicas }}
  maxReplicas: {{ .Values.apiGateway.autoscaling.maxReplicas }}
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: {{ .Values.apiGateway.autoscaling.targetCPUUtilizationPercentage }}
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: {{ .Values.apiGateway.autoscaling.targetMemoryUtilizationPercentage }}
{{- end }}
YAML

# Generate Ingress
cat > "$TEMPLATE_DIR/ingress.yaml" << 'YAML'
{{- if .Values.ingress.enabled -}}
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: {{ include "cogninexus.fullname" . }}
  namespace: {{ .Values.namespace.name }}
  labels:
    {{- include "cogninexus.labels" . | nindent 4 }}
  {{- with .Values.ingress.annotations }}
  annotations:
    {{- toYaml . | nindent 4 }}
  {{- end }}
spec:
  ingressClassName: {{ .Values.ingress.className }}
  {{- if .Values.ingress.tls }}
  tls:
  {{- range .Values.ingress.tls }}
  - hosts:
    {{- range .hosts }}
    - {{ . | quote }}
    {{- end }}
    secretName: {{ .secretName }}
  {{- end }}
  {{- end }}
  rules:
  {{- range .Values.ingress.hosts }}
  - host: {{ .host | quote }}
    http:
      paths:
      {{- range .paths }}
      - path: {{ .path }}
        pathType: {{ .pathType }}
        backend:
          service:
            name: {{ include "cogninexus.fullname" $ }}-{{ .service }}
            port:
              number: {{ .port }}
      {{- end }}
  {{- end }}
{{- end }}
YAML

# Generate ServiceAccount
cat > "$TEMPLATE_DIR/serviceaccount.yaml" << 'YAML'
{{- if .Values.serviceAccount.create -}}
apiVersion: v1
kind: ServiceAccount
metadata:
  name: {{ include "cogninexus.serviceAccountName" . }}
  namespace: {{ .Values.namespace.name }}
  labels:
    {{- include "cogninexus.labels" . | nindent 4 }}
  {{- with .Values.serviceAccount.annotations }}
  annotations:
    {{- toYaml . | nindent 4 }}
  {{- end }}
{{- end }}
YAML

# Generate RBAC
cat > "$TEMPLATE_DIR/rbac.yaml" << 'YAML'
{{- if .Values.rbac.create -}}
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: {{ include "cogninexus.fullname" . }}
  namespace: {{ .Values.namespace.name }}
  labels:
    {{- include "cogninexus.labels" . | nindent 4 }}
rules:
- apiGroups: [""]
  resources: ["configmaps", "secrets"]
  verbs: ["get", "list", "watch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: {{ include "cogninexus.fullname" . }}
  namespace: {{ .Values.namespace.name }}
  labels:
    {{- include "cogninexus.labels" . | nindent 4 }}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: {{ include "cogninexus.fullname" . }}
subjects:
- kind: ServiceAccount
  name: {{ include "cogninexus.serviceAccountName" . }}
  namespace: {{ .Values.namespace.name }}
{{- end }}
YAML

# Generate Namespace
cat > "$TEMPLATE_DIR/namespace.yaml" << 'YAML'
{{- if .Values.namespace.create -}}
apiVersion: v1
kind: Namespace
metadata:
  name: {{ .Values.namespace.name }}
  labels:
    name: {{ .Values.namespace.name }}
    env: {{ .Values.global.environment }}
    {{- include "cogninexus.labels" . | nindent 4 }}
{{- end }}
YAML

echo "✓ Core templates created"

# Generate backend service templates
services=("auth" "gpu-resource" "workflow" "job-manager" "billing" "monitor" "scheduler" "tenant" "dashboard" "settings")
ports=(8081 8082 8080 8084 8085 8086 8087 8088 8083 8089)

for i in "${!services[@]}"; do
  service="${services[$i]}"
  port="${ports[$i]}"
  camelCase=$(echo "$service" | sed 's/-\([a-z]\)/\U\1/g')
  camelCase="${camelCase}Service"
  
  # Generate Deployment
  cat > "$TEMPLATE_DIR/${service}-service-deployment.yaml" << YAML
{{- if .Values.${camelCase}.enabled -}}
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "cogninexus.fullname" . }}-${service}-service
  namespace: {{ .Values.namespace.name }}
  labels:
    app: ${service}-service
    {{- include "cogninexus.labels" . | nindent 4 }}
spec:
  replicas: {{ .Values.${camelCase}.replicaCount }}
  selector:
    matchLabels:
      app: ${service}-service
      release: {{ .Release.Name }}
  template:
    metadata:
      labels:
        app: ${service}-service
        release: {{ .Release.Name }}
    spec:
      serviceAccountName: {{ include "cogninexus.serviceAccountName" . }}
      containers:
      - name: ${service}-service
        image: "{{ .Values.global.imageRegistry }}{{ .Values.${camelCase}.image.repository }}:{{ .Values.${camelCase}.image.tag }}"
        imagePullPolicy: {{ .Values.${camelCase}.image.pullPolicy }}
        ports:
        - name: http
          containerPort: ${port}
        env:
        - name: SERVER_PORT
          value: "${port}"
        - name: DB_HOST
          value: {{ include "cogninexus.postgresql.host" . | quote }}
        - name: REDIS_ADDRESS
          value: {{ include "cogninexus.redis.host" . | quote }}
        livenessProbe:
          httpGet:
            path: /health
            port: http
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: http
          initialDelaySeconds: 10
          periodSeconds: 5
        resources:
          {{- toYaml .Values.${camelCase}.resources | nindent 10 }}
{{- end }}
YAML
  
  # Generate Service
  cat > "$TEMPLATE_DIR/${service}-service.yaml" << YAML
{{- if .Values.${camelCase}.enabled -}}
apiVersion: v1
kind: Service
metadata:
  name: {{ include "cogninexus.fullname" . }}-${service}-service
  namespace: {{ .Values.namespace.name }}
  labels:
    app: ${service}-service
    {{- include "cogninexus.labels" . | nindent 4 }}
spec:
  type: {{ .Values.${camelCase}.service.type }}
  ports:
  - port: ${port}
    targetPort: http
    name: http
  selector:
    app: ${service}-service
    release: {{ .Release.Name }}
{{- end }}
YAML
  
  echo "✓ Created templates for ${service}-service"
done

echo ""
echo "✅ All Helm templates generated successfully!"
echo ""
echo "Templates created in: $TEMPLATE_DIR/"
ls -1 "$TEMPLATE_DIR" | wc -l
