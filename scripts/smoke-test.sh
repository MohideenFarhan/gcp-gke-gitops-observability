#!/usr/bin/env bash
# Smoke-test a running tasks-api. Usage: scripts/smoke-test.sh [base-url]
set -euo pipefail

BASE="${1:-http://localhost:8080}"

echo "GET $BASE/healthz"
curl -fsS "$BASE/healthz"
echo
echo "GET $BASE/readyz"
curl -fsS "$BASE/readyz"
echo
echo "GET $BASE/version"
curl -fsS "$BASE/version"
echo
echo "POST $BASE/api/tasks"
curl -fsS -X POST "$BASE/api/tasks" \
  -H 'Content-Type: application/json' \
  -d '{"title":"smoke test"}'
echo
echo "GET $BASE/metrics (first lines)"
curl -fsS "$BASE/metrics" | head -n 6
echo "Smoke test passed."
