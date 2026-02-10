#!/bin/bash
# Local test script for cron-jobs endpoints (no Docker; assumes local PostgreSQL + server already running on :8080).
# Usage: ./scripts/test_cronjobs.sh
# Prerequisites:
# - Server running (e.g., go run cmd/main.go server)
# - DB seeded with test user (SUPERUSER_EMAIL/SUPERUSER_PASSWORD from .env; defaults: admin@fluxend.app / password)
# - jq installed for JSON parsing
# - At least one project exists (or uses dummy UUID)

set -e

BASE_URL="http://localhost:8080"

# Load .env (for SUPERUSER_* vars)
if [ -f .env ]; then
  export $(grep -v '^#' .env | xargs)
fi
echo "${SUPERUSER_EMAIL:-admin@fluxend.app}"
echo "🔑 Logging in as superuser to get token..."
# Simple hardcoded data as specified (no env/expansion)
LOGIN_RESP=$(curl -s -X POST "$BASE_URL/users/login" \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@fluxend.app","password": "password"}')
TOKEN=$(echo "$LOGIN_RESP" | jq -r '.data.token // empty')

if [ -z "$TOKEN" ]; then
  echo "❌ Login failed: $LOGIN_RESP"
  exit 1
fi
echo "✅ Token acquired: ${TOKEN:0:20}..."

# Use dummy project UUID (real one requires org setup; adjust if needed)
PROJECT_UUID="${TEST_PROJECT_UUID:-00000000-0000-0000-0000-000000000000}"
echo "Using project: $PROJECT_UUID"

# Test endpoints (expect errors from stub service, but confirms routes/auth hit)
echo "🧪 Testing GET /cron-jobs..."
curl -s -X GET "$BASE_URL/cron-jobs" \
  -H "Authorization: Bearer $TOKEN" \
  -H "X-Project: $PROJECT_UUID" \
  -H "Content-Type: application/json" | jq '.'

echo "🧪 Testing POST /cron-jobs (create with SQL spec)..."
# Simple hardcoded data
curl -s -X POST "$BASE_URL/cron-jobs" \
  -H "Authorization: Bearer $TOKEN" \
  -H "X-Project: $PROJECT_UUID" \
  -H "Content-Type: application/json" \
  -d '{"name":"test-cron","schedule":"0 * * * *","sql_command":"SELECT 1;","enabled":true}' | jq '.'

echo "🧪 Testing other methods (stub will error)..."
curl -s -X GET "$BASE_URL/cron-jobs/00000000-0000-0000-0000-000000000000" \
  -H "Authorization: Bearer $TOKEN" \
  -H "X-Project: $PROJECT_UUID" | jq '.'

echo "✅ Cron-jobs tests completed."
