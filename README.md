# CogniNexus - Enterprise GPU Computing Infrastructure Platform

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go)](https://golang.org)
[![Kubernetes](https://img.shields.io/badge/Kubernetes-1.28+-326CE5?logo=kubernetes)](https://kubernetes.io)

## Overview

CogniNexus is an enterprise-grade GPU computing infrastructure platform built on Kubernetes, providing comprehensive GPU resource management, scheduling, monitoring, and AI-powered intelligent capabilities.

## Features

- 🎯 **Professional UI** - Intuitive visual interface with low learning curve
- ⚙️ **Centralized Configuration** - Unified configuration management via Consul
- 🔧 **Microservices Architecture** - Modular design with automatic service discovery
- 🎮 **GPU Resource Management** - Automatic discovery, pooling, and allocation
- 👥 **Multi-Tenancy** - Complete tenant isolation and quota management
- 📊 **Workflow Engine** - Integrated Argo Workflows for ML pipelines
- 📈 **Real-time Monitoring** - Comprehensive metrics and intelligent analysis
- 💰 **Billing System** - Usage-based cost tracking and reporting
- 🤖 **AI-Powered** - LLM gateway for intelligent recommendations

## Architecture

### Technology Stack

**Backend:**
- Go 1.22+ (Core services)
- Python 3.11+ (AI/ML analysis)
- Gin (HTTP) + gRPC (Internal communication)
- Go-Micro / Kratos (Microservices framework)

**Frontend:**
- React 18 + TypeScript
- Ant Design Pro
- Redux Toolkit
- ECharts + React Flow

**Infrastructure:**
- Kubernetes 1.28+
- PostgreSQL 15+ (Citus for sharding)
- VictoriaMetrics (Time-series metrics)
- Redis 7+ Cluster
- NATS JetStream / Kafka
- Consul (Service discovery & config)
- Argo Workflows

## Quick Start

### Prerequisites

- Kubernetes cluster (1.28+)
- NVIDIA GPU nodes with drivers installed
- kubectl configured
- Helm 3+

### Installation

```bash
# Clone repository
git clone https://github.com/liqcui/CogniNexus.git
cd CogniNexus

# Install dependencies
make install-deps

# Deploy infrastructure
make deploy-infra

# Deploy CogniNexus services
make deploy

# Access the dashboard
kubectl port-forward svc/gpukubeai-web 8080:80
```

Visit http://localhost:8080

## Implementation Status

**Current Phase**: ✅ Phase 6 - Service Integration Complete

**Completed Phases:**
- ✅ Phase 1: Foundation Framework
- ✅ Phase 2: Authentication Service
- ✅ Phase 3: GPU Resource Management
- ✅ Phase 4: Job Manager Service
- ✅ Phase 5: Scheduler Service
- ✅ Phase 6: Service Integration & E2E Testing

**Progress**: 4 core services implemented with real HTTP integration

See [IMPLEMENTATION_PROGRESS.md](IMPLEMENTATION_PROGRESS.md) for detailed status.

## Documentation

- [Architecture Design](docs/architecture/README.md)
- [Implementation Progress](IMPLEMENTATION_PROGRESS.md)
- [Integration Guide](INTEGRATION_GUIDE.md)
- [Phase Completion Docs](PHASE6_INTEGRATION_COMPLETE.md)
- [Quick Reference](QUICK_REFERENCE.md)

## Project Structure

```
CogniNexus/
├── cmd/              # Service entry points
├── internal/         # Private application code
├── pkg/              # Public libraries
├── api/              # API definitions (gRPC/OpenAPI)
├── web/              # Frontend application
├── deployments/      # Kubernetes manifests
├── scripts/          # Utility scripts
├── configs/          # Configuration files
├── migrations/       # Database migrations
└── docs/             # Documentation
```

## License

Apache License 2.0 - see [LICENSE](LICENSE) for details

## Contributing

Contributions are welcome! Please read our [Contributing Guide](CONTRIBUTING.md) first.

## Support

- 📧 Email: support@gpukubeai.io
- 💬 Discussions: [GitHub Discussions](https://github.com/liqcui/CogniNexus/discussions)
- 🐛 Issues: [GitHub Issues](https://github.com/liqcui/CogniNexus/issues)
# cogninexus
