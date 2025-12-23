#!/bin/bash

# Meshctl Docker Compose Deployment Script
# This script deploys the complete observability stack using Docker Compose

set -e  # Exit on any error

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
GRAFANA_PORT=3000
PROMETHEUS_PORT=9090
SIDECAR_PORT=8888

# Print functions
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

print_step() {
    echo ""
    echo -e "${GREEN}==> $1${NC}"
}

# Check prerequisites
check_prerequisites() {
    print_step "Checking prerequisites..."

    # Get script directory and project root
    SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
    PROJECT_ROOT="$( cd "$SCRIPT_DIR/.." && pwd )"
    DOCKER_DIR="$PROJECT_ROOT/deploy/docker"

    echo "Script Directory: $SCRIPT_DIR"
    echo "Project Root: $PROJECT_ROOT"
    echo "Docker Directory: $DOCKER_DIR"

    if ! command -v docker &> /dev/null; then
        print_error "docker not found. Please install Docker first."
        exit 1
    fi
    print_success "docker found"

    if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null 2>&1; then
        print_error "docker-compose not found. Please install Docker Compose first."
        exit 1
    fi
    print_success "docker-compose found"

    # Check if Docker daemon is running
    if ! docker info &> /dev/null; then
        print_error "Docker daemon is not running. Please start Docker."
        exit 1
    fi
    print_success "Docker daemon is running"

    # Check if docker-compose.yml exists
    if [ ! -f "$DOCKER_DIR/docker-compose.yml" ]; then
        print_error "docker-compose.yml not found at $DOCKER_DIR"
        exit 1
    fi
    print_success "docker-compose.yml found at $DOCKER_DIR"
}

# Verify configuration files
verify_config_files() {
    print_step "Verifying configuration files..."

    local configs=(
        "configs/config.alloy.hcl"
        "configs/prometheus.yml"
        "configs/loki-config.yaml"
        "configs/tempo-config.yaml"
        "configs/grafana/datasources.yaml"
        "configs/grafana/dashboard-provider.yaml"
        "configs/grafana/grafana-dashboards.json"
    )

    cd "$DOCKER_DIR"

    local missing=0
    for config in "${configs[@]}"; do
        if [ ! -f "$config" ]; then
            print_error "Config file not found: $DOCKER_DIR/$config"
            missing=1
        else
            print_success "Found: $config"
        fi
    done

    if [ $missing -eq 1 ]; then
        print_error "Some configuration files are missing. Please check your setup."
        exit 1
    fi
}

# Stop and remove existing containers
cleanup_existing() {
    print_step "Cleaning up existing containers..."

    cd "$DOCKER_DIR"

    # Check if any containers exist
    if docker-compose ps -q 2>/dev/null | grep -q .; then
        print_info "Stopping existing containers..."
        docker-compose down -v 2>/dev/null || true
        print_success "Existing containers stopped and removed"
    else
        print_info "No existing containers found"
    fi
}

# Pull latest images
pull_images() {
    print_step "Pulling latest Docker images..."

    cd "$DOCKER_DIR"

    print_info "This may take a few minutes..."
    docker-compose pull

    print_success "Images pulled successfully"
}

# Start services
start_services() {
    print_step "Starting Meshctl services..."

    cd "$DOCKER_DIR"

    print_info "Starting all services in detached mode..."
    docker-compose up -d

    print_success "Services started"
}

# Wait for services to be healthy
wait_for_services() {
    print_step "Waiting for services to be healthy..."

    local max_wait=120  # 2 minutes
    local elapsed=0
    local interval=5

    cd "$DOCKER_DIR"

    while [ $elapsed -lt $max_wait ]; do
        # Check if all services are healthy or running
        local unhealthy=$(docker-compose ps | grep -E "Exit|unhealthy" | wc -l || echo "0")

        if [ "$unhealthy" -eq 0 ]; then
            # Check if sidecar is responding
            if curl -s http://localhost:$SIDECAR_PORT/healthz > /dev/null 2>&1; then
                print_success "All services are healthy!"
                docker-compose ps
                return 0
            fi
        fi

        print_info "Waiting for services to be healthy... ($elapsed/$max_wait seconds)"
        docker-compose ps
        sleep $interval
        elapsed=$((elapsed + interval))
    done

    print_error "Timeout waiting for services to be healthy"
    print_info "Check logs with: cd $DOCKER_DIR && docker-compose logs"
    exit 1
}

# Generate initial traffic
generate_traffic() {
    print_step "Generating initial traffic for testing..."

    print_info "Waiting 5 seconds for metrics collection to stabilize..."
    sleep 5

    print_info "Sending test requests..."
    for i in {1..20}; do
        curl -s http://localhost:$SIDECAR_PORT/health > /dev/null 2>&1 || true
        curl -s http://localhost:$SIDECAR_PORT/readyz > /dev/null 2>&1 || true
        curl -s http://localhost:$SIDECAR_PORT/healthz > /dev/null 2>&1 || true
    done

    # Generate some errors
    print_info "Generating error samples..."
    for i in {1..5}; do
        curl -s http://localhost:$SIDECAR_PORT/does-not-exist > /dev/null 2>&1 || true
    done

    print_success "Initial traffic generated"
    print_info "Waiting for metrics to be scraped..."
    sleep 10
}

# Check service endpoints
check_endpoints() {
    print_step "Checking service endpoints..."

    # Check Grafana
    if curl -s http://localhost:$GRAFANA_PORT > /dev/null; then
        print_success "Grafana is accessible at http://localhost:$GRAFANA_PORT"
    else
        print_error "Grafana is not accessible"
    fi

    # Check Prometheus
    if curl -s http://localhost:$PROMETHEUS_PORT/-/healthy > /dev/null; then
        print_success "Prometheus is accessible at http://localhost:$PROMETHEUS_PORT"
    else
        print_error "Prometheus is not accessible"
    fi

    # Check Sidecar
    if curl -s http://localhost:$SIDECAR_PORT/healthz > /dev/null; then
        print_success "Sidecar is accessible at http://localhost:$SIDECAR_PORT"
    else
        print_error "Sidecar is not accessible"
    fi
}

# Open browser
open_browser() {
    print_step "Opening Grafana in browser..."

    local url="http://localhost:$GRAFANA_PORT"

    # Wait a moment for Grafana to be ready
    sleep 2

    # Detect OS and open browser
    if [[ "$OSTYPE" == "darwin"* ]]; then
        # macOS
        open "$url"
    elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
        # Linux
        if command -v xdg-open &> /dev/null; then
            xdg-open "$url"
        elif command -v gnome-open &> /dev/null; then
            gnome-open "$url"
        else
            print_info "Please open $url in your browser"
        fi
    else
        print_info "Please open $url in your browser"
    fi

    print_success "Browser opened (or open manually: $url)"
}

# Print summary
print_summary() {
    print_header "Deployment Complete!"

    echo -e "${GREEN}Services Running:${NC}"
    echo "  Grafana:     http://localhost:$GRAFANA_PORT (admin/admin)"
    echo "  Prometheus:  http://localhost:$PROMETHEUS_PORT"
    echo "  Sidecar:     http://localhost:$SIDECAR_PORT"
    echo "  Alloy UI:    http://localhost:12345"
    echo "  Loki:        http://localhost:3100"
    echo "  Tempo:       http://localhost:3200"
    echo ""
    echo -e "${YELLOW}Next Steps:${NC}"
    echo "  1. Login to Grafana (credentials: admin/admin)"
    echo "  2. Navigate to: Dashboards → Meshctl → Meshctl Service Mesh Dashboard"
    echo "  3. You should see metrics and logs!"
    echo ""
    echo -e "${YELLOW}Generate More Traffic:${NC}"
    echo "  cd $SCRIPT_DIR"
    echo "  ./docker-traffic.sh"
    echo ""
    echo -e "${YELLOW}View Logs:${NC}"
    echo "  cd $DOCKER_DIR"
    echo "  docker-compose logs -f [service-name]"
    echo "  # Available services: meshctl, dummyjson, alloy, prometheus, loki, grafana, tempo"
    echo ""
    echo -e "${YELLOW}Check Service Status:${NC}"
    echo "  cd $DOCKER_DIR"
    echo "  docker-compose ps"
    echo ""
    echo -e "${YELLOW}Stop Services:${NC}"
    echo "  cd $DOCKER_DIR && docker-compose down"
    echo ""
    echo -e "${GREEN}All services are running! ${NC}"
    echo ""
}

# Main execution
main() {
    print_header "Meshctl Docker Compose Deployment"

    check_prerequisites
    verify_config_files
    cleanup_existing
    pull_images
    start_services
    wait_for_services
    generate_traffic
    check_endpoints
    open_browser
    print_summary
}

# Run main function
main