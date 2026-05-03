#!/bin/bash

# Database configuration
export COGNINEXUS_DB_HOST="localhost"
export COGNINEXUS_DB_PORT="5432"
export COGNINEXUS_DB_USER="postgres"
export COGNINEXUS_DB_PASSWORD="postgres123"
export COGNINEXUS_DB_NAME="cogninexus"
export COGNINEXUS_DB_SSL_MODE="disable"

# Auth configuration
export COGNINEXUS_AUTH_JWT_SECRET="dev-secret-key-change-in-production"

# LLM configuration
export COGNINEXUS_LLM_PROVIDER="local"
export COGNINEXUS_LLM_MODEL="granite3.3:2b"
export COGNINEXUS_LLM_BASE_URL="http://localhost:11434"

# Development mode
export COGNINEXUS_DEVELOPMENT_MODE="true"

# Workflow Service port
export COGNINEXUS_WORKFLOW_PORT="8080"

echo "Starting Workflow Service with timeout fix..."
echo "Database: $COGNINEXUS_DB_HOST:$COGNINEXUS_DB_PORT/$COGNINEXUS_DB_NAME"
echo "LLM: $COGNINEXUS_LLM_PROVIDER ($COGNINEXUS_LLM_MODEL)"
echo ""

./bin/workflow-service
