#!/bin/bash

# Get the rickandmorty service - use sidecar port 8889
RICK_SERVICE=$(kubectl get svc rickandmorty -n default -o jsonpath='{.status.loadBalancer.ingress[0].ip}')

if [ -z "$RICK_SERVICE" ]; then
    # If LoadBalancer not available (minikube), use port-forward to sidecar port
    echo "Setting up port-forward to rickandmorty sidecar..."
    kubectl port-forward svc/rickandmorty 8889:8889 -n default > /dev/null 2>&1 &
    PF_PID=$!
    sleep 2
    RICK_URL="http://localhost:8889"
else
    RICK_URL="http://$RICK_SERVICE:8889"
fi

# Make a call to rickandmorty sidecar, which will proxy to the app
echo "Making cross-service call through rickandmorty sidecar..."
curl -s "$RICK_URL/test" > /dev/null

echo ""
echo "=== Checking rickandmorty sidecar logs ==="
RICK_POD=$(kubectl get pods -n default -l app=rickandmorty -o jsonpath='{.items[0].metadata.name}')
kubectl logs $RICK_POD -c meshctl-sidecar -n default | tail -20

# Cleanup port-forward if used
if [ ! -z "$PF_PID" ]; then
    kill $PF_PID 2>/dev/null
fi