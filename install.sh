#!/bin/bash

# AgentPipe Installation Script
# This script downloads and installs the latest release of AgentPipe

set -e

REPO="kevinelliott/agentpipe"
INSTALL_DIR="/usr/local/bin"
BINARY_NAME="agentpipe"

# Detect OS and architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case "$ARCH" in
    x86_64)
        ARCH="amd64"
        ;;
    aarch64|arm64)
        ARCH="arm64"
        ;;
    *)
        echo "Unsupported architecture: $ARCH"
        exit 1
        ;;
esac

echo "🚀 Installing AgentPipe..."
echo "   OS: $OS"
echo "   Architecture: $ARCH"
echo ""

# Get latest release URL
LATEST_RELEASE=$(curl -s "https://api.github.com/repos/$REPO/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')

if [ -z "$LATEST_RELEASE" ]; then
    echo "❌ Could not determine latest release. Installing from source..."
    
    # Check if Go is installed
    if ! command -v go &> /dev/null; then
        echo "❌ Go is not installed. Please install Go first."
        echo "   Visit: https://golang.org/doc/install"
        exit 1
    fi
    
    # Install from source
    echo "📦 Installing from source..."
    go install github.com/${REPO}@latest
    
    echo "✅ AgentPipe installed successfully!"
    echo "   Run 'agentpipe doctor' to check available agents"
    exit 0
fi

# Release archives and their executables share the same platform suffix.
ASSET_NAME="${BINARY_NAME}_${OS}_${ARCH}"
DOWNLOAD_URL="https://github.com/$REPO/releases/download/$LATEST_RELEASE/$ASSET_NAME.tar.gz"
WORK_DIR=$(mktemp -d "${TMPDIR:-/tmp}/agentpipe-install.XXXXXX")
trap 'rm -rf -- "$WORK_DIR"' EXIT
ARCHIVE="$WORK_DIR/$ASSET_NAME.tar.gz"
BINARY="$WORK_DIR/$BINARY_NAME"

echo "📦 Downloading AgentPipe $LATEST_RELEASE..."
curl -fL -o "$ARCHIVE" "$DOWNLOAD_URL" 2>/dev/null || {
    echo "❌ Download failed. Installing from source instead..."
    go install github.com/${REPO}@latest
    echo "✅ AgentPipe installed successfully!"
    exit 0
}

# Extract only the expected executable. Also accept archives using the plain
# name, but never select another file from the archive.
extract_binary() {
    tar -xOzf "$ARCHIVE" "$1" > "$BINARY" 2>/dev/null && [ -s "$BINARY" ]
}
if ! extract_binary "$ASSET_NAME" && ! extract_binary "$BINARY_NAME"; then
    echo "❌ No AgentPipe executable found in the $ASSET_NAME release archive." >&2
    exit 1
fi

echo "📦 Installing to $INSTALL_DIR..."
sudo install -m 0755 "$BINARY" "$INSTALL_DIR/$BINARY_NAME"

echo "✅ AgentPipe installed successfully!"
echo "   Run 'agentpipe doctor' to check available agents"