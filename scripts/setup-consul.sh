#!/bin/bash
# Setup Consul for CogniNexus Service Registry
# Usage: ./scripts/setup-consul.sh

set -e

echo "🚀 Setting up Consul for CogniNexus..."
echo ""

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first."
    echo "   Visit: https://docs.docker.com/get-docker/"
    exit 1
fi

echo "✅ Docker is installed"

# Check if Consul is already running
if docker ps | grep -q consul; then
    echo "⚠️  Consul is already running"
    read -p "Do you want to restart it? (y/n) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        echo "🔄 Stopping existing Consul container..."
        docker stop consul 2>/dev/null || true
        docker rm consul 2>/dev/null || true
    else
        echo "✅ Using existing Consul instance"
        echo ""
        echo "📊 Consul UI: http://localhost:8500/ui"
        exit 0
    fi
fi

# Start Consul in development mode
echo "🐳 Starting Consul container..."
docker run -d \
    --name=consul \
    -p 8500:8500 \
    -p 8600:8600/udp \
    -e CONSUL_BIND_INTERFACE=eth0 \
    consul:latest agent -dev -ui -client=0.0.0.0

# Wait for Consul to be ready
echo "⏳ Waiting for Consul to be ready..."
for i in {1..30}; do
    if curl -s http://localhost:8500/v1/status/leader > /dev/null 2>&1; then
        echo "✅ Consul is ready!"
        break
    fi
    if [ $i -eq 30 ]; then
        echo "❌ Consul failed to start within 30 seconds"
        docker logs consul
        exit 1
    fi
    sleep 1
done

# Verify Consul is running
echo ""
echo "🔍 Verifying Consul..."
LEADER=$(curl -s http://localhost:8500/v1/status/leader)
echo "   Leader: $LEADER"

# Print information
echo ""
echo "✅ Consul setup complete!"
echo ""
echo "📊 Access Consul UI:"
echo "   http://localhost:8500/ui"
echo ""
echo "🔧 Consul API:"
echo "   http://localhost:8500"
echo ""
echo "📝 Test Consul:"
echo "   curl http://localhost:8500/v1/status/leader"
echo "   curl http://localhost:8500/v1/catalog/services"
echo ""
echo "🛑 Stop Consul:"
echo "   docker stop consul"
echo ""
echo "🗑️  Remove Consul:"
echo "   docker rm consul"
echo ""
echo "📖 Next steps:"
echo "   1. Update configs/config.yaml:"
echo "      consul:"
echo "        enabled: true"
echo "        address: localhost:8500"
echo "        registry_mode: hybrid"
echo ""
echo "   2. Run example service:"
echo "      go run examples/consul-registry/main.go"
echo ""
echo "   3. View registered services in Consul UI"
echo ""
