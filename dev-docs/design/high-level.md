# MeshCTL Service Mesh - High-Level Design

**Version:** 1.0  
**Last Updated:** November 2025

## Table of Contents

1. [Overview](#overview)
2. [System Architecture](#system-architecture)
3. [Component Design](#component-design)
4. [Data Flow](#data-flow)
5. [External Dependencies](#external-dependencies)
6. [Distributed Tracing](#distributed-tracing)

## Overview

MeshCTL is a lightweight Kubernetes service mesh that provides transparent observability through sidecar proxies. The system captures HTTP traffic, generates OpenTelemetry-compliant logs and traces, and exposes Prometheus metrics with requiring only header injection code added to the application.

### Core Capabilities

- HTTP traffic interception via iptables
- Structured logging with OTLP format
- Distributed tracing with W3C trace context propagation
- Prometheus metrics collection
- Dynamic log sampling via centralized controller

### Design Principles

- Minimal performance overhead
- Zero application code changes
- Standard observability protocols (OTLP, Prometheus)
- Kubernetes-native deployment

## System Architecture

### High-Level Architecture Diagram

```mermaid
graph TB
    subgraph "Application Pod"
        Init[Init Container<br/>iptables setup]
        App[Application<br/>:8080]
        Sidecar[MeshCTL Sidecar<br/>Proxy: 8888<br/>Outbound: 15001<br/>Metrics: /metrics]
        
        Init -.->|Configure| Sidecar
        Sidecar <-->|localhost| App
    end
    
    subgraph "Control Plane"
        Controller[Controller<br/>:20250<br/>/sampling endpoint<br/>YAML config]
    end
    
    subgraph "Observability Stack"
        Alloy[Grafana Alloy<br/>OTLP: 4318<br/>Scrape: dynamic<br/>UI: 12345]
        Loki[Loki<br/>:3100<br/>Log storage]
        Tempo[Tempo<br/>HTTP: 4318<br/>gRPC: 4317<br/>Trace storage]
        Prometheus[Prometheus<br/>:9090<br/>Metrics storage]
        Grafana[Grafana<br/>:3000<br/>Dashboards]
    end
    
    Client[External Traffic] -->|HTTP| Sidecar
    Sidecar -->|Outbound via iptables| Sidecar
    
    Sidecar -->|OTLP Logs| Alloy
    Sidecar -->|OTLP Traces| Tempo
    Alloy -.->|Scrape /metrics| Sidecar
    Sidecar -->|GET /sampling<br/>on startup| Controller
    
    Alloy --> Loki
    Alloy --> Tempo
    Alloy -->|Remote write| Prometheus
    
    Loki --> Grafana
    Tempo --> Grafana
    Prometheus --> Grafana
```

### Pod-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│ Application Pod                                             │
│                                                             │
│ ┌─────────────────────────────────────────────────────────┐ │
│ │ Init Container (iptables-init)                          │ │
│ │ - Add NET_ADMIN capability                              │ │
│ │ - Redirect outbound traffic → :15001 (except whitelist)│ │
│ │ - Allow direct access to observability ports           │ │
│ └─────────────────────────────────────────────────────────┘ │
│                                                             │
│ ┌──────────────────────┐   ┌──────────────────────────────┐ │
│ │ Application          │   │ MeshCTL Sidecar              │ │
│ │                      │   │                              │ │
│ │ Port: 8080           │   │ Inbound Proxy: 8888          │ │
│ │ Localhost only       │   │ Outbound Interceptor: 15001  │ │
│ │                      │   │ Metrics: 8888/metrics        │ │
│ │                      │   │ Health: 8888/healthz         │ │
│ └──────────────────────┘   └──────────────────────────────┘ │
│          ▲                              │                    │
│          │                              │                    │
│          └──────────localhost───────────┘                    │
└─────────────────────────────────────────────────────────────┘
```

## Component Design

### Sidecar Proxy

**Technology:** Go with Gin framework

**Core Responsibilities:**
1. HTTP proxy to application container
2. Trace context extraction and injection
3. Log record generation and export
4. Metrics exposure
5. Outbound traffic interception

**Key Components:**

```
sidecar/
├── main.go                    # Entry point, server setup
├── config/
│   └── config.go             # Environment-based configuration
├── logs/
│   ├── middleware.go         # HTTP request/response capture
│   ├── record_build.go       # OTel log record construction
│   ├── otel_exporter.go      # OTLP HTTP export to Alloy
│   ├── otel_types.go         # OTLP JSON payload structures
│   └── sampler.go            # Controller-based log sampling
├── tracing/
│   ├── tracing.go            # W3C trace context propagation
│   └── tempo_exporter.go     # OTLP trace export setup
├── metrics/
│   └── prometheus.go         # Prometheus metrics collection
├── proxy/
│   └── proxy.go              # Reverse proxy with trace injection
└── health/
    └── health.go             # Liveness/readiness checks
```

**Port Configuration:**
- `8888`: Inbound proxy (external traffic entry point)
- `15001`: Outbound interceptor (captures service-to-service calls)
- `8888/metrics`: Prometheus scrape endpoint
- `8888/healthz`: Kubernetes liveness probe
- `8888/readyz`: Kubernetes readiness probe

**Environment Variables:**
```bash
SERVICE_NAME=myapp
SERVICE_VERSION=v1.0.0
POD_NAME=${metadata.name}
POD_NAMESPACE=${metadata.namespace}
PORT=8888
OUTBOUND_PORT=15001
UPSTREAM_URL=http://localhost:8080
ALLOY_OTLP_URL=http://alloy.default.svc.cluster.local:4318/v1/logs
TEMPO_URL=alloy.default.svc.cluster.local:4318
CONTROLLER_URL=http://controller.default.svc.cluster.local:20250/sampling
```

### Controller

**Technology:** Go with Gin framework

**Purpose:** Centralized log sampling configuration service

**Responsibilities:**
- Load and validate sampling configuration from YAML
- Serve sampling rules via HTTP API
- Support global, service-level, and route-level sampling rates
- Enable dynamic sampling without sidecar restarts

**Implementation:**

```
controller/
├── main.go                    # HTTP server, API endpoints
└── internal/
    └── sampling/
        ├── config.go          # YAML parsing and validation
        └── sampling.go        # (placeholder for future extensions)
```

**Configuration Loading:**
- Reads YAML from `LOG_SAMPLING_CONFIG_PATH` environment variable
- Falls back to `configuration/log-sampling.yml` if not set
- Validates all sampling rates (must be between 0.0 and 1.0)
- Loads on startup, serves same config for all requests

**API Endpoints:**

| Endpoint | Method | Description | Response |
|----------|--------|-------------|----------|
| `/ping` | GET | Health check | `{"message": "ping"}` |
| `/sampling` | GET | Get sampling configuration | Full Config JSON |

**API Response Format:**
```json
{
  "defaults": {
    "enabled": true,
    "sample_rate": 0.1
  },
  "services": [
    {
      "name": "dummyjson",
      "sample_rate": 0.05,
      "routes": [
        {
          "path": "/products/*",
          "methods": ["GET"],
          "sample_rate": 0.5
        }
      ]
    }
  ]
}
```

**Configuration Schema:**

```yaml
defaults:
  enabled: true              # Global sampling on/off
  sample_rate: 0.1          # Global default rate (10%)

services:
  - name: dummyjson         # Service name (matches SERVICE_NAME env var)
    sample_rate: 0.05       # Override global rate for this service (5%)
    routes:
      - path: "/products/*" # Route pattern (supports /* suffix)
        methods:            # Optional HTTP method filter
          - GET
        sample_rate: 0.5    # Override service rate for this route (50%)
```

**Validation Rules:**
- All sample rates must be between 0.0 and 1.0
- Service names are required and cannot be empty
- Route paths are required and cannot be empty
- Methods are optional (if omitted, applies to all methods)
- Configuration is validated on load (server fails to start if invalid)

**Sampling Resolution:**
Sidecars apply sampling in this priority order:
1. Route-specific rate (if path and method match)
2. Service-specific rate (if service name matches)
3. Global default rate

**Port:** 20250

**Environment Variables:**
```bash
LOG_SAMPLING_CONFIG_PATH=/config/log-sampling.yml
```

### Init Container

**Purpose:** Configure iptables for traffic interception

**iptables Rules:**
```bash
# Allow direct access to observability and controller ports
iptables -t nat -A OUTPUT -p tcp --dport 4318 -j ACCEPT
iptables -t nat -A OUTPUT -p tcp --dport 8888 -j ACCEPT
iptables -t nat -A OUTPUT -p tcp --dport 20250 -j ACCEPT

# Redirect all other outbound TCP (except loopback) to sidecar
iptables -t nat -A OUTPUT -p tcp ! -d 127.0.0.1/32 -j REDIRECT --to-port 15001
iptables -t nat -A OUTPUT -p tcp -d 127.0.0.1/32 -o lo -j ACCEPT
```

**Why iptables:**
- Transparent to application (no code changes)
- Captures all outbound calls automatically
- Works at kernel level (low overhead)

## Data Flow

### Inbound Request Flow

```
1. External Request
   └─> Sidecar :8888

2. Sidecar Processing
   ├─> Extract/Generate trace context (traceparent header)
   ├─> Create span with OpenTelemetry SDK
   ├─> Inject trace headers into request
   └─> Forward to Application :8080

3. Application Processing
   └─> Business logic execution

4. Response Processing
   ├─> Capture response (status, size, duration)
   ├─> Finalize span (set status, attributes)
   ├─> Build OTel log record with trace correlation
   ├─> Check sampling rules (if sampler configured)
   ├─> Export log to Alloy (if not sampled out)
   ├─> Export trace to Tempo
   ├─> Update Prometheus metrics
   └─> Return response to client
```

### Outbound Request Flow

```
1. Application makes HTTP call
   └─> iptables redirects to Sidecar :15001

2. Sidecar Outbound Interceptor
   ├─> Extract trace context from headers
   ├─> Rewrite target host:port (8080 → 8888)
   ├─> Inject trace headers
   └─> Forward to target service sidecar

3. Target Service Sidecar
   └─> Process as inbound request (see above)

Result: Parent-child span relationship maintained across services
```

### Log Export Flow

```
Sidecar
  └─> Build OTelLogRecord
      ├─> Resource attributes (service, version, namespace, pod)
      ├─> Log attributes (method, path, status, duration)
      ├─> Trace correlation (trace_id, span_id)
      └─> Timestamps (observed, emitted)

  └─> Convert to OTLP JSON format
      └─> POST http://alloy:4318/v1/logs

Alloy
  ├─> Parse OTLP logs
  ├─> Add labels (cluster, environment)
  └─> Forward to Loki

Loki
  └─> Index by labels
  └─> Store log stream
```

### Trace Export Flow

```
Sidecar
  └─> OpenTelemetry SDK
      ├─> Create span on request start
      ├─> Set attributes (http.method, http.url, http.status_code)
      ├─> End span on request complete
      └─> Batch spans

  └─> OTLP HTTP Exporter
      └─> POST http://tempo:4318/v1/traces

Tempo
  ├─> Ingest traces
  ├─> Build service graph
  └─> Store for querying
```

### Metrics Collection Flow

```
Sidecar
  └─> Prometheus Client
      ├─> Increment http_requests_total
      ├─> Observe http_request_duration_seconds
      ├─> Observe http_request_size_bytes
      └─> Observe http_response_size_bytes

Prometheus
  └─> Scrape http://sidecar:8888/metrics (every 15s)
      └─> Store time series data

Grafana
  └─> Query Prometheus with PromQL
```

## External Dependencies

### Required External Tools

| Tool | Purpose | Protocol | Ports |
|------|---------|----------|-------|
| Grafana Alloy | Telemetry collector and forwarder | OTLP HTTP, Prometheus scrape | 4318 (OTLP), 4317 (gRPC), 12345 (UI) |
| Loki | Log aggregation and storage | HTTP | 3100 |
| Tempo | Distributed tracing backend | OTLP HTTP/gRPC | 3200 (HTTP), 4317 (gRPC), 4318 (HTTP) |
| Prometheus | Metrics storage and querying | HTTP | 9090 |
| Grafana | Visualization dashboard | HTTP | 3000 |

### Alloy Configuration

Alloy acts as the central telemetry hub:

**OTLP Receiver:**
- Receives logs from sidecars via OTLP HTTP
- Receives traces from sidecars via OTLP HTTP

**Processors:**
- Batch processor (reduces network overhead)
- Attributes processor (adds cluster labels)

**Exporters:**
- Loki exporter (logs)
- Tempo exporter (traces)
- Prometheus remote write (metrics)

**Prometheus Scraper:**
- Discovers pods with `prometheus.io/scrape=true` annotation
- Scrapes metrics from sidecar `/metrics` endpoint
- Forwards to Prometheus via remote write

### Integration Points

```
Sidecar → Alloy:
  - OTLP HTTP POST /v1/logs (logs)

Sidecar → Tempo:
  - OTLP HTTP POST /v1/traces (traces)

Sidecar → Controller:
  - HTTP GET /sampling (sampling config on startup)

Alloy → Sidecar:
  - Prometheus scrape GET /metrics (every 15s)

Alloy → Loki:
  - HTTP POST /loki/api/v1/push (logs)

Alloy → Tempo:
  - OTLP HTTP POST /v1/traces (traces)

Alloy → Prometheus:
  - Remote write POST /api/v1/write (metrics)

Grafana → All:
  - PromQL queries to Prometheus
  - LogQL queries to Loki
  - TraceQL queries to Tempo
```

## Distributed Tracing

### W3C Trace Context Propagation

MeshCTL implements W3C Trace Context standard for distributed tracing.

**Headers:**
- `traceparent`: `00-{trace_id}-{span_id}-{flags}`
- `tracestate`: Optional vendor-specific data

**Trace Context Flow:**

```mermaid
sequenceDiagram
    participant Client
    participant Sidecar_A as Sidecar A<br/>(Service A)
    participant App_A as App A
    participant Sidecar_B as Sidecar B<br/>(Service B)
    participant App_B as App B
    participant Tempo

    Client->>Sidecar_A: HTTP Request (no trace headers)
    Note over Sidecar_A: Generate trace_id=T1<br/>Generate span_id=S1<br/>Create span
    Sidecar_A->>App_A: Forward with traceparent:<br/>00-T1-S1-01
    
    Note over App_A: Must propagate<br/>traceparent header<br/>to outbound calls
    
    App_A->>Sidecar_A: Outbound call with traceparent
    Note over Sidecar_A: iptables redirects to :15001
    Sidecar_A->>Sidecar_B: Forward with traceparent:<br/>00-T1-S1-01
    
    Note over Sidecar_B: Extract trace_id=T1<br/>parent=S1<br/>Generate span_id=S2<br/>Create child span
    Sidecar_B->>App_B: Forward with traceparent:<br/>00-T1-S2-01
    
    App_B-->>Sidecar_B: Response
    Note over Sidecar_B: End span S2<br/>Export to Tempo
    Sidecar_B-->>Sidecar_A: Response
    
    Sidecar_A-->>App_A: Response
    App_A-->>Sidecar_A: Response
    Note over Sidecar_A: End span S1<br/>Export to Tempo
    Sidecar_A-->>Client: Response
    
    Sidecar_A->>Tempo: Export span (T1, S1)
    Sidecar_B->>Tempo: Export span (T1, S2, parent=S1)
    
    Note over Tempo: Build trace tree:<br/>T1: S1 → S2
```

### Application Requirements

**Critical:** Applications must propagate trace headers for distributed tracing to work.

**Required headers to propagate:**
- `traceparent`
- `tracestate`
- `x-request-id`

**Example (Go):**
```go
func copyTracingHeaders(from, to *http.Request) {
    headers := []string{"traceparent", "tracestate", "x-request-id"}
    for _, h := range headers {
        if val := from.Header.Get(h); val != "" {
            to.Header.Set(h, val)
        }
    }
}

outReq, _ := http.NewRequestWithContext(r.Context(), "GET", targetURL, nil)
copyTracingHeaders(incomingReq, outReq)
resp, _ := http.DefaultClient.Do(outReq)
```

**Why required:**
- Sidecars operate at TCP layer via iptables
- Cannot automatically correlate which inbound request triggered which outbound call
- Header propagation provides explicit parent-child relationship

### Trace Correlation with Logs

Logs include trace context for correlation:

```json
{
  "traceId": "4bf92f3577b34da6a3ce929d0e0e4736",
  "spanId": "00f067aa0ba902b7",
  "attributes": {
    "http.method": "GET",
    "http.target": "/products",
    "http.status_code": 200
  }
}
```

**In Grafana:**
1. Find trace in Tempo
2. Copy trace ID
3. Query Loki: `{service="myapp"} | json | trace_id="4bf92f3577b34da6a3ce929d0e0e4736"`
4. View all logs for that distributed trace

### Metrics Specification

**Core Metrics:**

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `http_requests_total` | Counter | service, pod, namespace, method, path, status | Total HTTP requests |
| `http_request_duration_seconds` | Histogram | service, pod, namespace, method, path, status | Request duration |
| `http_request_size_bytes` | Histogram | service, pod, namespace, method, path | Request body size |
| `http_response_size_bytes` | Histogram | service, pod, namespace, method, path, status | Response body size |
| `http_errors_total` | Counter | service, pod, namespace, status_family | HTTP errors (4xx, 5xx) |

**Histogram Buckets:**
- Duration: `.001, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10` seconds
- Size: Exponential buckets starting at 100 bytes

### Log Sampling

**Purpose:** Reduce log volume in high-traffic services while maintaining observability

**Architecture:**
- Controller serves sampling configuration via HTTP API
- Sidecars fetch configuration on startup
- Sampling decisions made locally in each sidecar

**Sampling Decision Flow:**
```
1. Sidecar starts
   └─> HTTP GET http://controller:20250/sampling

2. Controller responds with configuration
   └─> Global defaults + service-specific + route-specific rules

3. Sidecar builds sampling rules
   └─> Route patterns, method filters, sampling rates

4. For each request:
   └─> Match against rules (route → service → global)
   └─> Random sampling decision: rand() < sample_rate
   └─> If sampled out: skip log export, keep metrics and traces
```

**Sampling Resolution Priority:**
1. Route-specific rate (highest priority)
2. Service-specific rate
3. Global default rate (lowest priority)

**Example Configuration:**
```yaml
defaults:
  enabled: true
  sample_rate: 0.1        # 10% of all requests

services:
  - name: dummyjson
    sample_rate: 0.05      # 5% for this service (overrides global)
    routes:
      - path: "/products/*"
        methods: ["GET"]
        sample_rate: 0.5   # 50% for this route (overrides service)
```

**Result:**
- `/products/123` GET on dummyjson: 50% sampled (route rule)
- `/users/456` POST on dummyjson: 5% sampled (service rule)
- Any request on other services: 10% sampled (global rule)

**Impact:**
- Reduces log storage by 90% overall
- Maintains 50% visibility for critical endpoints
- All traces and metrics remain complete (sampling only affects logs)

**Dynamic Updates:**
Currently requires sidecar restart to pick up new configuration. Future enhancement: periodic polling or push-based updates.