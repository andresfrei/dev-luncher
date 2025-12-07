#!/bin/bash
# Dev Launcher - Installation Script for Linux/macOS
# https://github.com/andresfrei/dev-launcher

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Config
REPO="andresfrei/dev-launcher"
BINARY_NAME="dev"
INSTALL_DIR="/usr/local/bin"

echo -e "${CYAN}"
echo "    ██████╗ ███████╗██╗   ██╗    ██╗      █████╗ ██╗   ██╗███╗   ██╗ ██████╗██╗  ██╗███████╗██████╗ "
echo "    ██╔══██╗██╔════╝██║   ██║    ██║     ██╔══██╗██║   ██║████╗  ██║██╔════╝██║  ██║██╔════╝██╔══██╗"
echo "    ██║  ██║█████╗  ██║   ██║    ██║     ███████║██║   ██║██╔██╗ ██║██║     ███████║█████╗  ██████╔╝"
echo "    ██║  ██║██╔══╝  ╚██╗ ██╔╝    ██║     ██╔══██║██║   ██║██║╚██╗██║██║     ██╔══██║██╔══╝  ██╔══██╗"
echo "    ██████╔╝███████╗ ╚████╔╝     ███████╗██║  ██║╚██████╔╝██║ ╚████║╚██████╗██║  ██║███████╗██║  ██║"
echo "    ╚═════╝ ╚══════╝  ╚═══╝      ╚══════╝╚═╝  ╚═╝ ╚═════╝ ╚═╝  ╚═══╝ ╚═════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝"
echo ""
echo "    Bueno • Bonito • Barato"
echo -e "${NC}"
echo ""

# Detect OS and Architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case $ARCH in
    x86_64)
        ARCH="amd64"
        ;;
    aarch64|arm64)
        ARCH="arm64"
        ;;
    *)
        echo -e "${RED}Unsupported architecture: $ARCH${NC}"
        exit 1
        ;;
esac

case $OS in
    linux)
        PLATFORM="linux"
        ;;
    darwin)
        PLATFORM="darwin"
        ;;
    *)
        echo -e "${RED}Unsupported OS: $OS${NC}"
        exit 1
        ;;
esac

echo -e "${CYAN}Detected: ${PLATFORM}/${ARCH}${NC}"
echo ""

# Check for existing installation
if command -v dev &> /dev/null; then
    CURRENT_VERSION=$(dev version 2>/dev/null | grep -oP 'v[\d.]+' || echo "unknown")
    echo -e "${YELLOW}Dev Launcher is already installed (${CURRENT_VERSION})${NC}"
    read -p "Do you want to update? (y/n): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "Installation cancelled."
        exit 0
    fi
fi

# Get latest release
echo -e "${CYAN}Fetching latest release...${NC}"
LATEST_RELEASE=$(curl -s "https://api.github.com/repos/${REPO}/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')

if [ -z "$LATEST_RELEASE" ]; then
    echo -e "${RED}Could not fetch latest release. Please check your internet connection.${NC}"
    exit 1
fi

echo -e "${GREEN}Latest version: ${LATEST_RELEASE}${NC}"

# Download binary
DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${LATEST_RELEASE}/dev-launcher_${PLATFORM}_${ARCH}.tar.gz"
TMP_DIR=$(mktemp -d)

echo -e "${CYAN}Downloading from: ${DOWNLOAD_URL}${NC}"
curl -sL "$DOWNLOAD_URL" -o "${TMP_DIR}/dev-launcher.tar.gz"

# Extract
echo -e "${CYAN}Extracting...${NC}"
tar -xzf "${TMP_DIR}/dev-launcher.tar.gz" -C "${TMP_DIR}"

# Install
echo -e "${CYAN}Installing to ${INSTALL_DIR}...${NC}"
if [ -w "$INSTALL_DIR" ]; then
    mv "${TMP_DIR}/${BINARY_NAME}" "${INSTALL_DIR}/${BINARY_NAME}"
else
    sudo mv "${TMP_DIR}/${BINARY_NAME}" "${INSTALL_DIR}/${BINARY_NAME}"
fi

chmod +x "${INSTALL_DIR}/${BINARY_NAME}"

# Cleanup
rm -rf "$TMP_DIR"

# Verify installation
if command -v dev &> /dev/null; then
    echo ""
    echo -e "${GREEN}✓ Dev Launcher installed successfully!${NC}"
    echo ""
    echo -e "Get started:"
    echo -e "  ${CYAN}dev root ~/projects${NC}    # Set your projects folder"
    echo -e "  ${CYAN}dev scan${NC}               # Scan and add projects"
    echo -e "  ${CYAN}dev${NC}                    # List and launch projects"
    echo ""
else
    echo -e "${RED}Installation may have failed. Please check if ${INSTALL_DIR} is in your PATH.${NC}"
    exit 1
fi
