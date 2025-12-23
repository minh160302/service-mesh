#!/bin/bash

echo "=========================================="
echo "Meshctl Observability Stack - Traffic Generator"
echo "=========================================="
echo ""

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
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

# Function to print success
print_success() {
    echo -e "${GREEN}    ✓ $1${NC}"
}

# 1. Warm-up Traffic
print_section "1. Warming Up - Initial Traffic"
print_info "Sending 20 requests to initialize metrics..."
for i in {1..20}; do
  curl -s http://localhost:8888/health > /dev/null 2>&1
  echo -ne "    Progress: $i/20\r"
done
echo ""
print_success "Warm-up complete"

# 2. Generate Continuous Success Traffic (Background)
print_section "2. Starting Background Success Traffic"
print_info "Generating steady successful requests in background..."

# Background job for continuous successful requests
(
  for i in {1..120}; do
    curl -s http://localhost:8888/health > /dev/null 2>&1
    curl -s http://localhost:8888/readyz > /dev/null 2>&1
    sleep 2
  done
) &
SUCCESS_PID=$!
print_success "Background success traffic started (PID: $SUCCESS_PID)"

# 3. Generate CONTINUOUS 404 Errors (This is key for rate calculation!)
print_section "3. Generating CONTINUOUS 404 Errors"
print_info "Creating sustained error rate for 2 minutes..."
print_info "This ensures rate() function has data points to calculate from"
echo ""

ERROR_COUNT=0
for i in {1..60}; do
  # Generate 2-3 errors per iteration
  curl -s http://localhost:8888/error-endpoint-$i > /dev/null 2>&1
  curl -s http://localhost:8888/does-not-exist-$i > /dev/null 2>&1
  curl -s http://localhost:8888/api/invalid-path-$i > /dev/null 2>&1

  ERROR_COUNT=$((ERROR_COUNT + 3))

  # Show progress
  ELAPSED=$((i * 2))
  echo -ne "    ${YELLOW}Time: ${ELAPSED}s | Errors generated: ${ERROR_COUNT} | Status: Sending...${NC}\r"

  sleep 2
done

echo ""
print_success "Sustained error traffic complete - ${ERROR_COUNT} total errors"

# 4. Mixed Traffic Pattern (Realistic scenario)
print_section "4. Generating Mixed Traffic Pattern"
print_info "Simulating realistic usage (80% success, 20% errors)..."
echo ""

for i in {1..30}; do
  # 80% success rate
  if [ $((i % 5)) -ne 0 ]; then
    curl -s http://localhost:8888/health > /dev/null 2>&1
    echo "    Request $i/30: ✓ Success (200)"
  else
    # 20% error rate
    curl -s http://localhost:8888/fake-endpoint-$i > /dev/null 2>&1
    echo "    Request $i/30: ✗ Error (404)"
  fi
  sleep 1
done

# 5. API Proxy Testing
print_section "5. Testing API Proxy Endpoints"
print_info "Testing proxied requests..."

for i in {1..15}; do
  curl -s http://localhost:8888/api/test > /dev/null 2>&1
  echo "    API request $i/15: Success"
  sleep 0.5
done

# Generate some API 404s
print_info "Generating API errors..."
for i in {1..10}; do
  curl -s http://localhost:8888/api/nonexistent-$i > /dev/null 2>&1
  echo "    API error $i/10: 404"
  sleep 0.5
done

# 6. Burst Traffic
print_section "6. Burst Traffic Test"
print_info "Sending 30 concurrent requests..."

for i in {1..30}; do
  curl -s http://localhost:8888/health > /dev/null 2>&1 &
done
wait
print_success "Burst test complete"

# 7. Keep generating errors for dashboard visibility
print_section "7. Final Error Generation"
print_info "Generating final batch of errors for immediate dashboard visibility..."
echo ""

for i in {1..30}; do
  curl -s http://localhost:8888/test-error-final-$i > /dev/null 2>&1
  echo -ne "    Final errors: $i/30\r"
  sleep 1
done

echo ""
print_success "Final error batch complete"

# 8. Stop background traffic
print_section "8. Cleanup"
print_info "Stopping background traffic..."
kill $SUCCESS_PID 2>/dev/null
wait $SUCCESS_PID 2>/dev/null
print_success "Background traffic stopped"

# 9. Wait for metrics scraping
print_section "9. Waiting for Metrics Collection"
print_info "Waiting 30 seconds for Prometheus to scrape all metrics..."
for i in {30..1}; do
  echo -ne "    ${YELLOW}Waiting: ${i}s remaining...${NC}\r"
  sleep 1
done
echo ""
print_success "Metrics should now be available"

# 10. Summary and verification
print_section "10. Traffic Generation Complete!"
echo ""
echo -e "${GREEN}Summary:${NC}"
echo "  - Warm-up requests: 20"
echo "  - Background success traffic: ~120 requests"
echo "  - Continuous 404 errors: ~${ERROR_COUNT}"
echo "  - Mixed traffic: 30 requests (24 success, 6 errors)"
echo "  - API proxy tests: 25 requests (15 success, 10 errors)"
echo "  - Burst traffic: 30 requests"
echo "  - Final error batch: 30"
echo "  - Estimated total: ~${ERROR_COUNT}+ requests"
echo ""
echo -e "${BLUE}Key Points for Error Rate:${NC}"
echo "  ✓ Generated sustained error traffic over 2+ minutes"
echo "  ✓ Errors were generated continuously (not in a single batch)"
echo "  ✓ This provides multiple data points for rate() calculation"
echo ""
printf "${YELLOW}Next Steps:${NC}\n"
echo ""
echo "  1. Open Grafana Dashboard:"
printf "     ${BLUE}http://localhost:3000/d/meshctl-overview${NC}\n"
echo ""
echo "  2. The Error Rate gauge should now show a percentage > 0%"
echo ""
echo "  3. Verify in Prometheus:"
printf "     ${BLUE}http://localhost:9090${NC}\n"
echo ""
echo "     Query for raw 404 metrics:"
printf "     ${YELLOW}http_requests_total{status=\"404\", service=\"meshctl\"}${NC}\n"
echo ""
echo "     Query for error rate:"
printf "     ${YELLOW}rate(http_requests_total{status=\"404\", service=\"meshctl\"}[2m])${NC}\n"
echo ""
echo "     Full error rate calculation:"
printf "     ${YELLOW}sum(rate(http_requests_total{service=\"meshctl\", status=~\"[45]..\"}[5m])) / sum(rate(http_requests_total{service=\"meshctl\"}[5m]))${NC}\n"
echo ""
echo "  4. Check current error count:"

# Quick metrics check
ERROR_METRICS=$(curl -s http://localhost:8888/metrics | grep 'http_requests_total.*404' | wc -l)
echo "     Found ${ERROR_METRICS} different 404 metric series"

TOTAL_404=$(curl -s 'http://localhost:9090/api/v1/query?query=sum(http_requests_total{service="meshctl",status="404"})' 2>/dev/null | grep -o '"value":\[[^]]*\]' | grep -o '[0-9]\+' | tail -1)
if [ ! -z "$TOTAL_404" ]; then
    echo "     Total 404 errors in Prometheus: ${TOTAL_404}"
fi

TOTAL_REQUESTS=$(curl -s 'http://localhost:9090/api/v1/query?query=sum(http_requests_total{service="meshctl"})' 2>/dev/null | grep -o '"value":\[[^]]*\]' | grep -o '[0-9]\+' | tail -1)
if [ ! -z "$TOTAL_REQUESTS" ]; then
    echo "     Total requests in Prometheus: ${TOTAL_REQUESTS}"
fi

echo ""
printf "${GREEN}✓ Traffic generation complete!${NC}\n"
echo ""
printf "${YELLOW}Troubleshooting:${NC}\n"
echo "  If Error Rate is still 0%:"
echo "  1. Wait 15-30 seconds for Prometheus scrape"
echo "  2. Refresh the Grafana dashboard"
echo "  3. Check time range is set to 'Last 5 minutes' or 'Last 1 hour'"
echo "  4. Run this script again to generate fresh traffic"
echo ""