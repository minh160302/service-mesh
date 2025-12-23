# Technology Stack

## Core Components

### Sidecar Proxy
- **Language:** Go 1.21+
- **Framework:** Gin (HTTP server)
- **Observability:** OpenTelemetry SDK
- **Metrics:** Prometheus client library

**Rationale:** Go provides native Kubernetes integration and excellent concurrency support for handling high-throughput HTTP proxying.

### Controller
- **Language:** Go 1.21+
- **Framework:** Gin (HTTP server)
- **Configuration:** YAML parsing with goccy/go-yaml

**Rationale:** Consistent technology stack with sidecar, simple HTTP API for configuration serving.

### Observability Stack
- **Grafana Alloy:** OpenTelemetry collector and Prometheus scraper
- **Loki:** Log aggregation and storage
- **Tempo:** Distributed tracing backend
- **Prometheus:** Time-series metrics storage
- **Grafana:** Unified visualization dashboard

**Rationale:** Industry-standard open-source observability tools with native support for OpenTelemetry protocols.

## Protocols

### OpenTelemetry Protocol (OTLP)
- Used for logs and traces
- HTTP/JSON format
- Industry standard for telemetry data

### W3C Trace Context
- Standard for distributed trace propagation
- Header-based correlation across services

### Prometheus
- Pull-based metrics collection
- PromQL for querying time-series data

## Deployment

### Kubernetes
- Container orchestration
- Native service discovery
- Pod-level sidecar injection
- iptables for transparent traffic interception

**Rationale:** Industry standard, extensive ecosystem, built-in service mesh primitives.

## Key Dependencies

**Sidecar:**
```
github.com/gin-gonic/gin
github.com/prometheus/client_golang
go.opentelemetry.io/otel
go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp
```

**Controller:**
```
github.com/gin-gonic/gin
github.com/goccy/go-yaml
```