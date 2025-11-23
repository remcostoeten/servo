#!/bin/bash

# install-servo.sh - Universal Servo installation script for Node.js projects
# Usage: ./install-servo.sh [path-to-project]

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Configuration
SERVO_VERSION="latest"
SERVO_REPO="https://github.com/remco-stoeten/servo"
SERVO_DIR_NAME="servo"

show_help() {
    echo -e "${CYAN}Servo Installation Script${NC}"
    echo ""
    echo -e "${YELLOW}Usage:${NC}"
    echo "  $0 [PATH] [OPTIONS]"
    echo ""
    echo -e "${YELLOW}Arguments:${NC}"
    echo "  PATH              Path to target Node.js project (default: current directory)"
    echo ""
    echo -e "${YELLOW}Options:${NC}"
    echo "  --source PATH     Path to local Servo source directory"
    echo "  --global          Install Servo globally to system PATH"
    echo "  --local           Install Servo locally in project (default)"
    echo "  --dev             Install Servo as devDependency"
    echo "  --force           Force overwrite existing installation"
    echo "  --skip-npm        Skip package.json modification"
    echo "  --help, -h        Show this help message"
    echo ""
    echo -e "${YELLOW}Examples:${NC}"
    echo "  $0                                  # Install in current project (from repo)"
    echo "  $0 /path/to/my/project              # Install in specific project"
    echo "  $0 --source ./tools/servo           # Install from local source"
    echo "  $0 --source /path/to/servo ./proj  # Install local source to project"
    echo "  $0 --global                         # Install globally"
    echo "  $0 --dev --force                    # Install as devDependency, overwrite"
    echo ""
    echo -e "${YELLOW}Local Source Installation:${NC}"
    echo "  Use --source to install from a local Servo directory instead of downloading."
    echo "  This works without internet access and uses your local changes."
}

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Parse command line arguments
TARGET_DIR="."
SERVO_SOURCE_DIR=""
INSTALL_GLOBAL=false
INSTALL_LOCAL=true
INSTALL_AS_DEV=false
FORCE_OVERWRITE=false
SKIP_NPM=false

while [[ $# -gt 0 ]]; do
    case $1 in
        --source)
            if [[ -n "$2" ]]; then
                SERVO_SOURCE_DIR="$2"
                shift 2
            else
                log_error "--source requires a path argument"
                exit 1
            fi
            ;;
        --global)
            INSTALL_GLOBAL=true
            INSTALL_LOCAL=false
            shift
            ;;
        --local)
            INSTALL_LOCAL=true
            INSTALL_GLOBAL=false
            shift
            ;;
        --dev)
            INSTALL_AS_DEV=true
            shift
            ;;
        --force)
            FORCE_OVERWRITE=true
            shift
            ;;
        --skip-npm)
            SKIP_NPM=true
            shift
            ;;
        --help|-h)
            show_help
            exit 0
            ;;
        -*)
            log_error "Unknown option: $1"
            echo ""
            show_help
            exit 1
            ;;
        *)
            if [[ -d "$1" ]]; then
                TARGET_DIR="$1"
            else
                log_error "Directory not found: $1"
                exit 1
            fi
            shift
            ;;
    esac
done

# Convert to absolute paths
TARGET_DIR=$(cd "$TARGET_DIR" && pwd)
SERVO_INSTALL_DIR="$TARGET_DIR/tools/$SERVO_DIR_NAME"

if [[ -n "$SERVO_SOURCE_DIR" ]]; then
    SERVO_SOURCE_DIR=$(cd "$SERVO_SOURCE_DIR" && pwd)
    log_info "Installing Servo in: $TARGET_DIR"
    log_info "Source directory: $SERVO_SOURCE_DIR"
    log_info "Install mode: Local source"
else
    log_info "Installing Servo in: $TARGET_DIR"
    log_info "Install mode: $([ "$INSTALL_GLOBAL" = true ] && echo "Global" || echo "Local") (from repository)"
fi

# Function to detect if directory is a valid Node.js project
is_node_project() {
    local dir="$1"

    # Check for package.json
    if [[ ! -f "$dir/package.json" ]]; then
        return 1
    fi

    # Validate that it's actually a Node.js project (basic check)
    if ! command -v node &> /dev/null; then
        log_warning "Node.js not found in PATH, but proceeding anyway"
    fi

    return 0
}

# Function to validate existing installation
check_existing_installation() {
    local install_dir="$1"

    if [[ -d "$install_dir" ]]; then
        if [[ "$FORCE_OVERWRITE" = true ]]; then
            log_warning "Removing existing Servo installation"
            rm -rf "$install_dir"
        else
            log_error "Servo already exists at: $install_dir"
            log_info "Use --force to overwrite or choose a different location"
            exit 1
        fi
    fi
}

# Function to copy Servo from local source
copy_servo_local() {
    local install_dir="$1"
    local source_dir="$2"

    log_info "Installing Servo from local source: $source_dir"

    # Validate source directory
    if [[ ! -d "$source_dir" ]]; then
        log_error "Source directory not found: $source_dir"
        return 1
    fi

    # Check if it looks like a servo directory
    if [[ ! -f "$source_dir/install.sh" ]] && [[ ! -d "$source_dir/bin" ]] && [[ ! -d "$source_dir/internal" ]]; then
        log_error "Source directory doesn't appear to be a Servo installation"
        log_error "Expected directory with install.sh, bin/, or internal/ subdirectories"
        return 1
    fi

    # Create parent directories if they don't exist
    mkdir -p "$(dirname "$install_dir")"

    # Copy the entire servo directory
    if cp -r "$source_dir" "$install_dir"; then
        log_success "Servo copied successfully"
    else
        log_error "Failed to copy Servo directory"
        return 1
    fi

    # Make binaries executable
    find "$install_dir/bin" -name "servo*" -type f -exec chmod +x {} \; 2>/dev/null || true
    if [[ -f "$install_dir/servo" ]]; then
        chmod +x "$install_dir/servo" 2>/dev/null || true
    fi
    if [[ -f "$install_dir/install.sh" ]]; then
        chmod +x "$install_dir/install.sh" 2>/dev/null || true
    fi
}

# Function to download Servo from repository (fallback)
download_servo() {
    local install_dir="$1"

    log_info "Downloading Servo from repository..."

    # Detect platform
    local os=$(uname -s | tr '[:upper:]' '[:lower:]')
    local arch=$(uname -m)

    case "$arch" in
        x86_64) arch="amd64" ;;
        aarch64|arm64) arch="arm64" ;;
        *)
            log_error "Unsupported architecture: $arch"
            exit 1
            ;;
    esac

    # Try to download from repository
    local temp_dir=$(mktemp -d)
    local repo_url="https://github.com/remcostoeten/servo"

    log_info "Cloning Servo from repository..."

    if ! git clone --depth 1 "$repo_url" "$temp_dir/servo-repo" 2>/dev/null; then
        log_error "Failed to clone Servo repository"
        log_info "Please ensure git is installed and you have internet access"
        rm -rf "$temp_dir"
        exit 1
    fi

    # Copy the servo directory
    if [[ -d "$temp_dir/servo-repo" ]]; then
        cp -r "$temp_dir/servo-repo" "$install_dir"
        log_success "Servo downloaded successfully"
    else
        log_error "Servo not found in repository"
        rm -rf "$temp_dir"
        exit 1
    fi

    # Cleanup
    rm -rf "$temp_dir"

    # Make binaries executable
    find "$install_dir/bin" -name "servo*" -type f -exec chmod +x {} \; 2>/dev/null || true
    if [[ -f "$install_dir/servo" ]]; then
        chmod +x "$install_dir/servo" 2>/dev/null || true
    fi
}

# Function to update package.json
update_package_json() {
    local project_dir="$1"
    local package_json="$project_dir/package.json"

    if [[ "$SKIP_NPM" = true ]]; then
        log_info "Skipping package.json modification"
        return 0
    fi

    log_info "Updating package.json..."

    # Backup original package.json
    cp "$package_json" "$package_json.backup"

    # Use Node.js to modify package.json safely
    node -e "
        const fs = require('fs');
        const path = require('path');

        const packagePath = '$package_json';
        const packageData = JSON.parse(fs.readFileSync(packagePath, 'utf8'));

        // Add servo scripts
        packageData.scripts = packageData.scripts || {};

        // Determine original dev command
        let originalDev = 'next dev'; // default fallback
        if (packageData.scripts.dev && !packageData.scripts.dev.includes('scripts/dev.sh')) {
            originalDev = packageData.scripts.dev;
        }

        // Add or update scripts
        packageData.scripts['dev'] = 'bash scripts/dev.sh';
        packageData.scripts['dev:direct'] = originalDev;
        packageData.scripts['dev:legacy'] = originalDev;

        // Add helpful scripts
        packageData.scripts['servo'] = 'tools/servo/servo || tools/servo/bin/servo-linux-amd64';
        packageData.scripts['kill:dev'] = 'bash scripts/kill-dev.sh || pkill -f \"next dev\" || true';

        fs.writeFileSync(packagePath, JSON.stringify(packageData, null, 2));
        console.log('package.json updated successfully');
    " || {
        log_error "Failed to update package.json automatically"
        log_warning "Restoring backup"
        mv "$package_json.backup" "$package_json"
        return 1
    }

    # Remove backup on success
    rm "$package_json.backup"
    log_success "package.json updated"
}

# Function to create dev script
create_dev_script() {
    local project_dir="$1"
    local scripts_dir="$project_dir/scripts"

    log_info "Creating development wrapper script..."

    mkdir -p "$scripts_dir"

    cat > "$scripts_dir/dev.sh" << 'EOF'
#!/bin/bash

# dev.sh - Servo development wrapper script
# Automatically uses Servo if available, falls back to direct dev

set -e

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m'

# Function to find Servo binary
find_servo() {
    # Check for local servo binary
    if [[ -f "tools/servo/servo" ]]; then
        echo "tools/servo/servo"
        return 0
    fi

    # Check for platform-specific binary
    local os=$(uname -s | tr '[:upper:]' '[:lower:]')
    local arch=$(uname -m)
    case "$arch" in
        x86_64) arch="amd64" ;;
        aarch64|arm64) arch="arm64" ;;
    esac

    local binary_name="servo-${os}-${arch}"
    if [[ -f "tools/servo/bin/${binary_name}" ]]; then
        echo "tools/servo/bin/${binary_name}"
        return 0
    fi

    # Check if servo is in PATH
    if command -v servo >/dev/null 2>&1; then
        echo "servo"
        return 0
    fi

    return 1
}

# Check if running in interactive terminal
is_interactive() {
    [[ -t 0 && -t 1 ]]
}

SERVO_PATH=$(find_servo 2>/dev/null || echo "")

if [[ -n "$SERVO_PATH" ]] && is_interactive; then
    echo -e "${GREEN}🚀 Using Servo development launcher${NC}"
    echo ""
    exec "$SERVO_PATH" "$@"
else
    if [[ -n "$SERVO_PATH" ]] && ! is_interactive; then
        echo -e "${YELLOW}Servo requires an interactive terminal - falling back to regular dev${NC}"
    else
        echo -e "${YELLOW}Servo not found - falling back to regular dev commands${NC}"
        echo ""
        echo -e "${BLUE}Tip: Install Servo for a better dev experience:${NC}"
        echo "  npm install -g servo-install"
        echo "  # or run: curl -sSL https://raw.githubusercontent.com/remco-stoeten/servo/main/install-servo.sh | bash"
        echo ""
    fi

    echo -e "${GREEN}Starting development server...${NC}"
    echo ""

    # Fall back to original dev command
    if [[ -f "package.json" ]]; then
        if npm run dev:direct 2>/dev/null || npm run dev:legacy 2>/dev/null || npm run start 2>/dev/null; then
            :
        else
            echo -e "${RED}No development script found in package.json${NC}"
            exit 1
        fi
    else
        echo -e "${RED}package.json not found${NC}"
        exit 1
    fi
fi
EOF

    chmod +x "$scripts_dir/dev.sh"
    log_success "Development script created"
}

# Function to create kill script
create_kill_script() {
    local project_dir="$1"
    local scripts_dir="$project_dir/scripts"

    cat > "$scripts_dir/kill-dev.sh" << 'EOF'
#!/bin/bash

# kill-dev.sh - Kill development processes

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${YELLOW}Stopping development processes...${NC}"

# Kill common dev processes
pkill -f "next dev" 2>/dev/null && echo -e "${GREEN}Stopped Next.js dev server${NC}" || true
pkill -f "vite" 2>/dev/null && echo -e "${GREEN}Stopped Vite dev server${NC}" || true
pkill -f "webpack-dev-server" 2>/dev/null && echo -e "${GREEN}Stopped Webpack dev server${NC}" || true
pkill -f "nodemon" 2>/dev/null && echo -e "${GREEN}Stopped Nodemon${NC}" || true

# Kill processes on common dev ports
for port in 3000 3001 4000 5000 5173 8000 8080 42069 6969; do
    if lsof -ti:$port >/dev/null 2>&1; then
        lsof -ti:$port | xargs kill -9 2>/dev/null && echo -e "${GREEN}Killed process on port $port${NC}" || true
    fi
done

echo -e "${GREEN}Done!${NC}"
EOF

    chmod +x "$scripts_dir/kill-dev.sh"
}

# Function to create global installation
install_globally() {
    log_info "Installing Servo globally..."

    local temp_dir=$(mktemp -d)
    download_servo "$temp_dir/servo"

    # Find the servo binary
    local servo_binary=""
    if [[ -f "$temp_dir/servo/servo" ]]; then
        servo_binary="$temp_dir/servo/servo"
    elif [[ -f "$temp_dir/servo/bin/servo-linux-amd64" ]]; then
        servo_binary="$temp_dir/servo/bin/servo-linux-amd64"
    else
        log_error "No Servo binary found after download"
        rm -rf "$temp_dir"
        exit 1
    fi

    # Install to /usr/local/bin
    if sudo cp "$servo_binary" /usr/local/bin/servo; then
        sudo chmod +x /usr/local/bin/servo
        log_success "Servo installed globally to /usr/local/bin/servo"
        log_info "You can now run 'servo' from anywhere"
    else
        log_error "Failed to install Servo globally"
        log_error "Please ensure you have sudo privileges"
        rm -rf "$temp_dir"
        exit 1
    fi

    rm -rf "$temp_dir"
}

# Function to show usage instructions
show_usage() {
    local project_dir="$1"
    local project_name=$(basename "$project_dir")

    echo ""
    echo -e "${GREEN}🎉 Servo installed successfully in: $project_name${NC}"
    echo ""
    echo -e "${BLUE}Quick Start:${NC}"
    echo "  cd $project_dir"
    echo "  npm run dev          # Uses Servo automatically"
    echo "  npm run dev:direct   # Bypass Servo, run original dev command"
    echo ""
    echo -e "${BLUE}Servo Features:${NC}"
    echo "  • Interactive project launcher"
    echo "  • Multi-process management"
    echo "  • Port conflict detection"
    echo "  • Terminal-based UI"
    echo ""
    echo -e "${BLUE}Troubleshooting:${NC}"
    echo "  • If Servo doesn't work: npm run dev:direct"
    echo "  • Kill processes: npm run kill:dev"
    echo "  • View logs: tools/servo/.servo/"
}

# Main installation flow

# Validate target directory
if [[ ! -d "$TARGET_DIR" ]]; then
    log_error "Target directory not found: $TARGET_DIR"
    exit 1
fi

# Check if it's a Node.js project (unless global install)
if [[ "$INSTALL_GLOBAL" = false ]]; then
    if ! is_node_project "$TARGET_DIR"; then
        log_error "Target directory is not a valid Node.js project: $TARGET_DIR"
        log_error "package.json not found"
        exit 1
    fi

    # Check for existing installation
    check_existing_installation "$SERVO_INSTALL_DIR"
fi

# Perform installation
if [[ "$INSTALL_GLOBAL" = true ]]; then
    if [[ -n "$SERVO_SOURCE_DIR" ]]; then
        log_error "Global installation with local source not supported"
        log_info "Use local installation or omit --source for global install"
        exit 1
    fi
    install_globally
else
    # Local installation
    if [[ -n "$SERVO_SOURCE_DIR" ]]; then
        # Install from local source
        copy_servo_local "$SERVO_INSTALL_DIR" "$SERVO_SOURCE_DIR"
    else
        # Install from repository
        download_servo "$SERVO_INSTALL_DIR"
    fi

    create_dev_script "$TARGET_DIR"
    create_kill_script "$TARGET_DIR"

    if [[ "$SKIP_NPM" = false ]]; then
        update_package_json "$TARGET_DIR"
    fi

    show_usage "$TARGET_DIR"
fi

echo ""
echo -e "${GREEN}✅ Installation completed successfully!${NC}"