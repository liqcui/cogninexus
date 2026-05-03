#!/bin/bash
# Demo script for Consul Service Registry Integration
# This demonstrates the registry functionality without requiring Consul

set -e

echo "🎬 CogniNexus Service Registry Demo"
echo "="
echo ""

# Check if the test binary exists
if [ ! -f /tmp/test-registry ]; then
    echo "📦 Building test program..."
    go build -o /tmp/test-registry examples/consul-registry/test_without_consul.go
    echo "✅ Build complete"
    echo ""
fi

# Start the test service in background
echo "🚀 Starting test service..."
/tmp/test-registry > /tmp/demo-registry.log 2>&1 &
TEST_PID=$!
echo "   Service PID: $TEST_PID"
echo ""

# Wait for service to start
echo "⏳ Waiting for service to be ready..."
for i in {1..10}; do
    if curl -s http://localhost:8090/health > /dev/null 2>&1; then
        echo "✅ Service is ready!"
        break
    fi
    if [ $i -eq 10 ]; then
        echo "❌ Service failed to start"
        kill $TEST_PID 2>/dev/null || true
        exit 1
    fi
    sleep 0.5
done
echo ""

# Demo 1: Health Check
echo "📋 Demo 1: Health Check"
echo "   Command: curl http://localhost:8090/health"
curl -s http://localhost:8090/health | jq .
echo ""

# Demo 2: Service Info
echo "📋 Demo 2: Service Information"
echo "   Command: curl http://localhost:8090/info"
curl -s http://localhost:8090/info | jq .
echo ""

# Demo 3: List All Services
echo "📋 Demo 3: List All Services"
echo "   Command: curl http://localhost:8090/services"
curl -s http://localhost:8090/services | jq .
echo ""

# Demo 4: Discover Specific Services
echo "📋 Demo 4: Service Discovery"
echo ""
for service in workflow-service auth-service gpu-service; do
    echo "   Discovering $service..."
    echo "   Command: curl http://localhost:8090/discover/$service"
    curl -s http://localhost:8090/discover/$service | jq .
    echo ""
done

# Demo 5: Test Non-existent Service
echo "📋 Demo 5: Non-existent Service (Error Handling)"
echo "   Command: curl http://localhost:8090/discover/non-existent"
curl -s http://localhost:8090/discover/non-existent | jq .
echo ""

# Print summary
echo "="
echo "✅ Demo Complete!"
echo ""
echo "📊 Summary:"
echo "   • Tested 5 API endpoints"
echo "   • Discovered 3 services"
echo "   • Verified error handling"
echo ""
echo "💡 The service is still running on http://localhost:8090"
echo ""
echo "🔍 Try these commands yourself:"
echo "   curl http://localhost:8090/health"
echo "   curl http://localhost:8090/services"
echo "   curl http://localhost:8090/discover/workflow-service"
echo ""
echo "📖 View detailed logs:"
echo "   tail -f /tmp/demo-registry.log"
echo ""
echo "🛑 Stop the service:"
echo "   kill $TEST_PID"
echo ""

# Keep track of PID for cleanup
echo $TEST_PID > /tmp/demo-registry.pid
echo "💾 Service PID saved to /tmp/demo-registry.pid"
echo ""
