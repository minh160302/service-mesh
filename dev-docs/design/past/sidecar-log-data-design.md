# Sidecar Log Storage Design Document

## Purpose

This project builds a lightweight, Istio-inspired service mesh for Kubernetes that provides simple routing, canary rollout support, and observability without Istio’s complexity.

Each pod includes an Envoy sidecar proxy to handle traffic routing and export metrics. A Go-based control plane manages CRDs, generates routing configs, and distributes them to sidecars.

The scope of this document is **observability logs**: ensuring sidecar-emitted logs are stored in a centralized MySQL datastore (Aiven) and can be queried in Grafana without entering pods.

---

## Goals

- Centralize Envoy sidecar and wrapper logs in a managed MySQL database.
- Follow **OpenTelemetry (OTel)** log schema for compatibility with metrics/traces.
- Enable fast querying by service, namespace, pod, route, status, and time.
- Provide **Grafana-ready views** for dashboards and queries.
- Use **hosted MySQL (Aiven)** to avoid running a database inside Kubernetes.

---

## Why This Design (with Alternatives)

We considered several options for storing and querying sidecar logs:

| Option                          | Pros                                                         | Cons                                                         | Decision      |
| ------------------------------- | ------------------------------------------------------------ | ------------------------------------------------------------ |---------------|
| **Run MySQL inside Kubernetes** | - Familiar SQL<br>- Tight integration with cluster<br>- No vendor lock-in | - Extra operational overhead (backups, HA, upgrades)<br>- Eats cluster resources<br>- More points of failure | [X] Not chosen |
| **Elasticsearch / OpenSearch**  | - Powerful full-text search<br>- Rich ecosystem for logs (Kibana) | - Heavy operational cost<br>- Requires dedicated nodes/storage<br>- Overkill for our log volume | [X] Not chosen  |
| **Prometheus / Loki**           | - Already part of observability stack<br>- Good for metrics/logs integration | - Not SQL<br>- Harder to run ad-hoc joins with service metadata<br>- Limited flexibility in queries | [X] Not chosen  |
| **Hosted MySQL (Aiven)**        | - No ops overhead (managed service)<br>- Secure by default (TLS)<br>- Works with Grafana<br>- Flexible JSON + SQL queries<br>- Simple to get started | - Less specialized than ELK<br>- Scaling beyond certain log volume may need sharding/partitioning |  **Chosen**   |

**Conclusion:** For our current needs (lightweight service mesh logs, SQL queries, Grafana integration), **Hosted MySQL (Aiven)** is the best tradeoff between simplicity, flexibility, and maintainability. As volume grows, we can reevaluate more specialized log stores.

---

## Detailed Flow

![Flow Diagram](../assets/DatastoreFlow.png)

### Request/Response flow (runtime)

1. A client calls your service.
2. Envoy sidecar receives the request, forwards it to app.
3. App returns a response; Envoy sends it back to the client.
4. Wrapper logger records two small log events:
    - incoming (request arrived)
    - outgoing (response sent, includes duration_ms)
5. Wrapper writes those logs to Aiven MySQL using a DSN.

With this flow, there is no need to `kubectl exec` into the pod to see logs.

### Config flow (control plane → sidecars)

1. Define simple routing/rollout policies as CRDs.
2. Go control plane converts those into Envoy configs.
3. It pushes configs to each sidecar so traffic behaves as desired.

This is parallel to logging; it’s how traffic rules show up at the sidecar.

---

## Schema Overview

### Table: `logs_otel`

- **Timestamps**: `ts`, `observed_ts`
- **Severity**: `severity_text`, `severity_number`
- **Body (JSON)**: free-form log body (`message`, `wrapper: incoming|outgoing`, `duration_ms`, `version`)
- **Attributes (JSON)**: request/response details (`http.method`, `http.route`, `http.status_code`, etc.)
- **Resource Attributes (JSON)**: pod/service identity (`service.name`, `k8s.pod.name`, `k8s.namespace.name`, etc.)
- **Trace/Span IDs**: `trace_id`, `span_id` (binary) for trace correlation
- **Generated Columns**: extracted from JSON for fast filtering (`service_name`, `pod_name`, `http_method`, `http_status`, etc.)
- **Indexes**: on timestamps, service, pod, severity, http fields, and trace_id

### View: `v_logs_flat`

- Friendly projection exposing the most important fields (`service_name`, `http_method`, `http_status`, `body_text`) as simple columns.
- Useful for Grafana dashboards.

---

## Init Script

File: `init.sql`

- Creates database `meshlogs`
- Creates `logs_otel` table and `v_logs_flat` view
- Inserts sample rows for two services (`orders`, `payments`)

Usage:

```bash
mysql -h <HOST> -u <USER> -p < init.sql
```

---

## How to Connect to the Database

When using the hosted MySQL instance (Aiven), you will need:

- **Host**: `<HOST>` (from Aiven console)
- **Port**: `<PORT>` (default is 21209 on Aiven)
- **User**: `avnadmin` (or another user created for ingestion)
- **Password**: `<PASSWORD>` (from Aiven console)
- **Database**: `defaultdb` (we create `meshlogs` inside it)

### Connect with MySQL CLI

```bash
mysql   --user=avnadmin   --password   --host=<HOST>   --port=<PORT>   defaultdb
```

Enter the password when prompted. Then:

```sql
USE meshlogs;
SHOW TABLES;
SELECT * FROM v_logs_flat ORDER BY ts DESC LIMIT 5;
```

### For Applications / Wrapper (DSN format)

Example DSN (Go MySQL driver `go-sql-driver/mysql`):

```
avnadmin:<PASSWORD>@tcp(<HOST>:<PORT>)/meshlogs?parseTime=true&tls=true
```

- Use `parseTime=true` to correctly map timestamps.
- Use `tls=true` to enforce TLS with Aiven.
- Store this DSN in a Kubernetes Secret and mount as `LOG_DSN`.

---

## Smoke Test Script

File: `smoke_test.sql`

Validates schema by:

- Checking table/view existence
- Inserting manual test rows (service `hello`)
- Inserting error row with trace/span IDs
- Running example queries (error count, route leaderboard)

Usage:

```bash
mysql -h <HOST> -u <USER> -p < smoke_test.sql
```

---

## Example Queries

- Latest logs:

```sql
SELECT * FROM v_logs_flat ORDER BY ts DESC LIMIT 10;
```

- Errors in last hour:

```sql
SELECT COUNT(*) FROM v_logs_flat
WHERE severity_text IN ('ERROR','FATAL')
  AND ts >= (UTC_TIMESTAMP(6) - INTERVAL 1 HOUR);
```

- Top routes in last day:

```sql
SELECT http_route, COUNT(*) AS total
FROM v_logs_flat
WHERE ts >= (UTC_TIMESTAMP(6) - INTERVAL 1 DAY)
GROUP BY http_route
ORDER BY total DESC;
```

---

## Retention & Maintenance (Optional)

Enable purge of old logs:

```sql
SET GLOBAL event_scheduler = ON;
CREATE EVENT ev_purge_old_logs
ON SCHEDULE EVERY 1 DAY
DO DELETE FROM logs_otel
WHERE ts < (UTC_TIMESTAMP(6) - INTERVAL 14 DAY);
```

Add extra indexes for performance if needed:

```sql
CREATE INDEX idx_service_route_ts ON logs_otel (service_name, http_route, ts);
CREATE INDEX idx_severity_ts ON logs_otel (severity_text, ts);
```

---

## Security

- Use **least-privilege** DB user for ingestion (`INSERT`, `SELECT` only).
- Store credentials in Kubernetes Secrets (later when wrapper integration is ready).
- Use TLS to connect to Aiven MySQL.

---

## Operations

- Rotate DB credentials → update Kubernetes Secret → restart wrappers.
- Tune retention interval as needed.
- Add new generated columns if you want to filter on new attributes.

---

## Conclusion

This schema and `init.sql` provide a **production-ready datastore** for sidecar logs, fulfilling all project and issue requirements:

- Schema
- init.sql with sample data
- Hosted MySQL usage

The system supports both ingestion (via wrapper/sidecars) and querying (via Grafana/MySQL) and sets a foundation for observability without running a DB in-cluster.