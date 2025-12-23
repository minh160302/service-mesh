# Mechctl Service Mesh — Project Requirements (Current Version)

**Last Updated:** Week 6  
**Team Focus:** Wrapper (logging middleware), OpenTelemetry integration, Prometheus / Grafana metrics, multi-pod observability.

---

## 1. Overview

Mechctl is a **lightweight, Kubernetes-native service mesh** focusing on observability and log tracing.  
It provides a sidecar proxy (implemented in Go) that wraps around client applications to capture incoming / outgoing HTTP traffic, generate standardized OpenTelemetry-compatible logs, and export metrics to Prometheus → Grafana dashboards.

The design aims for an MVP-ready demo with the following goals:

- Log and trace all HTTP requests / responses automatically.  
- Record essential metrics (counts, latency, sizes, error rate).  
- Store data in a centralized data store.  
- Visualize metrics and traces in Grafana.  

---

## 2. Basic Tasks (MVP)

1. **Wrapper (Milestone)**
   - Capture **incoming / outgoing HTTP** requests and responses.
   - Attach **accurate timestamps** (request start → response end).
   - Assign and propagate a **unique Request / Trace ID**.

2. **Logging**
   - Follow the **OpenTelemetry Specification (OTLP)** for structured logs.  
   - Log API requests, arguments, responses, and exceptions.  
   - Support trace correlation (`trace_id`, `span_id`, etc.).  
   - Store logs as JSON (key-value pairs, open-ended schema).

3. **Metrics**
   - Export base metrics using **Prometheus**; visualize with **Grafana**.  
   - Integrate through Grafana Alloy for unified view (logs + metrics).

4. **Data Store**
   - Determine where logs / metrics / traces are stored.  
   - Avoid duplicating Grafana setup; reuse Kubernetes-native metrics.

---

## 3. Metrics Specification

### 3.1 Core (Required)

| Metric | Description | Example / Notes |
|---------|--------------|----------------|
| **Count** | Number of requests handled | per API endpoint |
| **Start / End Timestamp** | Incoming → Outgoing request time | used for latency/duration |
| **Error Rate** | % of failed requests | per status code |
| **Request Size** | Bytes received | parsed from request body |
| **Response Size** | Bytes sent | captured by response writer |

### 3.2 Pod-Level Metrics
- CPU, Memory, Network, Disk (collected via k8s labels)
- Service fleet labeling → aggregate per deployment
- Avoid redundancy by leveraging existing K8s metrics

---

## 4. Logs & Tracing

### 4.1 Service Logs
- **Application Logging:** user-level events, OpenTelemetry-formatted JSON, forwarded to Alloy.  
- **Service Logging:** system-level framework logs (gin / middleware).

### 4.2 Tracing Logic
- Every request generates a **Trace ID** and **Span IDs**.  
- Each hop (service → sidecar → destination) appends span info.  
- Logs correlate via Trace ID for end-to-end debugging.  

**Debug workflow:**
1. Find trace ID for failing request.  
2. Retrieve related log slice via Trace ID.  
3. Examine spans to locate root cause.

---

## 5. Multi-Pod / Instance Support
- Label logs and metrics by **service fleet** and **pod instance**.  
- Each pod exports data independently but with shared trace context.  
- Support horizontal scaling of sidecars.

---

## 6. Demo / Metrics Comparison
For the upcoming demo:
- Show metric comparison between two APIs (e.g., `/ping` vs `/echo`).  
- Use **Counter** metric initialized at 0 to compare incoming requests.  
- Demonstrate **timestamp** accuracy.  
- Present data in **Grafana dashboard** (latency, count, error rate).

---

## 7. Stretch Goals

1. **Sampling of Logs:** configurable % of traffic to log.  
2. **Traffic Control:**  
   - Split traffic between service versions (A/B testing).  
3. **Deployment Modes:**  
   - **Canary**, **Blue-Green**, **Shadow** (mirror traffic for QA).  
4. **CRD Integration (Future):**  
   - Add `RouteRule` CRD for routing configuration.  
   - Mutating / validating webhooks and ConfigMap delivery.  

---

## 8. TODO Summary

| Category | Tasks |
|-----------|-------|
| **Logging** | Implement OTLP log schema; enable trace IDs; add OTLP exporter to Alloy |
| **Metrics** | Integrate basic 5 metrics + pod resources; validate via Prometheus |
| **Tracing** | Generate unique trace & span IDs; visualize traces in Grafana |
| **Demo Prep** | Two-API comparison; show metrics, logs, and traces |
| **Stretch** | Log sampling, traffic control, canary/shadow deployments |

---