# 1. Introduction

## 1.1 Purpose

Build a **lightweight**, **Istio-inspired** service mesh for Kubernetes 
that provides the *core developer needs*—simple routing, canary rollout support, 
and observability—without the full complexity of Istio. 
Each pod gets an Envoy sidecar proxy to handle traffic routing and export metrics. 
A Go-based control plane manages Custom Resource Definitions(CRDs), 
generates routing configs, and distributes them to sidecars.

## 1.2 Scope

**Included (Minimum Viable Product / MVP):**

- One **CRD** (`RouteRule`)** for routing and weighted traffic split.
- Mutating admission webhook for Envoy sidecar injection.
- Controller that watches CRDs and EndpointSlice, compiles configs, and distributes them.
- Config delivery via ConfigMap volume/file-watcher (**MVP**) with optional gRPC streaming (**stretch**).
- Observability with Prometheus metrics and Grafana dashboards.
- Validation via CRD schema + CEL rules + controller `status.conditions`.

**Stretch Goals:**

- Additional CRDs (`Destination`, `Telemetry`) inspired by Istio.
- Validating webhook for admission-time checks.
- gRPC streaming config server (xDS-lite).
- Advanced routing (header/regex).
- Tracing (OTel → Jaeger/Tempo).
- Circuit breaking / outlier detection.
- Developer CLI (`meshctl`) with dry-run validation.

**Not included:**

- mTLS/CA or security features.
- Gateways/ingress.
- Multi-cluster support.
- Rate limiting, plugin systems, or custom UIs.

## 1.3 Goals and non-goals

**Goals:**
- Declarative routing with a simple CRD.
- Canary/blue-green rollout support.
- Live config updates without restarts.
- Built-in telemetry: request volume, latency, error rate.

**Non-Goals:**
- Full Istio API surface (VirtualService, Destination, Telemetry in MVP).
- Security and policy enforcement.
- Complex rate limiting or plugin system.
- A custom UI (Grafana dashboards are sufficient).

# 2. System Overview

## 2.1 High-Level Description

Operators define routing rules using the **`RouteRule` CRD**. The controller 
watches both `RouteRule` objects and Kubernetes `EndpointSlice` resources to 
resolve endpoints and build routing configs. These configs are distributed to 
Envoy sidecars, which apply them without restarting. Sidecars expose Prometheus 
metrics for observability, and Grafana provides dashboards.

Validation is handled through CRD schema + CEL rules (to enforce invariants 
such as weights summing to 100) and controller `status.conditions` for richer 
error messages. A validating webhook is left as a stretch feature.

## 2.2 Key Features (MVP)

- HTTP/1.1 and HTTP/2 (gRPC) routing.
- Weighted routing for canary/blue-green deployments.
- Optional timeouts and retries.
- Config updates delivered via ConfigMap/file watcher.
- Metrics: RPS, latency (p50/p95/p99), error rate.

### 2.3 Stretch Features

- Additional CRDs:
  - **`Destination`** (endpoint subsets by labels, connection/outlier settings).
  - **`Telemetry`** (scrape settings, trace sampling).
- Validating webhook with admission-time checks.
- gRPC config streaming.
- Regex/header-based routing.
- Circuit breaking and outlier detection.
- Distributed tracing (OTel).
- Developer CLI (`meshctl`) with dry-run validation.

# 3. Architectural Components

## Diagram

![](../assets/arch.png)

**Components:**

**Sidecar (Envoy per pod)**

- Injected via mutating webhook (namespace opt-in via label, e.g., `meshctl=enabled`).
- Listens on local ports, applies routing rules.
- Exposes Prometheus metrics.
- Optional: tracing spans to OTel Collector.

**CRD: `RouteRule` (MVP)**

- Defines routing policies (host, matchers, weighted subsets, optional retries/timeouts). ([Ref](https://istio.io/latest/docs/reference/config/networking/virtual-service/))

Example:

```yaml
apiVersion: mesh.io/v1
kind: RouteRule
metadata:
  name: reviews-routing
spec:
  host: reviews.default.svc.cluster.local
  match:
    pathPrefix: "/api"
    headers:
      X-Canary: "true"      # optional
  routes:
    - subset: stable
      weight: 80
    - subset: canary
      weight: 20
  policy:
    timeoutMs: 2000
    retries: 2
```

**CRDs: `Destination`, `Telemetry` (Stretch)**

- **Destination:** endpoint subsets by labels; simple connection/outlier settings. ([Ref](https://istio.io/latest/docs/reference/config/networking/destination-rule/))
- **Telemetry:** scrape settings, labels, trace sampling (minimal). ([Ref](https://istio.io/latest/docs/reference/config/telemetry))

**Mutating Webhook** ([Ref](https://istio.io/latest/docs/setup/additional-setup/sidecar-injection/))

- Injects Envoy container and config mount.
- Controlled by namespace label (e.g., `meshctl=enabled`).

**Controller**

- Watches `RouteRule` + `EndpointSlice`.
- Builds Envoy config (clusters, listeners, routes).
- Writes config to ConfigMaps (MVP).
- Optional: streams configs via gRPC (stretch).
- Sets `status.conditions` on invalid configs.

**Validation**

- CRD schema and CEL rules catch most errors at apply time.
- Controller writes detailed errors into `status.conditions`.
- Validating webhook = **stretch only**.

**Observability**

- Prometheus scrapes Envoy metrics.
- Grafana dashboards visualize request volume, latency, and error rate.
- Optional: traces exported to Jaeger/Tempo.

## 4. MVP vs Stretch: CRDs

| Area                 | MVP                                                         | Stretch                                             |
| -------------------- | ----------------------------------------------------------- | --------------------------------------------------- |
| Routing CRD          | **RouteRule** (host, matchers, weights, timeouts/retries)   | —                                                   |
| Endpoint subsets     | (Simple: label selectors embedded or inferred from Service) | **Destination** CRD for subsets/outlier settings    |
| Telemetry config     | Use Envoy defaults + scrape annotations                     | **Telemetry** CRD for sampling/scrape customization |
| Admission validation | Schema + CEL + controller conditions                        | Validating Webhook                                  |

---

## 5. Milestone Plan (6 Weeks)

**Week 1**

- Repo setup (Go + Kubebuilder).
- Define `RouteRule` CRD with schema + CEL rules.
- Deploy Prometheus + Grafana via Helm.
- Sample app for testing.

**Week 2**

- Implement mutating webhook for Envoy injection.
- Controller skeleton: watch `RouteRule` + `EndpointSlice`.
- Generate basic Envoy config (single route, single cluster).

**Week 3**

- Config delivery via ConfigMap/file watcher.
- Validate Envoy hot-reloads without restart.
- Prometheus scrapes Envoy metrics.

**Week 4**

- Weighted routing (canary/stable split).
- Add optional timeouts/retries.
- Grafana dashboard (latency, error rate).

**Week 5**

- Add path/header matchers.
- Controller sets `status.conditions` for invalid configs.
- Polish Helm chart and RBAC.

**Week 6**

- Stretch pick (one): Validating webhook **or** gRPC config streaming **or** Destination/Telemetry CRDs.
- Integration testing and final docs/demo.

---

## 6. Collaboration Plan (2 Students)

**Student A — Control Plane**

- Owns `RouteRule` CRD + schema/CEL validation.
- Builds controller reconciler logic.
- Handles EndpointSlice watching + config compilation.
- Implements config distribution (ConfigMap, later gRPC).

**Student B — Data Plane & Observability**

- Implements mutating webhook for Envoy injection.
- Works on Envoy bootstrap/config integration.
- Sets up Prometheus + Grafana, builds default dashboards.
- Handles observability (metrics, optional tracing).

**Shared**

- gRPC ConfigService (if implemented).
- Stretch CRDs (`Destination`, `Telemetry`).
- Testing (unit + e2e on kind cluster).
- Documentation + final demo.

**Workflow**

- Define CRD schema and (if used) `.proto` interfaces early → unblock parallel dev.
- Daily sync (10–15 min) and pair on integration milestones (Weeks 3, 5, 6).