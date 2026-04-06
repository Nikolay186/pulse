#!/bin/bash

# Pulse API test suite, just to simplify manual testing of the app
# Requires: curl, jq, node
#
# Usage:
#   chmod +x docs/api-test.sh
#   ./docs/api-test.sh

BASE_URL="http://localhost:8080"
GENERATOR_URL="http://localhost:3002"
JWT_SECRET="supersecret"

# Generate a JWT token signed with HS256
JWT=$(node -e "
const h = Buffer.from(JSON.stringify({alg:'HS256',typ:'JWT'})).toString('base64url');
const p = Buffer.from(JSON.stringify({sub:'test',exp:9999999999})).toString('base64url');
const crypto = require('crypto');
const sig = crypto.createHmac('sha256','$JWT_SECRET').update(h+'.'+p).digest('base64url');
console.log(h+'.'+p+'.'+sig);
")

echo "Token: $JWT"
echo ""

# ---------------------------------------------------------------------------
# Health
# ---------------------------------------------------------------------------

echo "=== Liveness ==="
curl -s "$BASE_URL/healthz" | jq
echo ""

echo "=== Readiness ==="
curl -s "$BASE_URL/readyz" | jq
echo ""

# ---------------------------------------------------------------------------
# Events
# ---------------------------------------------------------------------------

echo "=== Submit a request event ==="
curl -s -X POST "$BASE_URL/events" \
  -H "Content-Type: application/json" \
  -d '{"source":"payment-service","type":"request","timestamp":"2026-04-05T15:00:00Z","payload":{"latency":120}}' | jq
echo ""

echo "=== Submit an error event ==="
curl -s -X POST "$BASE_URL/events" \
  -H "Content-Type: application/json" \
  -d '{"source":"auth-service","type":"error","timestamp":"2026-04-05T15:00:00Z","payload":{"latency":980}}' | jq
echo ""

echo "=== Submit a duplicate event (expect 409) ==="
curl -s -X POST "$BASE_URL/events" \
  -H "Content-Type: application/json" \
  -d '{"id":"test-dup-123","source":"payment-service","type":"request","timestamp":"2026-04-05T15:00:00Z"}' | jq
echo ""
curl -s -X POST "$BASE_URL/events" \
  -H "Content-Type: application/json" \
  -d '{"id":"test-dup-123","source":"payment-service","type":"request","timestamp":"2026-04-05T15:00:00Z"}' | jq
echo ""

echo "=== Submit event with invalid type (expect 400) ==="
curl -s -X POST "$BASE_URL/events" \
  -H "Content-Type: application/json" \
  -d '{"source":"payment-service","type":"unknown","timestamp":"2026-04-05T15:00:00Z"}' | jq
echo ""

echo "=== Submit event with missing required fields (expect 400) ==="
curl -s -X POST "$BASE_URL/events" \
  -H "Content-Type: application/json" \
  -d '{"payload":{"latency":50}}' | jq
echo ""

# ---------------------------------------------------------------------------
# Stats — allow a moment for the Kafka consumer to process
# ---------------------------------------------------------------------------

echo "=== Waiting 3s for Kafka consumer to process events... ==="
sleep 3

echo "=== Get summary — all sources ==="
curl -s "$BASE_URL/stats/summary" \
  -H "Authorization: Bearer $JWT" | jq
echo ""

echo "=== Get stats for a specific source and time range ==="
curl -s "$BASE_URL/stats/source/payment-service?from=2026-04-05T00:00:00Z&to=2026-04-05T23:59:59Z" \
  -H "Authorization: Bearer $JWT" | jq
echo ""

# ---------------------------------------------------------------------------
# Auth
# ---------------------------------------------------------------------------

echo "=== No token (expect 401) ==="
curl -s "$BASE_URL/stats/summary" | jq
echo ""

echo "=== Invalid token (expect 401) ==="
curl -s "$BASE_URL/stats/summary" \
  -H "Authorization: Bearer not.a.real.token" | jq
echo ""

# ---------------------------------------------------------------------------
# Event generator
# ---------------------------------------------------------------------------

echo "=== Start event generator ==="
curl -s -X POST "$GENERATOR_URL/generator/start" | jq
echo ""

echo "=== Stop event generator ==="
curl -s -X POST "$GENERATOR_URL/generator/stop" | jq
echo ""
