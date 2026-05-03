#!/usr/bin/env bash

# Generate Kubernetes Manifests for CogniNexus
# This script creates all necessary Kubernetes YAML files

set -euo pipefail

BASE_DIR="deployments/kubernetes/base"
mkdir -p "$BASE_DIR"

echo "Generating Kubernetes manifests..."

# 1. API Gateway Deployment
cat > "$BASE_DIR/api-gateway.yaml" << 'YAML'
apiVersion: v1
kind: ConfigMap
metadata:
  name: api-gateway-config
  namespace: cogninexus-prod
data:
  config.yaml: |
    gateway:
      port: "8000"
      timeout: 30
      retry: 3
    consul:
      enabled: true
      address: "consul.cogninexus-infra.svc.cluster.local:8500"
      registry_mode: "hybrid"
    logger:
      level: "info"
      format: "json"
      output: "stdout"

---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-gateway
  namespace: cogninexus-prod
  labels:
    app: api-gateway
    version: v0.1.0
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  selector:
    matchLabels:
      app: api-gateway
  template:
    metadata:
      labels:
        app: api-gateway
        version: v0.1.0
    spec:
      serviceAccountName: api-gateway
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000
      containers:
      - name: api-gateway
        image: cogninexus/api-gateway:v0.1.0
        ports:
        - name: http
          containerPort: 8000
        env:
        - name: GATEWAY_PORT
          value: "8000"
        - name: CONSUL_ADDRESS
          value: "consul.cogninexus-infra.svc.cluster.local:8500"
        resources:
          requests:
            cpu: 200m
            memory: 256Mi
          limits:
            cpu: 1000m
            memory: 512Mi
        livenessProbe:
          httpGet:
            path: /health
            port: 8000
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8000
          initialDelaySeconds: 10
          periodSeconds: 5
        volumeMounts:
        - name: config
          mountPath: /etc/cogninexus
          readOnly: true
      volumes:
      - name: config
        configMap:
          name: api-gateway-config

---
apiVersion: v1
kind: Service
metadata:
  name: api-gateway
  namespace: cogninexus-prod
spec:
  type: ClusterIP
  selector:
    app: api-gateway
  ports:
  - name: http
    port: 8000
    targetPort: 8000

---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: api-gateway
  namespace: cogninexus-prod
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: api-gateway
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
YAML

echo "✓ Created api-gateway.yaml"

# 2. Auth Service
cat > "$BASE_DIR/auth-service.yaml" << 'YAML'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: auth-service
  namespace: cogninexus-prod
  labels:
    app: auth-service
    version: v0.1.0
spec:
  replicas: 2
  selector:
    matchLabels:
      app: auth-service
  template:
    metadata:
      labels:
        app: auth-service
        version: v0.1.0
    spec:
      serviceAccountName: auth-service
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
      containers:
      - name: auth-service
        image: cogninexus/auth-service:v0.1.0
        ports:
        - name: http
          containerPort: 8081
        env:
        - name: SERVER_PORT
          value: "8081"
        - name: DB_HOST
          value: "postgresql.cogninexus-infra.svc.cluster.local"
        - name: DB_PORT
          value: "5432"
        - name: REDIS_ADDRESS
          value: "redis.cogninexus-infra.svc.cluster.local:6379"
        - name: CONSUL_ADDRESS
          value: "consul.cogninexus-infra.svc.cluster.local:8500"
        resources:
          requests:
            cpu: 100m
            memory: 256Mi
          limits:
            cpu: 500m
            memory: 512Mi
        livenessProbe:
          httpGet:
            path: /health
            port: 8081
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8081
          initialDelaySeconds: 10
          periodSeconds: 5

---
apiVersion: v1
kind: Service
metadata:
  name: auth-service
  namespace: cogninexus-prod
spec:
  type: ClusterIP
  selector:
    app: auth-service
  ports:
  - name: http
    port: 8081
    targetPort: 8081
YAML

echo "✓ Created auth-service.yaml"

# 3. Ingress
cat > "$BASE_DIR/ingress.yaml" << 'YAML'
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: cogninexus-ingress
  namespace: cogninexus-prod
  annotations:
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/limit-rps: "100"
    cert-manager.io/cluster-issuer: "letsencrypt-prod"
spec:
  ingressClassName: nginx
  tls:
  - hosts:
    - api.cogninexus.com
    secretName: cogninexus-tls
  rules:
  - host: api.cogninexus.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: api-gateway
            port:
              number: 8000
YAML

echo "✓ Created ingress.yaml"

echo ""
echo "✅ All Kubernetes manifests generated successfully!"
echo ""
echo "Files created in: $BASE_DIR/"
ls -lh "$BASE_DIR"
