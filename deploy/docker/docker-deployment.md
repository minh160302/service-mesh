# Docker Auto Deployment(RECOMMEND)

```bash
# go to scripts folder
cd scripts

# make scripts excutable
chmod +x docker-deploy.sh 
chmod +x docker-cleanup.sh 

# run the deploy script, this will automatically open Grafana UI
./docker-deploy.sh

# run the traffic generation script to test and verify (Error generation here)
chmod +x docker-traffic.sh
./docker-traffic.sh

# login into Grafana UI and wait for all the data avaliable

# Cleanup
./docker-cleanup.sh 
```



# Manual Docker Deployment

## Sidcar Docker Build Steps

```bash
# Step 1 cd to correct sidcar path, the following is from repo root
cd meshctl

# Step 2 docker build
docker build -t emelina/meshctl-sidecar:latest .
# Or
docker build -t minh160302/meshctl-sidecar:latest .

# Step 3 push docker image (first make sure docker login)
docker push emelina/meshctl-sidecar:latest
# Or
docker push minh160302/meshctl-sidecar:latest

# Optional: tag version
docker tag emelina/meshctl-sidecar:latest emelina/meshctl-sidecar:v1.0.0
docker push emelina/meshctl-sidecar:v1.0.0
docker push emelina/meshctl-sidecar:latest
```



## Docker Verification Steps

```bash
# Step 1 cd to correct docker path, the following is from repo root
cd setup/docker

# Step 2 Clean up previous attempt
docker-compose down -v

# Step 3 Start fresh
docker-compose up -d

# Step 4 Check status for all healthy & UP
docker-compose ps

# Step 5 View logs
docker-compose logs -f

# Step 6 Verify Everything
# Check sidecar health
curl http://localhost:8888/health
# Check Prometheus
curl http://localhost:9090/-/ready
# Check Loki
curl http://localhost:3100/ready
# Check Alloy
curl http://localhost:12345/ready
# Open Grafana
open http://localhost:3000
# Login: admin / admin
```



## Scripts to use

### Test Everything at Once

```bash
# Test all endpoints
echo "=== Testing All Services ==="

echo -e "\n1. Sidecar Health:"
curl -s http://localhost:8888/health | jq '.' || curl -s http://localhost:8888/health

echo -e "\n2. Prometheus:"
curl -s http://localhost:9090/-/ready

echo -e "\n3. Loki:"
curl -s http://localhost:3100/ready

echo -e "\n4. Alloy:"
curl -s http://localhost:12345/ready

echo -e "\n5. Grafana:"
curl -s http://localhost:3000/api/health | jq '.' || curl -s http://localhost:3000/api/health

echo -e "\n6. Tempo:"
curl -s http://localhost:3200/ready
```



### Traffic Generation

go to scripts and run `traffic-generation.sh`

```bash
#!/bin/bash

echo "=========================================="
echo "Meshctl Observability Stack - Traffic Generator"
echo "=========================================="
echo ""

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Function to print section headers
print_section() {
    echo ""
    echo -e "${GREEN}==> $1${NC}"
    echo ""
}

# Function to print info
print_info() {
    echo -e "${YELLOW}    $1${NC}"
}

# 1. Health Check Traffic (for metrics testing)
print_section "1. Generating Health Check Traffic"
print_info "Sending 20 health check requests..."
for i in {1..20}; do
  curl -s http://localhost:8888/health > /dev/null
  echo "    Health check $i/20 sent"
  sleep 0.1
done

# 2. API Proxy Traffic (main functionality)
print_section "2. Generating API Proxy Traffic"
print_info "Sending 30 proxied API requests..."
for i in {1..30}; do
  response=$(curl -s http://localhost:8888/api/test)
  echo "    API request $i/30: $response"
  sleep 0.1
done

# 3. Different Endpoints (for path-based metrics)
print_section "3. Testing Multiple Endpoints"
print_info "Testing readiness endpoint..."
for i in {1..10}; do
  curl -s http://localhost:8888/readyz > /dev/null
  echo "    Readiness check $i/10 sent"
  sleep 0.1
done

print_info "Testing liveness endpoint..."
for i in {1..10}; do
  curl -s http://localhost:8888/healthz > /dev/null
  echo "    Liveness check $i/10 sent"
  sleep 0.1
done

# 4. Generate 404 Errors (for error rate testing)
print_section "4. Generating 404 Errors"
print_info "Creating client errors for error rate metrics..."
for i in {1..10}; do
  curl -s http://localhost:8888/does-not-exist > /dev/null
  echo "    404 error $i/10 generated"
  sleep 0.1
done

# 5. Invalid API endpoints (more 404s)
print_section "5. Generating API 404 Errors"
print_info "Testing non-existent API endpoints..."
for i in {1..5}; do
  curl -s http://localhost:8888/api/invalid-endpoint > /dev/null
  echo "    API 404 error $i/5 generated"
  sleep 0.1
done

# 6. Burst Traffic (for latency testing)
print_section "6. Generating Burst Traffic"
print_info "Sending 50 concurrent requests..."
for i in {1..50}; do
  curl -s http://localhost:8888/api/test > /dev/null &
done
wait
echo "    All 50 burst requests completed"

# 7. Mixed Traffic Pattern (realistic scenario)
print_section "7. Generating Mixed Traffic Pattern"
print_info "Simulating realistic usage with mixed endpoints..."
for i in {1..20}; do
  # Random endpoint selection
  case $((i % 5)) in
    0)
      curl -s http://localhost:8888/health > /dev/null
      echo "    Mixed traffic $i/20: health"
      ;;
    1)
      curl -s http://localhost:8888/api/test > /dev/null
      echo "    Mixed traffic $i/20: api/test"
      ;;
    2)
      curl -s http://localhost:8888/readyz > /dev/null
      echo "    Mixed traffic $i/20: readyz"
      ;;
    3)
      curl -s http://localhost:8888/healthz > /dev/null
      echo "    Mixed traffic $i/20: healthz"
      ;;
    4)
      curl -s http://localhost:8888/invalid > /dev/null
      echo "    Mixed traffic $i/20: invalid (404)"
      ;;
  esac
  sleep 0.2
done

# 8. Slow Requests (for latency percentile testing)
print_section "8. Generating Slow Requests"
print_info "Testing with sequential requests to measure latency..."
for i in {1..15}; do
  start=$(date +%s%N)
  curl -s http://localhost:8888/api/test > /dev/null
  end=$(date +%s%N)
  duration=$(( (end - start) / 1000000 ))
  echo "    Request $i/15: ${duration}ms"
  sleep 0.5
done

# 9. Wait for log processing
print_section "9. Waiting for Log Processing"
print_info "Waiting 10 seconds for logs to be ingested by Loki..."
sleep 10

# 10. Summary and verification
print_section "10. Traffic Generation Complete!"
echo ""
echo -e "${GREEN}Summary:${NC}"
echo "  - Total health checks: 20"
echo "  - Total API requests: 30"
echo "  - Readiness checks: 10"
echo "  - Liveness checks: 10"
echo "  - 404 errors generated: 15"
echo "  - Burst requests: 50"
echo "  - Mixed traffic requests: 20"
echo "  - Slow requests: 15"
echo "  - Total requests: ~170"
echo ""
echo -e "${YELLOW}Next Steps:${NC}"
echo "  1. Check Prometheus metrics:"
echo "     http://localhost:9090/graph"
echo "     Query: http_requests_total{service=\"meshctl\"}"
echo ""
echo "  2. Check Loki logs:"
echo "     http://localhost:3000/explore"
echo "     Query: {service_name=\"meshctl\"}"
echo ""
echo "  3. View Grafana Dashboard:"
echo "     http://localhost:3000/d/meshctl-overview"
echo ""
echo "  4. Check current metrics summary:"
echo ""

# Quick metrics check
print_info "Current Metrics:"
total_requests=$(curl -s 'http://localhost:9090/api/v1/query?query=sum(http_requests_total{service="meshctl"})' | grep -o '"value":\[[^]]*\]' | grep -o '[0-9]\+' | tail -1)
echo "     Total requests in Prometheus: $total_requests"

total_logs=$(curl -G -s "http://localhost:3100/loki/api/v1/query_range" \
  --data-urlencode 'query={service_name="meshctl"}' \
  --data-urlencode 'limit=5000' | grep -o '"values":\[\[' | wc -l)
echo "     Total logs in Loki: $total_logs"

echo ""
echo -e "${GREEN}✓ Traffic generation complete!${NC}"
echo ""
```



## Check Metrics

```bash
# View sidecar metrics
curl -s http://localhost:8888/metrics | grep -E "traffic_total|http_requests_total"

# Should show something like:
# traffic_total{direction="inbound",namespace="default",pod="sidecar-proxy-local",service="meshctl"} 20
```



## Check Prometheus Has Scraped Metrics

```bash
echo -e "\n=== Querying Prometheus ==="
curl -s 'http://localhost:9090/api/v1/query?query=traffic_total' | jq '.data.result[0].value'
```



### Check Logs in Loki

```bash
echo -e "\n=== Checking Logs in Loki by Job==="
curl -G -s "http://localhost:3100/loki/api/v1/query_range" \
  --data-urlencode 'query={job="dummyjson"}' \
  --data-urlencode 'limit=10' | jq '.data.result[0].values | length'

# or
echo -e "\n=== Checking Logs in Loki by service name==="
curl -G -s "http://localhost:3100/loki/api/v1/query_range" \
  --data-urlencode 'query={service_name="meshctl-sidecar"}' \
  --data-urlencode 'limit=10' | jq '.data.result[0].values | length'

# Should return a number > 0 (number of log streams)
```



### Grafana Dashboard Check

```bash
# Open Grafana
open http://localhost:3000

# Or visit: http://localhost:3000
# Login: admin / admin
```

#### Navigate to Dashboard:

1. Click **Dashboards** (left menu, 4 squares icon) ==> Click **Meshctl Service Mesh Dashboard**, Verify **Dashboard** Panels

​	a. **Request Rate by Path** - Line chart showing req/sec per endpoint

​	b. **Request Latency (p50 & p95)** - Latency percentiles

​	c. **Error Rate** - Gauge showing error percentage

​	d.  **Total Requests** - Bar chart of request volume

​	e. **Request/Response Size** - Size histograms

​	f.  **Total Requests** - Stat panel with total count

​	g.  **Last Request Time** - When last request occurred

​	h.  **Traffic Distribution by Pod** - Donut chart

​	i. **Request Logs** - Live log stream from Loki

2. Verify **Data Sources**: Go to **☰ Menu → Connections → Data sources**

    - **Prometheus** - Click "Test" button → should see "Data source is working"-

    - **Loki** - Click "Test" button → should see "Data source is working"

    - **Tempo** - Click "Test" button → should see "Data source is working"

3. Explore **Logs**: Go to **☰ Menu → Explore**

    - Select **Loki** data source

    - Try these queries:

```sql
# All logs from your service
{service_name="meshctl"}

# Only API requests
{service_name="meshctl"} | json | attributes_http_target=~"/api.*"

# Requests by status code
{service_name="meshctl"} | json | attributes_http_status_code="200"

# Slow requests (>100ms)
{service_name="meshctl"} | json | attributes_http_server_duration_ms != ""

# Follow trace links
{service_name="meshctl"} | json | traceid != ""
```

4. Check **Metrics**: In **Explore** with **Prometheus** data source

```sql
# Request rate
rate(http_requests_total{service="meshctl"}[5m])

# Latency p95
histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket{service="meshctl"}[5m])) by (le))

# Total requests
sum(traffic_total{service="meshctl"})

# Error rate
sum(rate(http_errors_total{service="dmeshctl"}[5m]))
```

5. Test **Logs-to-Traces Correlation**: In **Explore → Loki**, run:

```logql
   {service_name="meshctl"} | json
```

Click on a log entry. You should see a **Tempo** button next to the `traceid` field. Click it to jump to the trace in Tempo.



## Check Prometheus Targets

```bash
# Check Prometheus targets status
curl -s http://localhost:9090/api/v1/targets | jq '.data.activeTargets[] | select(.labels.job=="meshctl-sidecar") | {job: .labels.job, health: .health, lastError: .lastError}'

# Or open in browser see all ups
open http://localhost:9090/targets
```




