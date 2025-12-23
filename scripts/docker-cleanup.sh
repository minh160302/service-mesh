#!/bin/bash

# Meshctl Docker Compose Cleanup Script
# This script stops and removes all Docker Compose services

set -e

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m'

print_header() {
    echo ""
    echo -e "${BLUE}=========================================="
    echo -e "$1"
    echo -e "==========================================${NC}"
    echo ""
}

print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

print_info() {
    echo -e "${YELLOW}→ $1${NC}"
}

print_error() {
    echo -e "${RED}✗ $1${NC}"
}

print_header "Meshctl Docker Compose Cleanup"

# Get script directory and project root
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
PROJECT_ROOT="$( cd "$SCRIPT_DIR/.." && pwd )"
DOCKER_DIR="$PROJECT_ROOT/deploy/docker"

# Check if docker-compose.yml exists
if [ ! -f "$DOCKER_DIR/docker-compose.yml" ]; then
    print_error "docker-compose.yml not found at $DOCKER_DIR"
    exit 1
fi

# Change to docker directory
cd "$DOCKER_DIR"

# Check if any containers are running
if ! docker-compose ps -q 2>/dev/null | grep -q .; then
    print_info "No docker-compose containers are currently running"
else
    # Show current status
    echo -e "${YELLOW}Current services:${NC}"
    docker-compose ps
    echo ""
fi

# Check for orphan containers from old naming
echo -e "${YELLOW}Checking for orphan containers...${NC}"
orphan_containers=("sidecar-proxy" "dummyjson-service")
found_orphans=false

for container in "${orphan_containers[@]}"; do
    if docker ps -a --format '{{.Names}}' | grep -q "^${container}$"; then
        echo "  Found orphan: $container"
        found_orphans=true
    fi
done

if [ "$found_orphans" = false ]; then
    echo "  No orphan containers found"
fi
echo ""

# Confirm deletion
echo -e "${YELLOW}This will:${NC}"
echo "  - Stop all running containers"
echo "  - Remove all containers"
echo "  - Remove all volumes (metrics, logs, dashboards data will be lost)"
echo "  - Remove all networks"
if [ "$found_orphans" = true ]; then
    echo "  - Remove orphan containers from previous deployments"
fi
echo ""
read -p "Are you sure you want to continue? (yes/no): " -r
echo ""

if [[ ! $REPLY =~ ^[Yy][Ee][Ss]$ ]]; then
    print_info "Cleanup cancelled"
    exit 0
fi

# Stop and remove containers with docker-compose
if docker-compose ps -q 2>/dev/null | grep -q .; then
    print_info "Stopping docker-compose services..."
    docker-compose stop
    print_success "Containers stopped"

    print_info "Removing containers, volumes, and orphans..."
    docker-compose down -v --remove-orphans
    print_success "Docker-compose cleanup complete"
else
    print_info "No active docker-compose services to stop"
fi

# Clean up orphan containers manually
if [ "$found_orphans" = true ]; then
    print_info "Removing orphan containers..."
    for container in "${orphan_containers[@]}"; do
        if docker ps -a --format '{{.Names}}' | grep -q "^${container}$"; then
            docker rm -f "$container" 2>/dev/null || true
            print_success "Removed orphan: $container"
        fi
    done
fi

# Optional: Remove images
echo ""
read -p "Do you also want to remove Docker images? (yes/no): " -r
echo ""

if [[ $REPLY =~ ^[Yy][Ee][Ss]$ ]]; then
    print_info "Removing Docker images..."

    # Get image names from docker-compose.yml
    images=$(docker-compose config | grep 'image:' | awk '{print $2}' | sort -u)

    for image in $images; do
        if docker images -q "$image" &> /dev/null; then
            print_info "Removing image: $image"
            docker rmi "$image" 2>/dev/null || print_info "Image $image is in use or already removed"
        fi
    done

    print_success "Images cleanup attempted"
fi

# Optional: Prune unused Docker resources
echo ""
read -p "Do you want to prune unused Docker resources (containers, networks, images)? (yes/no): " -r
echo ""

if [[ $REPLY =~ ^[Yy][Ee][Ss]$ ]]; then
    print_info "Pruning unused Docker resources..."
    docker system prune -f
    print_success "Docker system pruned"
fi

print_success "Cleanup complete!"
echo ""
echo -e "${YELLOW}Verification:${NC}"
echo "  No services should be running:"
docker-compose ps 2>/dev/null || echo "  (No docker-compose project found - this is expected)"
echo ""

# Check if orphan containers are gone
echo -e "${YELLOW}Orphan container check:${NC}"
any_orphans=false
for container in "${orphan_containers[@]}"; do
    if docker ps -a --format '{{.Names}}' | grep -q "^${container}$"; then
        echo "  ⚠ Warning: $container still exists"
        any_orphans=true
    fi
done

if [ "$any_orphans" = false ]; then
    echo "  ✓ No orphan containers remaining"
fi
echo ""

print_info "To redeploy, run: cd $SCRIPT_DIR && ./docker-deploy.sh"
echo ""