#!/bin/bash

set -e  # Exit on any error

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
NAMESPACE="default"
GRAFANA_PORT=3000
PROMETHEUS_PORT=9090
ALLOY_PORT=12345
APP_PORT=8888
HELM_RELEASE_NAME="alloy"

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
    echo -e "${YELLOW}ℹ $1${NC}"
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

    # Check kubectl
    if ! command -v kubectl &> /dev/null; then
        print_error "kubectl not found. Please install kubectl first."
        exit 1
    fi
    print_success "kubectl found"

    # Check Helm
    if ! command -v helm &> /dev/null; then
        print_error "helm not found. Please install Helm first."
        print_info "Install from: https://helm.sh/docs/intro/install/"
        exit 1
    fi
    print_success "helm found ($(helm version --short))"

    # Check for Docker (required by Minikube)
    if command -v docker &> /dev/null; then
        if docker ps &> /dev/null; then
            print_success "Docker is running"
        else
            print_error "Docker is not running"
            print_info "Please start Docker Desktop and wait for it to fully initialize"
            print_info "On macOS: Open Docker Desktop from Applications"
            print_info "Wait for the Docker icon in the menu bar to become solid"
            print_info "Then run this script again"
            exit 1
        fi
    else
        print_info "Docker not found (may be using different Minikube driver)"
    fi

    # Check for Minikube
    if command -v minikube &> /dev/null; then
        print_success "minikube found"

        # Check if Minikube is running
        if ! minikube status &> /dev/null; then
            print_info "Minikube is not running"
            read -p "Would you like to start Minikube? (yes/no): " -r
            echo
            if [[ $REPLY =~ ^[Yy][Ee][Ss]$|^[Yy]$ ]]; then
                print_info "Starting Minikube with 8 CPUs and 12GB memory..."
                minikube start --cpus=8 --memory=12288
                print_success "Minikube started"
            else
                print_error "Cannot proceed without a running cluster"
                exit 1
            fi
        else
            print_success "Minikube is running"
        fi

        # Set kubectl context to minikube
        print_info "Setting kubectl context to minikube..."
        kubectl config use-context minikube &> /dev/null || true
    else
        print_info "Minikube not found (using existing cluster)"
    fi

    # Check if kubectl can connect to cluster
    if ! kubectl cluster-info &> /dev/null; then
        print_error "Cannot connect to Kubernetes cluster"
        print_info "Trying to fix kubectl context..."

        # Try to set minikube context
        if command -v minikube &> /dev/null; then
            minikube update-context 2>&1 | grep -v "Exiting due to" || true
            kubectl config use-context minikube

            # Check again
            if kubectl cluster-info &> /dev/null; then
                print_success "Successfully connected to Minikube cluster"
            else
                print_error "Still cannot connect"
                echo -e "${YELLOW}Troubleshooting steps:${NC}"
                echo "  1. Make sure Docker Desktop is running"
                echo "  2. Try: minikube delete"
                echo "  3. Try: minikube start --cpus=8 --memory=12288"
                echo "  4. Run this script again"
                exit 1
            fi
        else
            print_error "Please ensure your cluster is running"
            exit 1
        fi
    else
        print_success "Connected to Kubernetes cluster"
    fi

    # Get script directory and project root
    SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
    PROJECT_ROOT="$( cd "$SCRIPT_DIR/../.." && pwd )"
    K8S_DIR="$PROJECT_ROOT/deploy/k8s"

    echo "Script Directory: $SCRIPT_DIR"
    echo "Project Root: $PROJECT_ROOT"
    echo "K8s Directory: $K8S_DIR"

    # Check if required files exist
    if [ ! -f "$K8S_DIR/tracing.yaml" ]; then
        print_error "tracing.yaml not found at $K8S_DIR"
        exit 1
    fi
    if [ ! -f "$K8S_DIR/prometheus-grafana.yaml" ]; then
        print_error "prometheus-grafana.yaml not found at $K8S_DIR"
        exit 1
    fi
    if [ ! -f "$K8S_DIR/sidecar.yaml" ]; then
        print_error "sidecar.yaml not found at $K8S_DIR"
        exit 1
    fi
    if [ ! -f "$K8S_DIR/sidecar-rickandmorty.yaml" ]; then
        print_error "sidecar-rickandmorty.yaml not found at $K8S_DIR"
        exit 1
    fi
    if [ ! -d "$K8S_DIR/alloy" ]; then
        print_error "alloy directory not found at $K8S_DIR"
        print_info "Please ensure the Alloy's Helm chart is in: $K8S_DIR/alloy"
        exit 1
    fi
    print_success "All required files found at $K8S_DIR"
}

# Force pull latest images in Minikube
pull_latest_images() {
    print_step "Loading latest Docker images into Minikube..."

    if command -v minikube &> /dev/null && minikube status &> /dev/null; then
        print_info "Loading rickandmorty image..."
        minikube image load emelina/meshctl-mocks-rickandmorty:latest

        print_info "Loading dummyjson image..."
        minikube image load minh160302/meshctl-mocks-dummyjson:latest

        print_info "Loading sidecar image..."
        minikube image load minh160302/meshctl-sidecar:latest

        print_info "Loading sidecar image..."
        minikube image load minh160302/meshctl-controller:latest

        print_success "Images loaded into Minikube"
    fi
}

# Wait for pods to be ready
wait_for_pods() {
    print_step "Waiting for pods to be ready..."

    local max_wait=300  # 5 minutes
    local elapsed=0
    local interval=5

    while [ $elapsed -lt $max_wait ]; do
        # Get pod status
        local not_ready=$(kubectl get pods -n $NAMESPACE --no-headers 2>/dev/null | grep -v "Running\|Completed" | wc -l || echo "999")

        if [ "$not_ready" -eq 0 ]; then
            print_success "All pods are ready!"
            kubectl get pods -n $NAMESPACE
            return 0
        fi

        print_info "Waiting for pods to be ready... ($elapsed/$max_wait seconds)"
        kubectl get pods -n $NAMESPACE 2>/dev/null || true
        sleep $interval
        elapsed=$((elapsed + interval))
    done

    print_error "Timeout waiting for pods to be ready"
    kubectl get pods -n $NAMESPACE
    exit 1
}

# Deploy function
deploy_stack() {
    print_step "Deploying meshctl ..."

    # # Check if namespace exists
    # if kubectl get namespace $NAMESPACE &> /dev/null; then
    #     print_info "Namespace $NAMESPACE already exists"
    #     read -p "Do you want to delete and redeploy? (yes/no): " -r
    #     echo
    #     if [[ $REPLY =~ ^[Yy][Ee][Ss]$|^[Yy]$ ]]; then
    #         print_info "Deleting existing deployment..."

    #         # Delete controller
    #         kubectl delete -f "$K8S_DIR/controller.yaml" 2>/dev/null || true

    #         # Delete application
    #         kubectl delete -f "$K8S_DIR/sidecar.yaml" 2>/dev/null || true

    #         # Uninstall Helm release for Alloy
    #         if helm list -n $NAMESPACE | grep -q "^$HELM_RELEASE_NAME"; then
    #             print_info "Uninstalling Helm release: $HELM_RELEASE_NAME"
    #             helm uninstall $HELM_RELEASE_NAME -n $NAMESPACE
    #         fi

    #         # Delete Prometheus and Grafana
    #         kubectl delete -f "$K8S_DIR/prometheus-grafana.yaml" 2>/dev/null || true

    #         # Delete Loki and Tempo
    #         kubectl delete -f "$K8S_DIR/tracing.yaml" 2>/dev/null || true

    #         print_info "Waiting for resources to be deleted..."
    #         sleep 5
    #         print_success "Old resources deleted"
    #     fi
    # fi

    # Deploy Logging (Loki) and Tracing (Tempo)
    print_info "Deploying Loki and Tempo..."
    kubectl apply -f "$K8S_DIR/tracing.yaml"

    # # Deploy Prometheus and Grafana
    print_info "Deploying Prometheus and Grafana..."
    kubectl apply -f "$K8S_DIR/prometheus-grafana.yaml"

    # Deploy Alloy via Helm
    print_info "Deploying Alloy via Helm..."
    helm upgrade --install $HELM_RELEASE_NAME "$K8S_DIR/alloy" -n $NAMESPACE
    print_success "Alloy deployed via Helm"

    # Deploy meshctl controller
    print_info "Deploying meshctl controller..."
    kubectl apply -f "$K8S_DIR/controller.yaml"

    # Deploy application with sidecar
    print_info "Deploying dummyjson with sidecar..."
    kubectl apply -f "$K8S_DIR/sidecar.yaml"

    print_info "Deploying rickandmorty with sidecar..."
    kubectl apply -f "$K8S_DIR/sidecar-rickandmorty.yaml"

    print_success "All manifests applied"

    # # Force image pull by deleting pods
    # print_info "Deleting pods to force fresh image pull..."
    # kubectl delete pods -n $NAMESPACE --all --grace-period=0 --force 2>/dev/null || true

    print_info "Waiting for new pods to start with latest images..."
    sleep 10

    print_success "Deployments restarted with latest images"
}


# Start all port-forwards
start_port_forwards() {
    print_step "Starting port-forwards..."

    # Kill any existing port-forwards on our ports
    lsof -ti:$ALLOY_PORT 2>/dev/null | xargs kill -9 2>/dev/null || true

    # Wait for ports to be released
    sleep 2

    # Start Alloy port-forward
    print_info "Port-forwarding Alloy UI to localhost:$ALLOY_PORT..."
    kubectl port-forward -n $NAMESPACE svc/alloy $ALLOY_PORT:12345 > /tmp/alloy-pf.log 2>&1 &
    ALLOY_PF_PID=$!
    echo $ALLOY_PF_PID > /tmp/meshctl-alloy-pf.pid
    if [ -f /tmp/meshctl-app-pf.pid ]; then
        kill $(cat /tmp/meshctl-app-pf.pid) 2>/dev/null || true
        rm /tmp/meshctl-app-pf.pid
    fi

    # Wait for port-forwards to establish
    print_info "Waiting for port-forwards to establish..."
    sleep 5

    # Verify Grafana is accessible
    local max_retries=10
    local retry=0
    while [ $retry -lt $max_retries ]; do
        if curl -s http://localhost:$GRAFANA_PORT > /dev/null 2>&1; then
            print_success "Grafana is accessible at http://localhost:$GRAFANA_PORT"
            break
        fi
        retry=$((retry + 1))
        if [ $retry -lt $max_retries ]; then
            print_info "Retry $retry/$max_retries: Waiting for Grafana..."
            sleep 2
        else
            print_error "Cannot access Grafana after $max_retries attempts"
            return 1
        fi
    done

    # Verify Prometheus is accessible
    if curl -s http://localhost:$PROMETHEUS_PORT/-/healthy > /dev/null 2>&1; then
        print_success "Prometheus is accessible at http://localhost:$PROMETHEUS_PORT"
    else
        print_error "Prometheus is not accessible"
    fi

    print_success "All port-forwards are active"
}

# Cleanup function
cleanup() {
    echo ""
    # print_step "Cleaning up port-forwards..."

    # # Kill all port-forwards using PIDs
    # if [ -f /tmp/meshctl-grafana-pf.pid ]; then
    #     kill $(cat /tmp/meshctl-grafana-pf.pid) 2>/dev/null || true
    #     rm /tmp/meshctl-grafana-pf.pid
    # fi

    # if [ -f /tmp/meshctl-prometheus-pf.pid ]; then
    #     kill $(cat /tmp/meshctl-prometheus-pf.pid) 2>/dev/null || true
    #     rm /tmp/meshctl-prometheus-pf.pid
    # fi

    if [ -f /tmp/meshctl-alloy-pf.pid ]; then
        kill $(cat /tmp/meshctl-alloy-pf.pid) 2>/dev/null || true
        rm /tmp/meshctl-alloy-pf.pid
    fi

    # # Kill any remaining port-forwards on our ports
    # lsof -ti:$GRAFANA_PORT 2>/dev/null | xargs kill -9 2>/dev/null || true
    # lsof -ti:$PROMETHEUS_PORT 2>/dev/null | xargs kill -9 2>/dev/null || true
    lsof -ti:$ALLOY_PORT 2>/dev/null | xargs kill -9 2>/dev/null || true
    # lsof -ti:$APP_PORT 2>/dev/null | xargs kill -9 2>/dev/null || true

    print_success "Cleanup complete"
    echo ""
    echo -e "${GREEN}Port-forwards stopped. Resources are still running in the cluster.${NC}"
    echo -e "${YELLOW}To completely remove everything:${NC}"
    echo "  helm uninstall $HELM_RELEASE_NAME -n $NAMESPACE"
    echo "  kubectl delete namespace $NAMESPACE"
    echo ""
}

# Trap Ctrl+C and script exit
trap cleanup EXIT INT TERM

# Main execution
main() {
    print_header "Meshctl Kubernetes Deployment (with Helm-managed Alloy)"

    check_prerequisites
    pull_latest_images
    deploy_stack
    wait_for_pods
    # generate_traffic

    if start_port_forwards; then
        # open_browser
        # print_summary

        # Keep script running indefinitely
        # Port-forwards will stay active until user presses Ctrl+C
        while true; do
            sleep 1
        done
    else
        print_error "Failed to start port-forwards"
        print_info "Please manually port-forward to access services"
        exit 1
    fi

    echo "Done!"
}

# Run main function
main