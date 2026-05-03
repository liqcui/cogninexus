#!/bin/bash
# Consul Installation Script for CogniNexus
# Supports multiple installation methods

set -e

echo "🔧 Consul Installation Script"
echo "=============================="
echo ""

# Detect OS and architecture
OS="$(uname -s)"
ARCH="$(uname -m)"
CONSUL_VERSION="1.17.0"

echo "📋 System Information:"
echo "   OS: $OS"
echo "   Architecture: $ARCH"
echo ""

# Function to install via Homebrew (macOS)
install_homebrew() {
    echo "📦 Installing Consul via Homebrew..."

    if ! command -v brew &> /dev/null; then
        echo "❌ Homebrew not installed. Please install it first:"
        echo "   /bin/bash -c \"\$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)\""
        return 1
    fi

    brew install consul

    echo "✅ Consul installed via Homebrew"
    consul version
    return 0
}

# Function to download binary
install_binary() {
    echo "📥 Downloading Consul binary..."

    # Determine download URL based on OS and architecture
    case "$OS" in
        Darwin)
            if [ "$ARCH" = "arm64" ]; then
                URL="https://releases.hashicorp.com/consul/${CONSUL_VERSION}/consul_${CONSUL_VERSION}_darwin_arm64.zip"
            else
                URL="https://releases.hashicorp.com/consul/${CONSUL_VERSION}/consul_${CONSUL_VERSION}_darwin_amd64.zip"
            fi
            ;;
        Linux)
            if [ "$ARCH" = "aarch64" ] || [ "$ARCH" = "arm64" ]; then
                URL="https://releases.hashicorp.com/consul/${CONSUL_VERSION}/consul_${CONSUL_VERSION}_linux_arm64.zip"
            else
                URL="https://releases.hashicorp.com/consul/${CONSUL_VERSION}/consul_${CONSUL_VERSION}_linux_amd64.zip"
            fi
            ;;
        *)
            echo "❌ Unsupported OS: $OS"
            return 1
            ;;
    esac

    echo "   URL: $URL"

    # Download
    TEMP_DIR=$(mktemp -d)
    cd "$TEMP_DIR"

    echo "   Downloading..."
    if command -v wget &> /dev/null; then
        wget -q "$URL" -O consul.zip
    elif command -v curl &> /dev/null; then
        curl -sL "$URL" -o consul.zip
    else
        echo "❌ Neither wget nor curl is available"
        return 1
    fi

    # Extract
    echo "   Extracting..."
    unzip -q consul.zip

    # Install
    echo "   Installing to /usr/local/bin/..."
    sudo mv consul /usr/local/bin/
    sudo chmod +x /usr/local/bin/consul

    # Cleanup
    cd -
    rm -rf "$TEMP_DIR"

    echo "✅ Consul binary installed"
    consul version
    return 0
}

# Function to setup Podman container
install_podman() {
    echo "🐳 Setting up Consul with Podman..."

    if ! command -v podman &> /dev/null; then
        echo "❌ Podman not installed"
        return 1
    fi

    echo "📥 Pulling Consul image..."
    echo "   Trying Docker Hub..."

    # Try Docker Hub first
    if podman pull docker.io/library/consul:${CONSUL_VERSION} 2>/dev/null; then
        IMAGE="docker.io/library/consul:${CONSUL_VERSION}"
        echo "   ✅ Pulled from Docker Hub"
    else
        echo "   ⚠️  Docker Hub failed, trying mirror..."

        # Try mirror
        if podman pull docker.m.daocloud.io/library/consul:${CONSUL_VERSION} 2>/dev/null; then
            IMAGE="docker.m.daocloud.io/library/consul:${CONSUL_VERSION}"
            echo "   ✅ Pulled from DaoCloud mirror"
        else
            echo "   ❌ All sources failed"
            return 1
        fi
    fi

    # Create container
    echo "   Starting Consul container..."

    # Stop existing container if any
    podman stop consul 2>/dev/null || true
    podman rm consul 2>/dev/null || true

    podman run -d \
        --name=consul \
        -p 8500:8500 \
        -p 8600:8600/udp \
        -e CONSUL_BIND_INTERFACE=eth0 \
        "$IMAGE" \
        agent -dev -ui -client=0.0.0.0

    # Wait for Consul to start
    echo "   Waiting for Consul to start..."
    for i in {1..30}; do
        if curl -s http://localhost:8500/v1/status/leader > /dev/null 2>&1; then
            echo "   ✅ Consul is ready!"
            break
        fi
        if [ $i -eq 30 ]; then
            echo "   ❌ Consul failed to start"
            return 1
        fi
        sleep 1
    done

    echo "✅ Consul container running"
    echo "   UI: http://localhost:8500/ui"
    return 0
}

# Function to setup Docker container
install_docker() {
    echo "🐳 Setting up Consul with Docker..."

    if ! command -v docker &> /dev/null; then
        echo "❌ Docker not installed"
        return 1
    fi

    echo "📥 Pulling Consul image..."
    docker pull consul:${CONSUL_VERSION}

    # Stop existing container if any
    docker stop consul 2>/dev/null || true
    docker rm consul 2>/dev/null || true

    echo "   Starting Consul container..."
    docker run -d \
        --name=consul \
        -p 8500:8500 \
        -p 8600:8600/udp \
        -e CONSUL_BIND_INTERFACE=eth0 \
        consul:${CONSUL_VERSION} \
        agent -dev -ui -client=0.0.0.0

    # Wait for Consul to start
    echo "   Waiting for Consul to start..."
    for i in {1..30}; do
        if curl -s http://localhost:8500/v1/status/leader > /dev/null 2>&1; then
            echo "   ✅ Consul is ready!"
            break
        fi
        if [ $i -eq 30 ]; then
            echo "   ❌ Consul failed to start"
            return 1
        fi
        sleep 1
    done

    echo "✅ Consul container running"
    echo "   UI: http://localhost:8500/ui"
    return 0
}

# Main menu
show_menu() {
    echo "Please select installation method:"
    echo ""
    echo "1) Homebrew (macOS - Recommended)"
    echo "2) Download Binary"
    echo "3) Podman Container"
    echo "4) Docker Container"
    echo "5) Exit"
    echo ""
}

# Main logic
if [ $# -eq 1 ]; then
    # Command line argument provided
    METHOD=$1
else
    # Interactive menu
    show_menu
    read -p "Enter choice [1-5]: " METHOD
fi

case $METHOD in
    1|homebrew|brew)
        install_homebrew
        ;;
    2|binary|download)
        install_binary
        ;;
    3|podman)
        install_podman
        ;;
    4|docker)
        install_docker
        ;;
    5|exit)
        echo "👋 Exiting..."
        exit 0
        ;;
    *)
        echo "❌ Invalid choice"
        exit 1
        ;;
esac

# Verify installation
echo ""
echo "🔍 Verifying installation..."

if command -v consul &> /dev/null; then
    echo "✅ Consul binary is available"
    consul version
    echo ""
    echo "📖 Quick start:"
    echo "   consul agent -dev"
elif podman ps 2>/dev/null | grep -q consul; then
    echo "✅ Consul container is running"
    echo ""
    echo "📊 Consul UI: http://localhost:8500/ui"
    echo ""
    echo "🛑 Stop Consul:"
    echo "   podman stop consul"
elif docker ps 2>/dev/null | grep -q consul; then
    echo "✅ Consul container is running"
    echo ""
    echo "📊 Consul UI: http://localhost:8500/ui"
    echo ""
    echo "🛑 Stop Consul:"
    echo "   docker stop consul"
else
    echo "⚠️  Could not verify Consul installation"
fi

echo ""
echo "✅ Installation complete!"
