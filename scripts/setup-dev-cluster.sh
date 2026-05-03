#!/bin/bash
set -e

# Setup local development cluster for CogniNexus

echo "🚀 Setting up CogniNexus development cluster..."

# Check prerequisites
command -v kind >/dev/null 2>&1 || { echo "❌ kind is required but not installed. Aborting."; exit 1; }
command -v kubectl >/dev/null 2>&1 || { echo "❌ kubectl is required but not installed. Aborting."; exit 1; }
command -v helm >/dev/null 2>&1 || { echo "❌ helm is required but not installed. Aborting."; exit 1; }

# Create kind cluster
echo "📦 Creating kind cluster..."
cat <<EOF | kind create cluster --name cogninexus --config=-
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
- role: control-plane
  extraPortMappings:
  - containerPort: 30080
    hostPort: 8080
    protocol: TCP
  - containerPort: 30443
    hostPort: 8443
    protocol: TCP
EOF

# Wait for cluster to be ready
echo "⏳ Waiting for cluster to be ready..."
kubectl wait --for=condition=Ready nodes --all --timeout=300s

# Create namespace
echo "📁 Creating cogninexus namespace..."
kubectl apply -f deployments/kubernetes/base/namespace.yaml

# Deploy PostgreSQL
echo "🐘 Deploying PostgreSQL..."
kubectl apply -f deployments/kubernetes/base/postgresql.yaml

# Deploy Redis
echo "📮 Deploying Redis..."
kubectl apply -f deployments/kubernetes/base/redis.yaml

# Wait for database to be ready
echo "⏳ Waiting for PostgreSQL to be ready..."
kubectl wait --for=condition=Ready pod -l app=postgres -n cogninexus --timeout=300s

echo "⏳ Waiting for Redis to be ready..."
kubectl wait --for=condition=Ready pod -l app=redis -n cogninexus --timeout=300s

# Run database migrations
echo "🔄 Running database migrations..."
# This assumes you have migrate installed
# make migrate-up DB_URL="postgres://cogninexus:changeme@localhost:5432/cogninexus?sslmode=disable"

echo "✅ Development cluster setup complete!"
echo ""
echo "📝 Next steps:"
echo "  1. Port-forward PostgreSQL: kubectl port-forward -n cogninexus svc/postgres 5432:5432"
echo "  2. Port-forward Redis: kubectl port-forward -n cogninexus svc/redis 6379:6379"
echo "  3. Run migrations: make migrate-up DB_URL=\"postgres://cogninexus:changeme@localhost:5432/cogninexus?sslmode=disable\""
echo "  4. Deploy services: make deploy"
echo ""
echo "🎉 Happy coding!"
