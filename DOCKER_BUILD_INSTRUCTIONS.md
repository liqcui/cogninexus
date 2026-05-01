# Docker Build Instructions - CogniNexus

**Date**: 2026-05-01
**Status**: Ready to Build (Docker Required)

---

## Current Status

✅ **Build Script Ready**: `scripts/build-docker-images.sh` (executable)
✅ **Dockerfiles Ready**: `Dockerfile` (backend) + `web/Dockerfile` (frontend)
✅ **Source Code Ready**: All 11 services built and verified
⚠️ **Docker Not Installed**: Need to install Docker to build images

---

## Quick Start (Once Docker is Installed)

```bash
cd /Users/liqcui/goproject/github.com/liqcui/cogninexus

# Build all images (local only)
./scripts/build-docker-images.sh

# Build and push to Docker Hub
PUSH_IMAGES=true \
DOCKER_REGISTRY=docker.io \
DOCKER_ORG=cogninexus \
VERSION=1.0.0 \
./scripts/build-docker-images.sh
```

---

## Step 1: Install Docker

### Option A: Docker Desktop (Recommended for macOS)

1. **Download Docker Desktop**
   - Visit: https://www.docker.com/products/docker-desktop
   - Click "Download for Mac"
   - Choose your chip: Apple Silicon (M1/M2/M3) or Intel

2. **Install**
   ```bash
   # Open the downloaded .dmg file
   # Drag Docker to Applications folder
   # Launch Docker from Applications
   ```

3. **Verify Installation**
   ```bash
   docker --version
   # Should output: Docker version 24.x.x

   docker info
   # Should show Docker system information
   ```

### Option B: Homebrew Installation

```bash
# Install Docker Desktop via Homebrew
brew install --cask docker

# Start Docker Desktop
open -a Docker

# Verify
docker --version
```

### Option C: Colima (Lightweight Alternative)

```bash
# Install Colima and Docker CLI
brew install colima docker

# Start Colima
colima start --cpu 4 --memory 8

# Verify
docker --version
docker ps
```

---

## Step 2: Build Docker Images

### Automated Build (All Services)

```bash
cd /Users/liqcui/goproject/github.com/liqcui/cogninexus

# Build all 12 images
./scripts/build-docker-images.sh
```

**Expected Output:**
```
=========================================
CogniNexus Docker Image Builder
=========================================

📁 Working directory: /Users/liqcui/goproject/github.com/liqcui/cogninexus
🏷️  Registry: docker.io
🏢 Organization: cogninexus
📌 Version: 1.0.0

🔨 Building backend services...

Building auth-service...
  ✅ Built: docker.io/cogninexus/auth-service:1.0.0

Building gpu-resource-service...
  ✅ Built: docker.io/cogninexus/gpu-resource-service:1.0.0

[... 9 more services ...]

🔨 Building frontend...
  ✅ Built: docker.io/cogninexus/frontend:1.0.0

=========================================
Build Summary
=========================================

✅ Backend services: 11
✅ Frontend: 1
✅ Total images: 12

📦 Built images:
cogninexus/auth-service              1.0.0    xxxxx   2 minutes ago   20MB
cogninexus/gpu-resource-service      1.0.0    xxxxx   3 minutes ago   25MB
[...]
```

### Manual Build (Individual Services)

**Backend Service:**
```bash
# Build a specific backend service
docker build \
  --build-arg SERVICE_NAME=auth-service \
  --build-arg SERVICE_PORT=8080 \
  -t cogninexus/auth-service:1.0.0 \
  -f Dockerfile \
  .

# Verify
docker images | grep cogninexus/auth-service
```

**Frontend:**
```bash
# Build frontend
docker build \
  -t cogninexus/frontend:1.0.0 \
  -f web/Dockerfile \
  web/

# Verify
docker images | grep cogninexus/frontend
```

---

## Step 3: Test Images Locally

### Test with Docker Compose

```bash
# Start all services
docker-compose up -d

# Check running containers
docker-compose ps

# View logs
docker-compose logs -f

# Test frontend
curl http://localhost:3000

# Test auth service
curl http://localhost:8080/health

# Stop services
docker-compose down
```

### Test Individual Service

```bash
# Run auth service
docker run -d \
  --name test-auth \
  -p 8080:8080 \
  -e DATABASE_URL="postgresql://user:pass@host:5432/db" \
  -e REDIS_URL="redis://:pass@host:6379/0" \
  -e JWT_SECRET="test-secret" \
  cogninexus/auth-service:1.0.0

# Test health endpoint
curl http://localhost:8080/health

# View logs
docker logs test-auth

# Stop and remove
docker stop test-auth
docker rm test-auth
```

---

## Step 4: Push Images to Registry

### Docker Hub

```bash
# Login to Docker Hub
docker login

# Push all images
PUSH_IMAGES=true ./scripts/build-docker-images.sh

# Or manually push
docker push cogninexus/auth-service:1.0.0
docker push cogninexus/gpu-resource-service:1.0.0
# ... etc
```

### Private Registry

```bash
# Login to private registry
docker login registry.example.com

# Build with custom registry
DOCKER_REGISTRY=registry.example.com \
DOCKER_ORG=cogninexus \
./scripts/build-docker-images.sh

# Push
PUSH_IMAGES=true \
DOCKER_REGISTRY=registry.example.com \
./scripts/build-docker-images.sh
```

---

## Build Configuration

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| DOCKER_REGISTRY | docker.io | Container registry |
| DOCKER_ORG | cogninexus | Organization/namespace |
| VERSION | 1.0.0 | Image version tag |
| PUSH_IMAGES | false | Auto-push to registry |
| PUSH_LATEST | true | Also tag as 'latest' |

### Example: Custom Build

```bash
# Build for staging with custom registry
DOCKER_REGISTRY=gcr.io \
DOCKER_ORG=my-project-123 \
VERSION=1.0.0-staging \
PUSH_IMAGES=false \
./scripts/build-docker-images.sh
```

---

## Image Details

### Backend Services (11 images)

| Service | Port | Base Image | Final Size* |
|---------|------|------------|------------|
| auth-service | 8080 | alpine:3.19 | ~20MB |
| gpu-resource-service | 8081 | alpine:3.19 | ~25MB |
| job-manager-service | 8082 | alpine:3.19 | ~25MB |
| scheduler-service | 8083 | alpine:3.19 | ~20MB |
| workflow-service | 8084 | alpine:3.19 | ~25MB |
| monitor-service | 8085 | alpine:3.19 | ~20MB |
| billing-service | 8086 | alpine:3.19 | ~20MB |
| image-service | 8087 | alpine:3.19 | ~20MB |
| audit-service | 8088 | alpine:3.19 | ~20MB |
| ai-gateway-service | 8089 | alpine:3.19 | ~20MB |
| tenant-service | 8090 | alpine:3.19 | ~20MB |

*Estimated compressed size

### Frontend (1 image)

| Service | Port | Base Image | Final Size* |
|---------|------|------------|------------|
| frontend | 3000 | node:18-alpine | ~120MB |

*Next.js standalone mode

---

## Build Optimization

### Multi-stage Build Benefits

✅ **Small Image Size**: Only runtime dependencies included
✅ **Security**: No build tools in final image
✅ **Fast**: Build cache reused between builds
✅ **Clean**: No source code in final image

### Build Cache

```bash
# Clean build (no cache)
docker build --no-cache \
  --build-arg SERVICE_NAME=auth-service \
  -t cogninexus/auth-service:1.0.0 \
  -f Dockerfile .

# Use BuildKit for better caching
DOCKER_BUILDKIT=1 docker build \
  --build-arg SERVICE_NAME=auth-service \
  -t cogninexus/auth-service:1.0.0 \
  -f Dockerfile .
```

---

## Troubleshooting

### Issue: Docker daemon not running

```bash
# Check if Docker is running
docker info

# Start Docker Desktop
open -a Docker

# Or start Colima
colima start
```

### Issue: Permission denied

```bash
# Add user to docker group (Linux)
sudo usermod -aG docker $USER
newgrp docker

# Or use sudo
sudo docker build ...
```

### Issue: Build fails - out of disk space

```bash
# Clean up old images
docker system prune -a

# Remove unused volumes
docker volume prune

# Check disk usage
docker system df
```

### Issue: Build is slow

```bash
# Enable BuildKit
export DOCKER_BUILDKIT=1

# Use build cache
docker build --cache-from cogninexus/auth-service:latest ...

# Increase Docker resources
# Docker Desktop → Preferences → Resources
# Increase CPUs and Memory
```

### Issue: Cannot pull base image

```bash
# Check network connectivity
ping registry-1.docker.io

# Use mirror (China)
docker pull registry.cn-hangzhou.aliyuncs.com/google_containers/...

# Configure Docker daemon with mirrors
# Edit ~/.docker/daemon.json
{
  "registry-mirrors": ["https://mirror.gcr.io"]
}
```

---

## Alternative: Build in CI/CD

If you don't want to build locally, you can use GitHub Actions:

```bash
# Push code to GitHub
git add .
git commit -m "Ready for Docker build"
git push origin main

# GitHub Actions will:
# 1. Build all images
# 2. Run tests
# 3. Push to Docker Hub
# 4. Deploy to staging (if configured)
```

See `.github/workflows/ci.yml` for the automated pipeline.

---

## Next Steps

1. **Install Docker** (see Step 1)
2. **Build Images** (see Step 2)
3. **Test Locally** (see Step 3)
4. **Push to Registry** (see Step 4)
5. **Deploy to Kubernetes** (see DEPLOYMENT_GUIDE.md)

---

## Quick Reference

```bash
# Install Docker Desktop
brew install --cask docker

# Build all images
cd /Users/liqcui/goproject/github.com/liqcui/cogninexus
./scripts/build-docker-images.sh

# Test with Docker Compose
docker-compose up -d

# Push to registry
PUSH_IMAGES=true ./scripts/build-docker-images.sh

# Deploy to Kubernetes
helm install cogninexus ./deployments/helm/cogninexus
```

---

**Status**: ⏳ Waiting for Docker Installation
**Next**: Install Docker and run build script
**Time**: ~30 minutes (Docker install + build all images)

