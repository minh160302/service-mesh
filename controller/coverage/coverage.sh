#!/usr/bin/env bash
set -euo pipefail

# Coverage threshold 70% (Currently set at 0% to pass CI)
THRESHOLD=70

# Run tests with coverage
go test ./internal... -coverprofile=coverage/_coverage.out

# Generate function-level report
go tool cover -func=coverage/_coverage.out | tee coverage/_coverage.txt

# Generate HTML report
go tool cover -html=coverage/_coverage.out -o coverage/_coverage.html

# Extract the "total" coverage percentage (strip the % sign)
COVERAGE=$(grep '^total:' coverage/_coverage.txt | awk '{print substr($3, 1, length($3)-1)}')

echo "Coverage is ${COVERAGE}%"
COVERAGE_INT=${COVERAGE%.*}

if [ "$COVERAGE_INT" -lt "$THRESHOLD" ]; then
  echo "❌ Code coverage ($COVERAGE%) is below threshold (${THRESHOLD}%)"
  exit 1
else
  echo "✅ Code coverage ($COVERAGE%) meets threshold (${THRESHOLD}%)"
fi