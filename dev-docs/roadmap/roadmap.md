# Roadmap

## MVP
- Request/response logging with OpenTelemetry format
- Core Prometheus metrics (count, latency, size, errors)
- Trace ID generation and propagation
- Multi-pod support with fleet labeling
- Grafana visualization
- Full span export to Tempo
- Collect application logs from sidecar
- Collect application metrics from sidecar
- Log sampling and retention configuration

## Stretch Goals
- Traffic-control features (routing, retries, fault injection)
- Canary and blue-green deployment patterns
- CRDs for routing and telemetry rules
- A/B testing support
- Traffic splitting between service versions
- Mutating/validating webhooks
- ConfigMap-based dynamic configuration
