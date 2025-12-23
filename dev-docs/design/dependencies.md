# External Dependencies

## Observability Stack

| Tool | Version | Purpose | Protocol | Ports | Configuration |
|------|---------|---------|----------|-------|---------------|
| Grafana Alloy | latest | Telemetry collector and forwarder | OTLP HTTP/gRPC, Prometheus scrape | 4318 (OTLP HTTP), 4317 (OTLP gRPC), 12345 (UI) | `deploy/k8s/alloy/` |
| Loki | 3.0.0 | Log aggregation and storage | HTTP | 3100 | `deploy/k8s/tracing.yaml` |
| Tempo | latest | Distributed tracing backend | OTLP HTTP/gRPC, HTTP API | 3200 (HTTP), 4317 (gRPC), 4318 (HTTP) | `deploy/k8s/tracing.yaml` |
| Prometheus | latest | Time-series metrics storage | HTTP, Remote Write | 9090 | `deploy/k8s/prometheus-grafana.yaml` |
| Grafana | latest | Visualization and dashboards | HTTP | 3000 | `deploy/k8s/prometheus-grafana.yaml` |

## Infrastructure

| Tool | Version | Purpose | Required For |
|------|---------|---------|--------------|
| Kubernetes | 1.24+ | Container orchestration | All deployments |
| Helm | 3.x | Kubernetes package manager | Alloy deployment |
| Docker | latest | Container runtime | Minikube, image building |
| kubectl | latest | Kubernetes CLI | Deployment and management |
| Minikube | latest | Local Kubernetes cluster | Development and testing |

## Go Libraries - Sidecar

| Package | Version | Purpose |
|---------|---------|---------|
| github.com/gin-gonic/gin | v1.10.0 | HTTP server and routing |
| github.com/prometheus/client_golang | v1.20.5 | Prometheus metrics |
| go.opentelemetry.io/otel | v1.32.0 | OpenTelemetry SDK |
| go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp | v1.32.0 | OTLP trace export |
| go.opentelemetry.io/otel/sdk/trace | v1.32.0 | Trace provider |
| go.opentelemetry.io/otel/propagation | v1.32.0 | W3C trace context |
| github.com/joho/godotenv | v1.5.1 | Environment variables |

## Go Libraries - Controller

| Package | Version | Purpose |
|---------|---------|---------|
| github.com/gin-gonic/gin | v1.10.0 | HTTP server and routing |
| github.com/goccy/go-yaml | v1.15.13 | YAML parsing |

## Container Images

| Image | Registry | Purpose |
|-------|----------|---------|
| grafana/alloy | Docker Hub | Telemetry collector |
| grafana/loki | Docker Hub | Log storage |
| grafana/tempo | Docker Hub | Trace storage |
| prom/prometheus | Docker Hub | Metrics storage |
| grafana/grafana | Docker Hub | Visualization |
| alpine | Docker Hub | Init container (iptables) |

## Network Dependencies

| Source | Destination | Protocol | Port | Purpose |
|--------|-------------|----------|------|---------|
| Sidecar | Alloy | HTTP | 4318 | OTLP logs |
| Sidecar | Tempo | HTTP | 4318 | OTLP traces |
| Sidecar | Controller | HTTP | 20250 | Sampling config |
| Alloy | Sidecar | HTTP | 8888 | Metrics scrape |
| Alloy | Loki | HTTP | 3100 | Log forwarding |
| Alloy | Tempo | HTTP | 4318 | Trace forwarding |
| Alloy | Prometheus | HTTP | 9090 | Metrics remote write |
| Grafana | Prometheus | HTTP | 9090 | Metrics queries |
| Grafana | Loki | HTTP | 3100 | Log queries |
| Grafana | Tempo | HTTP | 3200 | Trace queries |