#!/bin/bash

# CogniNexus Docker Image Build Script
# Builds all service Docker images

set -e

echo "========================================="
echo "CogniNexus Docker Image Builder"
echo "========================================="
echo ""

# Configuration
REGISTRY="${DOCKER_REGISTRY:-docker.io}"
ORGANIZATION="${DOCKER_ORG:-cogninexus}"
VERSION="${VERSION:-1.0.0}"
LATEST="${PUSH_LATEST:-true}"

# Navigate to project root
cd "$(dirname "$0")/.."

echo "📁 Working directory: $(pwd)"
echo "🏷️  Registry: $REGISTRY"
echo "🏢 Organization: $ORGANIZATION"
echo "📌 Version: $VERSION"
echo ""

# Backend services
SERVICES=(
    "auth-service:8080"
    "gpu-resource-service:8081"
    "job-manager-service:8082"
    "scheduler-service:8083"
    "workflow-service:8084"
    "monitor-service:8085"
    "billing-service:8086"
    "image-service:8087"
    "audit-service:8088"
    "ai-gateway-service:8089"
    "tenant-service:8090"
)

# Build backend services
echo "🔨 Building backend services..."
echo ""

for service_config in "${SERVICES[@]}"; do
    IFS=':' read -r service port <<< "$service_config"

    echo "Building $service..."

    IMAGE_NAME="$REGISTRY/$ORGANIZATION/$service"

    docker build \
        --build-arg SERVICE_NAME="$service" \
        --build-arg SERVICE_PORT="$port" \
        -t "$IMAGE_NAME:$VERSION" \
        -t "$IMAGE_NAME:latest" \
        -f Dockerfile \
        .

    echo "  ✅ Built: $IMAGE_NAME:$VERSION"
    echo ""
done

# Build frontend
echo "🔨 Building frontend..."
echo ""

FRONTEND_IMAGE="$REGISTRY/$ORGANIZATION/frontend"

docker build \
    -t "$FRONTEND_IMAGE:$VERSION" \
    -t "$FRONTEND_IMAGE:latest" \
    -f web/Dockerfile \
    web/

echo "  ✅ Built: $FRONTEND_IMAGE:$VERSION"
echo ""

# Summary
echo "========================================="
echo "Build Summary"
echo "========================================="
echo ""
echo "✅ Backend services: ${#SERVICES[@]}"
echo "✅ Frontend: 1"
echo "✅ Total images: $((${#SERVICES[@]} + 1))"
echo ""

# List all images
echo "📦 Built images:"
docker images | grep "$ORGANIZATION" | grep -E "$VERSION|latest"
echo ""

# Push images (if requested)
if [ "$PUSH_IMAGES" = "true" ]; then
    echo "========================================="
    echo "Pushing Images to Registry"
    echo "========================================="
    echo ""

    for service_config in "${SERVICES[@]}"; do
        IFS=':' read -r service port <<< "$service_config"
        IMAGE_NAME="$REGISTRY/$ORGANIZATION/$service"

        echo "Pushing $service..."
        docker push "$IMAGE_NAME:$VERSION"

        if [ "$LATEST" = "true" ]; then
            docker push "$IMAGE_NAME:latest"
        fi

        echo "  ✅ Pushed: $IMAGE_NAME:$VERSION"
    done

    # Push frontend
    echo "Pushing frontend..."
    docker push "$FRONTEND_IMAGE:$VERSION"

    if [ "$LATEST" = "true" ]; then
        docker push "$FRONTEND_IMAGE:latest"
    fi

    echo "  ✅ Pushed: $FRONTEND_IMAGE:$VERSION"
    echo ""

    echo "✅ All images pushed successfully!"
else
    echo "ℹ️  Images built locally. To push to registry, run:"
    echo "   PUSH_IMAGES=true ./scripts/build-docker-images.sh"
fi

echo ""
echo "🎉 Build complete!"
