# Multi-stage Dockerfile for CogniNexus Services
# This is a generic Dockerfile that can build any service by passing --build-arg SERVICE_NAME=<service>

# Stage 1: Build the Go binary
FROM golang:1.22-alpine AS builder

# Build argument for service name
ARG SERVICE_NAME

# Install build dependencies
RUN apk add --no-cache git make ca-certificates tzdata

# Set working directory
WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o service-binary \
    ./cmd/${SERVICE_NAME}

# Stage 2: Create minimal runtime image
FROM alpine:3.19

# Build argument for service name
ARG SERVICE_NAME
ARG SERVICE_PORT=8080

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata curl

# Create non-root user
RUN addgroup -g 1000 cogninexus && \
    adduser -D -u 1000 -G cogninexus cogninexus

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/service-binary ./service

# Create configs directory
RUN mkdir -p /app/configs && chown -R cogninexus:cogninexus /app

# Switch to non-root user
USER cogninexus

# Expose port
EXPOSE ${SERVICE_PORT}

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:${SERVICE_PORT}/health || exit 1

# Run the binary
ENTRYPOINT ["/app/service"]
