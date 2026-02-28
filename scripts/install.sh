#!/bin/bash
# Dev Launcher - Smart Multi-Method Installation Script
# https://github.com/andresfrei/dev-launcher
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/andresfrei/dev-launcher/main/scripts/install.sh | bash
#   curl -fsSL ... | bash -s -- --method=brew
#   curl -fsSL ... | bash -s -- --method=deb
#   curl -fsSL ... | bash -s -- --method=rpm
#   curl -fsSL ... | bash -s -- --method=binary
#   curl -fsSL ... | bash -s -- --method=go
#
# Supported methods (auto-detected in priority order):
#   brew   - Homebrew (macOS / Linux with Homebrew)
#   deb    - APT/dpkg (Debian, Ubuntu, and derivatives)
#   rpm    - RPM (Fedora, RHEL, CentOS, openSUSE)
#   binary - Direct binary download (universal fallback)
#   go     - go install (requires Go toolchain)

set -e

# ---------------------------------------------------------------------------
# Colors
# ---------------------------------------------------------------------------
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
BOLD='\033[1m'
NC='\033[0m' # No Color

# ---------------------------------------------------------------------------
# Config
# ---------------------------------------------------------------------------
REPO="andresfrei/dev-launcher"
BINARY_NAME="dev"
INSTALL_DIR="/usr/local/bin"
BREW_TAP="andresfrei/tap"
BREW_FORMULA="dev-launcher"
GO_PACKAGE="github.com/andresfrei/dev-launcher/cmd/dev@latest"

# ---------------------------------------------------------------------------
# Helpers
# ---------------------------------------------------------------------------
info()    { echo -e "${CYAN}$*${NC}"; }
success() { echo -e "${GREEN}$*${NC}"; }
warn()    { echo -e "${YELLOW}$*${NC}"; }
error()   { echo -e "${RED}$*${NC}"; }
bold()    { echo -e "${BOLD}$*${NC}"; }

need_cmd() {
    if ! command -v "$1" &>/dev/null; then
        error "Error: required command '$1' not found."
        exit 1
    fi
}

# Run a command with sudo only when necessary
maybe_sudo() {
    if [ "$(id -u)" -eq 0 ]; then
        "$@"
    else
        sudo "$@"
    fi
}

# ---------------------------------------------------------------------------
# ASCII Art Banner
# ---------------------------------------------------------------------------
show_banner() {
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
}

# ---------------------------------------------------------------------------
# Parse arguments
# ---------------------------------------------------------------------------
METHOD=""

for arg in "$@"; do
    case "$arg" in
        --method=*)
            METHOD="${arg#--method=}"
            ;;
        --help|-h)
            show_banner
            echo "Usage: install.sh [--method=brew|deb|rpm|binary|go]"
            echo ""
            echo "Options:"
            echo "  --method=brew    Install via Homebrew"
            echo "  --method=deb     Install via .deb package (Debian/Ubuntu)"
            echo "  --method=rpm     Install via .rpm package (Fedora/RHEL)"
            echo "  --method=binary  Install pre-built binary to ${INSTALL_DIR}"
            echo "  --method=go      Install via 'go install'"
            echo ""
            echo "If no method is specified, the best available one is auto-detected."
            exit 0
            ;;
        *)
            error "Unknown argument: $arg"
            echo "Run with --help for usage information."
            exit 1
            ;;
    esac
done

# ---------------------------------------------------------------------------
# Detect OS and Architecture
# ---------------------------------------------------------------------------
detect_platform() {
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    ARCH=$(uname -m)

    case "$ARCH" in
        x86_64)              ARCH="amd64" ;;
        aarch64|arm64)       ARCH="arm64" ;;
        *)
            error "Unsupported architecture: $ARCH"
            exit 1
            ;;
    esac

    case "$OS" in
        linux)   PLATFORM="linux"  ;;
        darwin)  PLATFORM="darwin" ;;
        *)
            error "Unsupported OS: $OS"
            exit 1
            ;;
    esac

    info "Detected: ${PLATFORM}/${ARCH}"
    echo ""
}

# ---------------------------------------------------------------------------
# Auto-detect installation method (priority order)
# ---------------------------------------------------------------------------
detect_method() {
    if [ -n "$METHOD" ]; then
        # Validate user-specified method
        case "$METHOD" in
            brew|deb|rpm|binary|go) ;;
            *)
                error "Unknown method: $METHOD"
                error "Valid methods: brew, deb, rpm, binary, go"
                exit 1
                ;;
        esac
        info "Using requested method: ${BOLD}${METHOD}${NC}"
        return
    fi

    # Priority 1: Homebrew
    if command -v brew &>/dev/null; then
        METHOD="brew"
        info "Auto-detected method: ${BOLD}brew${CYAN} (Homebrew found)"
        return
    fi

    # Priority 2: APT/DEB (Debian/Ubuntu)
    if command -v dpkg &>/dev/null && [ "$PLATFORM" = "linux" ]; then
        # Verify it's actually a Debian-based system, not just dpkg existing
        if [ -f /etc/debian_version ] || grep -qi 'debian\|ubuntu\|mint\|pop' /etc/os-release 2>/dev/null; then
            METHOD="deb"
            info "Auto-detected method: ${BOLD}deb${CYAN} (Debian/Ubuntu detected)"
            return
        fi
    fi

    # Priority 3: RPM (Fedora/RHEL/CentOS/openSUSE)
    if command -v rpm &>/dev/null && [ "$PLATFORM" = "linux" ]; then
        if [ -f /etc/redhat-release ] || grep -qi 'fedora\|rhel\|centos\|rocky\|alma\|suse' /etc/os-release 2>/dev/null; then
            METHOD="rpm"
            info "Auto-detected method: ${BOLD}rpm${CYAN} (RPM-based distro detected)"
            return
        fi
    fi

    # Priority 4: Direct binary (universal fallback)
    METHOD="binary"
    info "Auto-detected method: ${BOLD}binary${CYAN} (direct download)"
}

# ---------------------------------------------------------------------------
# Check for existing installation and prompt for update
# ---------------------------------------------------------------------------
check_existing() {
    if command -v "$BINARY_NAME" &>/dev/null; then
        CURRENT_VERSION=$("$BINARY_NAME" version 2>/dev/null | sed -n 's/.*\(v[0-9][0-9.]*\).*/\1/p' || echo "unknown")
        warn "Dev Launcher is already installed (${CURRENT_VERSION})"
        read -p "Do you want to update? (y/n): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            echo "Installation cancelled."
            exit 0
        fi
        echo ""
    fi
}

# ---------------------------------------------------------------------------
# Fetch latest release tag from GitHub API
# Uses sed instead of grep -oP for macOS compatibility
# ---------------------------------------------------------------------------
fetch_latest_version() {
    info "Fetching latest release..."
    LATEST_TAG=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" \
        | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p')

    if [ -z "$LATEST_TAG" ]; then
        error "Could not fetch latest release. Please check your internet connection."
        exit 1
    fi

    # GoReleaser strips the 'v' prefix for package filenames
    VERSION_NO_V="${LATEST_TAG#v}"

    success "Latest version: ${LATEST_TAG}"
    echo ""
}

# ---------------------------------------------------------------------------
# Install: Homebrew
# ---------------------------------------------------------------------------
install_brew() {
    need_cmd brew

    info "Installing via Homebrew..."
    brew install "${BREW_TAP}/${BREW_FORMULA}"
}

# ---------------------------------------------------------------------------
# Install: DEB package
# ---------------------------------------------------------------------------
install_deb() {
    need_cmd curl
    need_cmd dpkg

    # Pattern: dev-launcher_{version}_{arch}.deb  (no 'v' prefix)
    local deb_file="dev-launcher_${VERSION_NO_V}_${ARCH}.deb"
    local download_url="https://github.com/${REPO}/releases/download/${LATEST_TAG}/${deb_file}"
    local tmp_dir
    tmp_dir=$(mktemp -d)

    info "Downloading ${deb_file}..."
    curl -fsSL "$download_url" -o "${tmp_dir}/${deb_file}"

    info "Installing .deb package..."
    maybe_sudo dpkg -i "${tmp_dir}/${deb_file}"

    rm -rf "$tmp_dir"
}

# ---------------------------------------------------------------------------
# Install: RPM package
# ---------------------------------------------------------------------------
install_rpm() {
    need_cmd curl
    need_cmd rpm

    # Pattern: dev-launcher_{version}_{arch}.rpm  (no 'v' prefix)
    local rpm_file="dev-launcher_${VERSION_NO_V}_${ARCH}.rpm"
    local download_url="https://github.com/${REPO}/releases/download/${LATEST_TAG}/${rpm_file}"
    local tmp_dir
    tmp_dir=$(mktemp -d)

    info "Downloading ${rpm_file}..."
    curl -fsSL "$download_url" -o "${tmp_dir}/${rpm_file}"

    info "Installing .rpm package..."
    maybe_sudo rpm -U "${tmp_dir}/${rpm_file}"

    rm -rf "$tmp_dir"
}

# ---------------------------------------------------------------------------
# Install: Direct binary download (tar.gz)
# ---------------------------------------------------------------------------
install_binary() {
    need_cmd curl
    need_cmd tar

    local tarball="dev-launcher_${PLATFORM}_${ARCH}.tar.gz"
    local download_url="https://github.com/${REPO}/releases/download/${LATEST_TAG}/${tarball}"
    local tmp_dir
    tmp_dir=$(mktemp -d)

    info "Downloading ${tarball}..."
    curl -fsSL "$download_url" -o "${tmp_dir}/${tarball}"

    info "Extracting..."
    tar -xzf "${tmp_dir}/${tarball}" -C "${tmp_dir}"

    info "Installing to ${INSTALL_DIR}..."
    if [ -w "$INSTALL_DIR" ]; then
        mv "${tmp_dir}/${BINARY_NAME}" "${INSTALL_DIR}/${BINARY_NAME}"
    else
        maybe_sudo mv "${tmp_dir}/${BINARY_NAME}" "${INSTALL_DIR}/${BINARY_NAME}"
    fi
    chmod +x "${INSTALL_DIR}/${BINARY_NAME}"

    rm -rf "$tmp_dir"
}

# ---------------------------------------------------------------------------
# Install: go install
# ---------------------------------------------------------------------------
install_go() {
    need_cmd go

    info "Installing via 'go install'..."
    go install "${GO_PACKAGE}"

    # go install places the binary in $GOBIN or $GOPATH/bin
    local go_bin
    go_bin=$(go env GOBIN 2>/dev/null)
    if [ -z "$go_bin" ]; then
        go_bin="$(go env GOPATH)/bin"
    fi
    success "Binary installed to: ${go_bin}/${BINARY_NAME}"

    # Warn if go bin is not in PATH
    if ! echo "$PATH" | tr ':' '\n' | grep -qx "$go_bin"; then
        warn "Note: ${go_bin} may not be in your PATH."
        warn "Add it with: export PATH=\"\$PATH:${go_bin}\""
    fi
}

# ---------------------------------------------------------------------------
# Post-install verification and usage hints
# ---------------------------------------------------------------------------
verify_install() {
    echo ""
    if command -v "$BINARY_NAME" &>/dev/null; then
        local installed_version
        installed_version=$("$BINARY_NAME" version 2>/dev/null || echo "")
        success "✓ Dev Launcher installed successfully!"
        if [ -n "$installed_version" ]; then
            info "  Version: ${installed_version}"
        fi
        echo ""
        bold "Get started:"
        echo -e "  ${CYAN}dev root ~/projects${NC}    # Set your projects folder"
        echo -e "  ${CYAN}dev scan${NC}               # Scan and add projects"
        echo -e "  ${CYAN}dev${NC}                    # List and launch projects"
        echo ""
    else
        warn "Installation completed, but '${BINARY_NAME}' was not found in PATH."
        warn "You may need to:"
        echo -e "  - Add ${CYAN}${INSTALL_DIR}${NC} to your PATH"
        echo -e "  - Open a new terminal session"
        echo ""
    fi
}

# ===========================================================================
# Main
# ===========================================================================
main() {
    show_banner
    detect_platform
    check_existing
    detect_method

    # Methods that use GitHub releases need the latest version
    case "$METHOD" in
        deb|rpm|binary)
            fetch_latest_version
            ;;
        brew|go)
            # Brew and go handle versioning themselves
            ;;
    esac

    echo ""

    # Dispatch to the appropriate installer
    case "$METHOD" in
        brew)   install_brew   ;;
        deb)    install_deb    ;;
        rpm)    install_rpm    ;;
        binary) install_binary ;;
        go)     install_go     ;;
    esac

    verify_install
}

main
