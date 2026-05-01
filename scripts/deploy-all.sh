#!/bin/bash

# CogniNexus Platform - Complete Deployment Script
# This script deploys all components in the correct order

set -e

NAMESPACE="cogninexus"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

echo "=========================================="
echo "🚀 CogniNexus Platform - Complete Deployment"
echo "=========================================="
echo ""

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Check prerequisites
echo "📋 Checking prerequisites..."
if ! command_exists kubectl; then
    echo "❌ kubectl not found. Please install kubectl first."
    exit 1
fi

if ! command_exists helm; then
    echo "⚠️  helm not found. Some optional components may not be available."
fi

# Create namespace
echo ""
echo "📦 Creating namespace..."
kubectl create namespace $NAMESPACE --dry-run=client -o yaml | kubectl apply -f -

# Deploy MinIO (Artifact Storage)
echo ""
echo "📦 Step 1/7: Deploying MinIO..."
kubectl apply -f "$PROJECT_ROOT/deployments/kubernetes/base/minio.yaml"
echo "Waiting for MinIO to be ready..."
kubectl wait --for=condition=ready pod -l app=minio -n $NAMESPACE --timeout=300s || true
sleep 10

# Create buckets
echo "Creating MinIO buckets..."
kubectl apply -f - <<EOF
apiVersion: batch/v1
kind: Job
metadata:
  name: minio-setup-bucket-$(date +%s)
  namespace: $NAMESPACE
spec:
  template:
    spec:
      restartPolicy: Never
      containers:
      - name: mc
        image: minio/mc:latest
        command:
        - /bin/sh
        - -c
        - |
          until mc alias set myminio http://minio.$NAMESPACE.svc.cluster.local:9000 minio minio123; do
            echo "Waiting for MinIO..."
            sleep 5
          done
          mc mb myminio/cogninexus-artifacts || true
          mc mb myminio/cogninexus-reports || true
          echo "MinIO setup completed!"
EOF

# Configure Argo Workflows Artifact Repository
echo ""
echo "📦 Step 2/7: Configuring Argo Workflows..."
kubectl apply -f "$PROJECT_ROOT/deployments/kubernetes/base/argo-artifact-repository.yaml"

# Deploy Shared PVC
echo ""
echo "📦 Step 3/7: Creating shared storage..."
kubectl apply -f "$PROJECT_ROOT/deployments/kubernetes/base/workflow-results-pvc.yaml"

# Deploy Workflow Service
echo ""
echo "📦 Step 4/7: Deploying Workflow Service..."
kubectl apply -f "$PROJECT_ROOT/deployments/kubernetes/base/workflow-service.yaml"
echo "Waiting for Workflow Service to be ready..."
kubectl wait --for=condition=ready pod -l app=workflow-service -n $NAMESPACE --timeout=300s || true

# Deploy AI Gateway Service
echo ""
echo "📦 Step 5/7: Deploying AI Gateway Service..."
# Note: Assuming ai-gateway-service.yaml exists
if [ -f "$PROJECT_ROOT/deployments/kubernetes/base/ai-gateway-service.yaml" ]; then
    kubectl apply -f "$PROJECT_ROOT/deployments/kubernetes/base/ai-gateway-service.yaml"
    echo "Waiting for AI Gateway Service to be ready..."
    kubectl wait --for=condition=ready pod -l app=ai-gateway-service -n $NAMESPACE --timeout=300s || true
else
    echo "⚠️  ai-gateway-service.yaml not found, skipping..."
fi

# Deploy Report Generator Service
echo ""
echo "📦 Step 6/7: Deploying Report Generator Service..."
kubectl apply -f "$PROJECT_ROOT/deployments/kubernetes/base/report-generator-service.yaml"
echo "Waiting for Report Generator Service to be ready..."
kubectl wait --for=condition=ready pod -l app=report-generator-service -n $NAMESPACE --timeout=300s || true

# Deploy Workflow Templates
echo ""
echo "📦 Step 7/7: Installing Workflow Templates..."
kubectl apply -f "$PROJECT_ROOT/deployments/workflow-templates/analysis/ai-analysis-loop-pure-go.yaml"
kubectl apply -f "$PROJECT_ROOT/deployments/workflow-templates/examples/complete-benchmark-loop-pure-go.yaml"
kubectl apply -f "$PROJECT_ROOT/deployments/workflow-templates/examples/complete-benchmark-loop-production.yaml"

# Summary
echo ""
echo "=========================================="
echo "✅ Deployment Complete!"
echo "=========================================="
echo ""
echo "📊 Checking deployment status..."
kubectl get pods -n $NAMESPACE
echo ""
kubectl get svc -n $NAMESPACE
echo ""
kubectl get workflowtemplate -n $NAMESPACE
echo ""

echo "=========================================="
echo "🎯 Next Steps:"
echo "=========================================="
echo ""
echo "1. Create JWT token secret:"
echo "   kubectl create secret generic workflow-jwt-token \\"
echo "     --from-literal=token=<your-jwt-token> \\"
echo "     -n $NAMESPACE"
echo ""
echo "2. Submit a test workflow:"
echo "   kubectl create -f deployments/workflow-templates/examples/complete-benchmark-loop-production.yaml"
echo ""
echo "3. Monitor workflow execution:"
echo "   kubectl get workflows -n $NAMESPACE -w"
echo ""
echo "4. View logs:"
echo "   kubectl logs -n $NAMESPACE -l app=workflow-service"
echo ""
echo "=========================================="
