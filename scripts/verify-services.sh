#!/bin/bash

echo "=== CogniNexus Service Status ==="
echo ""

echo "1. Frontend (Port 3000):"
curl -s http://localhost:3000 > /dev/null && echo "   ✅ Running" || echo "   ❌ Not running"

echo ""
echo "2. Dashboard Service (Port 8080):"
health=$(curl -s http://localhost:8080/health)
if [ -n "$health" ]; then
    echo "   ✅ Running"
    echo "   $health"
else
    echo "   ❌ Not running"
fi

echo ""
echo "3. Workflow Service (Port 8081):"
health=$(curl -s http://localhost:8081/health)
if [ -n "$health" ]; then
    echo "   ✅ Running"
    echo "   $health"
else
    echo "   ❌ Not running"
fi

echo ""
echo "4. PostgreSQL (Port 5432):"
psql -h localhost -U postgres -d workflow_db -c "SELECT 1" > /dev/null 2>&1 && echo "   ✅ Connected" || echo "   ❌ Not connected"

echo ""
echo "5. API Test - Wizard Config (via Dashboard):"
template_name=$(curl -s http://localhost:8080/api/v1/workflow/wizard/pytorch-training/config 2>/dev/null | jq -r '.template_name' 2>/dev/null)
if [ "$template_name" = "pytorch-training" ]; then
    echo "   ✅ Working (template: $template_name)"
else
    echo "   ❌ Failed"
fi

echo ""
echo "6. API Test - Dashboard Stats:"
running_jobs=$(curl -s http://localhost:8080/api/dashboard/stats 2>/dev/null | jq -r '.running_jobs' 2>/dev/null)
if [ -n "$running_jobs" ]; then
    echo "   ✅ Working (running jobs: $running_jobs)"
else
    echo "   ❌ Failed"
fi

echo ""
echo "7. Port Check:"
echo "   Port 3000: $(lsof -i:3000 -sTCP:LISTEN -t | wc -l | xargs) process(es)"
echo "   Port 8080: $(lsof -i:8080 -sTCP:LISTEN -t | wc -l | xargs) process(es)"
echo "   Port 8081: $(lsof -i:8081 -sTCP:LISTEN -t | wc -l | xargs) process(es)"
