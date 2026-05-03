#!/bin/bash

echo "==================================="
echo "  CogniNexus Workflow Wizard"
echo "  工作流创建向导启动脚本"
echo "==================================="
echo

# Check if workflow service binary exists
if [ ! -f "bin/workflow-service" ]; then
    echo "📦 Building workflow service..."
    go build -o bin/workflow-service ./cmd/workflow-service/
    if [ $? -ne 0 ]; then
        echo "❌ Build failed. Please check errors above."
        exit 1
    fi
    echo "✅ Build successful"
    echo
fi

# Set environment variables
export COGNINEXUS_DEVELOPMENT_MODE=true
export COGNINEXUS_ARGO_NAMESPACE=argo
export COGNINEXUS_RESULT_STORAGE_PATH=/tmp/cogninexus-results

echo "🚀 Starting Workflow Service..."
echo "   API will be available at: http://localhost:8080"
echo "   Development Mode: Enabled"
echo "   Argo Namespace: argo"
echo

# Start in background
./bin/workflow-service &
WORKFLOW_PID=$!

echo "   Process ID: $WORKFLOW_PID"
echo

# Wait for service to start
echo "⏳ Waiting for service to be ready..."
sleep 3

# Test if service is running
if curl -s http://localhost:8080/health > /dev/null 2>&1; then
    echo "✅ Workflow Service is running!"
    echo
    echo "📋 Quick Links:"
    echo "   - Health Check: http://localhost:8080/health"
    echo "   - Template Catalog: http://localhost:8080/api/v1/workflow/catalog"
    echo "   - Categories: http://localhost:8080/api/v1/workflow/categories"
    echo
    echo "🌐 Frontend:"
    echo "   To start the frontend, run in another terminal:"
    echo "   cd web && npm run dev"
    echo
    echo "   Then visit: http://localhost:3000/dashboard/workflows"
    echo "   Click on '创建向导' (Wizard Create) tab"
    echo
    echo "💡 To stop the service:"
    echo "   kill $WORKFLOW_PID"
    echo
    echo "Press Ctrl+C to stop this script and view logs..."
    echo
    
    # Follow logs
    tail -f /dev/null
else
    echo "❌ Service failed to start"
    echo "   Check logs for errors"
    kill $WORKFLOW_PID 2>/dev/null
    exit 1
fi
