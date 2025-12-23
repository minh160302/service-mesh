# MeshCTL Service Mesh

MeshCTL is a lightweight service mesh sidecar for Kubernetes that provides transparent observability—logging, metrics, and tracing—without modifying application code.  
The sidecar is implemented in Go and intercepts all HTTP traffic to capture structured telemetry and enable full-stack visibility across distributed services.

## Installation

### Prerequisites

Before installing MeshCTL, ensure you have:

- **Kubernetes cluster** (Minikube, Kind, or cloud provider)
- **kubectl** configured and connected to your cluster
- **Helm 3.x** (required for Alloy deployment)
- **Minimum system resources**: 16 GB RAM, 8-12 CPU cores
  - If your system has lower specs, you may need to adjust resource requests/limits in the YAML files

### Step 1: Clone the Repository

```bash
git clone https://github.com/yourusername/meshctl.git
cd meshctl
```

### Step 2: Run the Deployment Script

Run the automated deployment script:

```bash
./deploy/k8s/k8s-deploy.sh
```

The script will:
1. Check prerequisites (kubectl, Helm, Docker)
2. Check if Minikube is running
3. **If Minikube is not running, it will start Minikube**

### Step 3: Start Minikube Tunnel

> **⚠️ CRITICAL STEP - DO NOT SKIP**
>
> When you see the deployment script starting or detecting Minikube, **immediately open a new terminal window** and run:
>
> ```bash
> minikube tunnel
> ```
>
> **Why this is critical:**
> - LoadBalancer services will NOT work without this
> - Services will remain in "Pending" state
> - You will not be able to access the applications
> - This must be running BEFORE the deployment script creates services
>
> Enter your sudo/administrator password when prompted.
> **Keep this terminal window open** - do not close it during installation or usage.

This command:
- Exposes LoadBalancer services to your local machine
- Requires sudo/administrator privileges
- **MUST be running before services are deployed**
- Must remain running throughout the installation and usage
- Allows access to services at their LoadBalancer IPs

**Return to your original terminal** where the deployment script is running. The script will continue automatically and perform:

1. **Loads container images**: Pulls latest images into Minikube cache
2. **Deploys observability stack**:
  - **Loki**: Log aggregation backend (port 3100)
  - **Tempo**: Distributed tracing backend (ports 3200, 4317, 4318)
  - **Prometheus**: Metrics storage and querying (port 9090)
  - **Grafana Alloy**: Telemetry collector using Helm chart (OTLP: 4318, UI: 12345)
  - **Grafana**: Visualization dashboard (port 3000)
3. **Deploys MeshCTL Controller**: Centralized sampling configuration (port 20250)
4. **Deploys sample applications with sidecars**:
  - **dummyjson**: Mock JSON API service (ports 8080, 8888)
  - **rickandmorty**: Service that calls dummyjson (ports 8080, 8889)
5. **Waits for all pods to be ready**
6. **Sets up port forwarding** for Alloy UI

The script will keep running to maintain port forwarding. Leave it running and proceed to the next step in a new terminal.

### Step 4: Verify Installation

Open a **new terminal** and check that all pods are running:

```bash
kubectl get pods
```

Expected output should show all pods in `Running` state:
- `loki-*`
- `tempo-*`
- `prometheus-*`
- `alloy-*`
- `grafana-*`
- `controller-*`
- `dummyjson-with-sidecar-*`
- `rickandmorty-with-sidecar-*`

Check service status and external IPs:

```bash
kubectl get svc
```

For Minikube users with `minikube tunnel` running, you should see external IPs assigned to LoadBalancer services.

### Step 5: Access Grafana Dashboard

Grafana should be accessible at `http://localhost:3000` (admin/admin) with `minikube tunnel` running.
- **Default credentials**: `admin` / `admin`
- You'll be prompted to change the password on first login

### Step 6: Test with Mock Services

Now test the installation using the provided mock services. Please find detail instruction in the [Usage Guide](#usage-guide) section below. If all verification steps pass, your MeshCTL installation is working correctly!

### Step 7: Deploy Your Application with MeshCTL Sidecar

To integrate MeshCTL with your own application, modify your deployment YAML:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: your-app-with-sidecar
  namespace: default
spec:
  template:
    metadata:
      labels:
        meshctl.enabled: "true"
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8888"
        prometheus.io/path: "/metrics"
    spec:
      initContainers:
        - name: iptables-init
          image: alpine:latest
          securityContext:
            capabilities:
              add: ["NET_ADMIN"]
            privileged: true
          command:
            - sh
            - -c
            - |
              apk add --no-cache iptables
              iptables -t nat -A OUTPUT -p tcp --dport 4318 -j ACCEPT
              iptables -t nat -A OUTPUT -p tcp --dport 8888 -j ACCEPT
              iptables -t nat -A OUTPUT -p tcp --dport 20250 -j ACCEPT
              iptables -t nat -A OUTPUT -p tcp ! -d 127.0.0.1/32 -j REDIRECT --to-port 15001
              iptables -t nat -A OUTPUT -p tcp -d 127.0.0.1/32 -o lo -j ACCEPT
      
      containers:
        - name: your-app
          image: your-app:latest
          ports:
            - containerPort: 8080
        
        - name: meshctl-sidecar
          image: minh160302/meshctl-sidecar:latest
          imagePullPolicy: Always
          ports:
            - containerPort: 8888
              name: proxy
            - containerPort: 15001
              name: outbound
          env:
            - name: SERVICE_NAME
              value: "your-app"
            - name: SERVICE_VERSION
              valueFrom:
                configMapKeyRef:
                  name: meshctl-config
                  key: service.version
            - name: POD_NAME
              valueFrom:
                fieldRef:
                  fieldPath: metadata.name
            - name: POD_NAMESPACE
              valueFrom:
                fieldRef:
                  fieldPath: metadata.namespace
            - name: PORT
              value: "8888"
            - name: OUTBOUND_PORT
              value: "15001"
            - name: UPSTREAM_URL
              value: "http://localhost:8080"
            - name: ALLOY_OTLP_URL
              valueFrom:
                configMapKeyRef:
                  name: meshctl-config
                  key: alloy.otlp.url
            - name: TEMPO_URL
              value: "alloy.default.svc.cluster.local:4318"
            - name: CONTROLLER_URL
              value: "http://controller.default.svc.cluster.local:20250/sampling"
          livenessProbe:
            httpGet:
              path: /healthz
              port: 8888
          readinessProbe:
            httpGet:
              path: /readyz
              port: 8888
```

Key configuration points:

- **Init container** sets up iptables rules to intercept outbound traffic
- **Sidecar proxy port**: 8888 (receives external traffic)
- **Outbound interceptor port**: 15001 (captures service-to-service calls)
- **Application port**: 8080 (your app's actual port)
- **Environment variables**: Configure service name, namespace, and telemetry endpoints

Apply your deployment:

```bash
kubectl apply -f your-deployment.yaml
```

---

## Usage Guide

### Overview

Once MeshCTL is installed, you can generate traffic, view observability data, and integrate trace propagation into your applications. The sidecar automatically intercepts traffic and collects telemetry, but **applications must propagate trace headers** for end-to-end distributed tracing.

### Generating Test Traffic

#### Using the Load Test Script

Generate traffic to the sample applications:

```bash
./scripts/loadtest.sh
```

This sends requests to the dummyjson service.

#### Testing Cross-Service Tracing

To test distributed tracing across services, use the cross-service script:

```bash
./scripts/cross-service.sh
```

This script sends requests from rickandmorty to dummyjson, demonstrating how trace context flows through multiple services. You should see correlated traces in Grafana Tempo showing the complete request path.

#### Manual Testing

Send requests directly to the sidecar proxy ports:

```bash
# Test dummyjson service
curl http://localhost:8888/api/users

# Test rickandmorty service (which calls dummyjson)
curl http://localhost:8889/api/test
```

**Note for Minikube**:
- Ensure `minikube tunnel` is running in a separate terminal
- Port forwarding must be active for localhost access
- The deployment script handles port forwarding automatically
- Alternatively, get the LoadBalancer external IP:
  ```bash
  kubectl get svc dummyjson
  kubectl get svc rickandmorty
  ```
  Then access services at `http://<EXTERNAL-IP>:8888`

### Viewing Observability Data

Access Grafana at `http://localhost:3000` (default credentials: `admin` / `admin`).

#### Viewing Logs in Loki

1. Navigate to **Explore** (compass icon in left sidebar)
2. Select **Loki** as the data source
3. Use LogQL queries to filter logs:

```logql
# All logs from dummyjson service
{service="dummyjson"}

# Logs for a specific trace ID
{service="dummyjson"} | json | trace_id="abc123"

# Error logs only
{service="dummyjson"} | json | level="error"

# Logs with high latency
{service="dummyjson"} | json | duration > 1000
```

#### Viewing Metrics in Prometheus

1. Navigate to **Explore** > **Prometheus**
2. Query metrics using PromQL:

```promql
# Request rate per service
rate(http_requests_total[5m])

# Average request duration
rate(http_request_duration_seconds_sum[5m]) / rate(http_request_duration_seconds_count[5m])

# Error rate
rate(http_requests_errors_total[5m])

# Request size histogram
histogram_quantile(0.95, rate(http_request_size_bytes_bucket[5m]))
```

3. View pre-configured dashboards:
  - Go to **Dashboards** in left sidebar
  - Browse available service mesh dashboards

#### Viewing Traces in Tempo

1. Navigate to **Explore** > **Tempo**
2. Search for traces by:
  - **Trace ID**: Paste a specific trace ID from logs
  - **Service name**: Filter by `service.name="dummyjson"`
  - **Duration**: Find slow requests
  - **Status**: Filter by error status

3. Click on a trace to view:
  - Full request timeline
  - Span relationships (parent-child)
  - Service dependencies
  - Timing breakdown per service

### Correlating Logs, Metrics, and Traces

MeshCTL correlates all telemetry using trace IDs:

1. **Start with a trace** in Tempo
2. Copy the trace ID
3. **Query logs** in Loki using that trace ID:
   ```logql
   {service="dummyjson"} | json | trace_id="<paste-trace-id>"
   ```
4. **View metrics** for the same time range in Prometheus
5. Use Grafana's split view to see logs, metrics, and traces side-by-side

### Application Integration: Trace Header Propagation

#### Why Header Propagation Is Required

The MeshCTL sidecar operates at the network layer using iptables. While it can intercept traffic, **it cannot automatically correlate which incoming request triggered which outgoing request** without application cooperation.

**Without header propagation:**
- Each service call appears as an independent trace
- No parent-child span relationships
- Distributed traces are fragmented

**With header propagation:**
- Single unified trace across all services
- Clear request flow visualization
- Accurate latency attribution

#### Required Headers

Your application must propagate these HTTP headers:

- `traceparent` - W3C trace context (trace ID, span ID, flags)
- `tracestate` - Additional vendor-specific trace data
- `x-request-id` - Request correlation ID

#### Implementation in Go

```go
package main

import "net/http"

// Copy tracing headers from incoming request to outgoing request
func copyTracingHeaders(from, to *http.Request) {
    headers := []string{"traceparent", "tracestate", "x-request-id"}
    for _, h := range headers {
        if val := from.Header.Get(h); val != "" {
            to.Header.Set(h, val)
        }
    }
}

// Example handler that makes downstream calls
func handler(w http.ResponseWriter, r *http.Request) {
    // Create outbound request
    outReq, err := http.NewRequestWithContext(
        r.Context(),
        "GET",
        "http://dummyjson.default.svc.cluster.local:8888/products",
        nil,
    )
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    // Propagate trace headers
    copyTracingHeaders(r, outReq)

    // Make the call
    client := &http.Client{}
    resp, err := client.Do(outReq)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadGateway)
        return
    }
    defer resp.Body.Close()

    // Process response...
}
```

#### Implementation in Python (Flask)

```python
from flask import Flask, request
import requests

app = Flask(__name__)

TRACING_HEADERS = ['traceparent', 'tracestate', 'x-request-id']

def propagate_headers(incoming_request):
    """Extract tracing headers from incoming request"""
    return {
        h: incoming_request.headers.get(h)
        for h in TRACING_HEADERS
        if incoming_request.headers.get(h)
    }

@app.route('/api')
def handler():
    # Get tracing headers from incoming request
    headers = propagate_headers(request)
    
    # Make downstream call with propagated headers
    response = requests.get(
        'http://dummyjson.default.svc.cluster.local:8888/products',
        headers=headers
    )
    
    return response.json()
```

#### Implementation in Python (FastAPI)

```python
from fastapi import FastAPI, Request
import httpx

app = FastAPI()

TRACING_HEADERS = ['traceparent', 'tracestate', 'x-request-id']

async def propagate_headers(request: Request) -> dict:
    """Extract tracing headers from incoming request"""
    return {
        h: request.headers.get(h)
        for h in TRACING_HEADERS
        if request.headers.get(h)
    }

@app.get("/api")
async def handler(request: Request):
    headers = await propagate_headers(request)
    
    async with httpx.AsyncClient() as client:
        response = await client.get(
            'http://dummyjson.default.svc.cluster.local:8888/products',
            headers=headers
        )
    
    return response.json()
```

#### Implementation in Node.js (Express)

```javascript
const express = require('express');
const axios = require('axios');

const app = express();

const TRACING_HEADERS = ['traceparent', 'tracestate', 'x-request-id'];

function propagateHeaders(req) {
    const headers = {};
    TRACING_HEADERS.forEach(header => {
        if (req.headers[header]) {
            headers[header] = req.headers[header];
        }
    });
    return headers;
}

app.get('/api', async (req, res) => {
    try {
        const headers = propagateHeaders(req);
        
        const response = await axios.get(
            'http://dummyjson.default.svc.cluster.local:8888/products',
            { headers }
        );
        
        res.json(response.data);
    } catch (error) {
        res.status(500).json({ error: error.message });
    }
});
```

### Verification Checklist

After implementing header propagation, verify that tracing works correctly:

1. **Send a test request** to your service
   ```bash
   curl http://your-service:8888/endpoint
   ```

2. **Check sidecar logs** for trace IDs
   ```bash
   kubectl logs <pod-name> -c meshctl-sidecar
   ```
   You should see the same `trace_id` in logs for both inbound and outbound calls.

3. **Search in Tempo** for the trace ID
  - Open Grafana > Explore > Tempo
  - Search by trace ID or service name
  - Verify you see a single connected trace spanning multiple services

4. **Verify span hierarchy**
  - Parent spans should show child spans
  - Timing should be consistent (child duration < parent duration)
  - Service names should be correct

### Configuring Log Sampling

MeshCTL supports dynamic log sampling via the controller. Edit the ConfigMap:

```bash
kubectl edit configmap meshctl-log-sampling
```

Example configuration:

```yaml
data:
  log-sampling.yml: |
    defaults:
      enabled: true
      sample_rate: 0.1
    services:
      - name: dummyjson
        sample_rate: 0.05
        routes:
          - path: "/products/*"
            methods: ["GET"]
            sample_rate: 0.5
```

The sidecar automatically fetches updated sampling rules from the controller.

### Cleanup

To remove all MeshCTL resources:

```bash
# Delete applications
kubectl delete -f deploy/k8s/sidecar.yaml
kubectl delete -f deploy/k8s/sidecar-rickandmorty.yaml

# Delete controller
kubectl delete -f deploy/k8s/controller.yaml

# Uninstall Alloy Helm chart
helm uninstall alloy -n default

# Delete observability stack
kubectl delete -f deploy/k8s/prometheus-grafana.yaml
kubectl delete -f deploy/k8s/tracing.yaml

# Or delete everything at once
kubectl delete all --all -n default
```

---

## Architecture

MeshCTL is composed of two main parts: the **Sidecar Proxy** and the **Observability Stack**.

### Sidecar Proxy

A lightweight Go-based HTTP proxy deployed alongside each application pod. It:

- Intercepts inbound and outbound HTTP traffic
- Generates and propagates trace and span IDs
- Produces structured JSON logs with trace context
- Exposes Prometheus metrics for latency, throughput, and errors

### Observability Stack

An integrated telemetry pipeline using open-source tools:

- **Grafana Alloy** – Collects and forwards logs, metrics, and traces
- **Loki** – Aggregates and stores structured logs
- **Tempo** – Handles distributed tracing and service-graph generation
- **Prometheus** – Scrapes and stores metrics for analysis
- **Grafana** – Provides dashboards for unified visualization

### Architecture Diagram

```mermaid
flowchart TB
    subgraph Pod1["Application Pod (e.g., dummyjson)"]
        App1[Application Container]
        Sidecar1[MeshCTL Sidecar]
        Init1[Init Container<br/>iptables setup]
    end

    subgraph Pod2["Application Pod (e.g., rickandmorty)"]
        App2[Application Container]
        Sidecar2[MeshCTL Sidecar]
        Init2[Init Container<br/>iptables setup]
    end

    subgraph Control["Control Plane"]
        Controller[MeshCTL Controller]
    end

    subgraph Observability["Observability Stack"]
        Alloy[Grafana Alloy]
        Loki[Loki]
        Tempo[Tempo]
        Prometheus[Prometheus]
        Grafana[Grafana]
    end

    User[External Traffic] --> Sidecar1
    User --> Sidecar2
    
    Sidecar1 <--> App1
    Sidecar2 <--> App2
    
    App2 -.Outbound via iptables.-> Sidecar2
    Sidecar2 --> Sidecar1
    
    Sidecar1 -->|Logs via OTLP| Alloy
    Sidecar2 -->|Logs via OTLP| Alloy
    Sidecar1 -->|Metrics scraping| Alloy
    Sidecar2 -->|Metrics scraping| Alloy
    Sidecar1 -->|Traces| Tempo
    Sidecar2 -->|Traces| Tempo
    
    Sidecar1 -->|Fetch sampling config| Controller
    Sidecar2 -->|Fetch sampling config| Controller
    
    Alloy --> Loki
    Alloy --> Tempo
    Alloy --> Prometheus
    
    Loki --> Grafana
    Tempo --> Grafana
    Prometheus --> Grafana
    
    style Pod1 fill:#e1f5ff
    style Pod2 fill:#e1f5ff
    style Control fill:#fff4e1
    style Observability fill:#f0f0f0
```

<details>
<summary><b>Anatomy of a request</b></summary>

A request is sent to the sidecar container.
The sidecar container will then forward the request to the application container. As the request is processed and a response is generated, the sidecar container will capture the request and response details, including the request and response size, duration, and status.

Along with the response, the sidecar container also does the following:

- Generates a log record and export it Loki (Logging).
- Generates a span and export it to Tempo (Tracing).
- Generates metrics and export it to Prometheus (Metrics).

These three data points are collected by Grafana Alloy and forwarded to Grafana for visualization and storage.

For security purpose of the service mesh, external traffic is only allowed to the sidecar container.

</details>

## Key Features

- Transparent HTTP traffic interception for observability
- Structured logging with OpenTelemetry trace context
- Prometheus metrics for latency, throughput, and error tracking
- Automatic trace ID propagation across service boundaries
- Unified Grafana dashboards integrating logs, metrics, and traces
- Horizontal scaling with pod-level resource metrics (CPU, memory, network)

---

## Metrics Specification

### Core Metrics

The sidecar exports the following Prometheus metrics per HTTP request:

| Metric                          | Type      | Description                     |
| ------------------------------- | --------- | ------------------------------- |
| `http_requests_total`           | Counter   | Total number of HTTP requests   |
| `http_request_duration_seconds` | Histogram | Request duration in seconds     |
| `http_request_size_bytes`       | Histogram | Request body size in bytes      |
| `http_response_size_bytes`      | Histogram | Response body size in bytes     |
| `http_requests_errors_total`    | Counter   | Total number of failed requests |

### Pod-Level Metrics

Automatically collected from Kubernetes:

- CPU and memory usage and limits
- Network traffic
- Pod restart counts

### Tempo-Generated Metrics _(upcoming)_

When the Tempo metrics generator is enabled:

| Metric                                      | Description                       |
| ------------------------------------------- | --------------------------------- |
| `traces_spanmetrics_calls_total`            | Total span calls by service       |
| `traces_spanmetrics_latency_bucket`         | Span latency distribution         |
| `traces_service_graph_request_total`        | Service-to-service request counts |
| `traces_service_graph_request_failed_total` | Failed inter-service requests     |

---

## Tracing

MeshCTL automatically propagates trace context across services:

1. Each incoming request receives a unique trace ID
2. Each downstream call adds a new span ID
3. Trace context is propagated via HTTP headers
4. Logs include trace and span IDs for correlation

### Tracing Workflow

```mermaid
sequenceDiagram
    autonumber
    participant Client
    participant S_RM as Sidecar<br/>(rickandmorty)
    participant RM as rickandmorty<br/>App
    participant S_DJ as Sidecar<br/>(dummyjson)
    participant DJ as dummyjson<br/>App
    participant Tempo

    Client->>S_RM: HTTP Request
    Note over S_RM: Generate trace_id=T1<br/>span_id=S1
    S_RM->>RM: Forward with headers<br/>(traceparent, tracestate)
    Note over RM: Extract trace context<br/>from headers
    RM->>RM: Process request
    RM->>S_DJ: Outbound call via iptables<br/>(propagate trace headers)
    Note over S_DJ: Extract trace_id=T1<br/>Generate span_id=S2<br/>parent=S1
    S_DJ->>DJ: Forward with headers
    DJ->>DJ: Process request
    DJ-->>S_DJ: Response
    Note over S_DJ: Log with trace_id=T1, span_id=S2<br/>Export span to Tempo
    S_DJ-->>RM: Response with trace headers
    RM-->>S_RM: Response
    Note over S_RM: Log with trace_id=T1, span_id=S1<br/>Export span to Tempo
    S_RM-->>Client: Response
    
    S_RM->>Tempo: Export span (T1, S1)
    S_DJ->>Tempo: Export span (T1, S2, parent=S1)
    
    Note over Tempo: Build distributed trace<br/>from correlated spans
```
## Documentation

- [Kubernetes Deployment Guide](deploy/k8s/README.md)
- [High-Level Design](dev-docs/design/high-level.md)

---
