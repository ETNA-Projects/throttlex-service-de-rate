#!/usr/bin/env bash
# Demo script for ThrottleX API

BASE_URL="http://localhost:8080"

echo "=== ThrottleX V0 Demo ==="
echo ""

# Health check
echo "1. Health Check"
curl -s $BASE_URL/health | jq .
echo ""
echo ""

# Create policy for Free tier tenant
echo "2. Create Policy for Free Tier (60 req/min, burst 20)"
curl -s -X POST $BASE_URL/policies \
  -H "Content-Type: application/json" \
  -d '{
    "tenantId": "t-free-01",
    "scope": "TENANT",
    "algorithm": "SLIDING_WINDOW",
    "limit": 60,
    "windowSeconds": 60,
    "burst": 20
  }' | jq .
echo ""
echo ""

# Create policy for Pro tier tenant
echo "3. Create Policy for Pro Tier (600 req/min, burst 100)"
curl -s -X POST $BASE_URL/policies \
  -H "Content-Type: application/json" \
  -d '{
    "tenantId": "t-pro-01",
    "scope": "TENANT",
    "algorithm": "SLIDING_WINDOW",
    "limit": 600,
    "windowSeconds": 60,
    "burst": 100
  }' | jq .
echo ""
echo ""

# Get policies for tenant
echo "4. Get Policies for t-free-01"
curl -s $BASE_URL/policies/t-free-01 | jq .
echo ""
echo ""

# Evaluate requests
echo "5. Evaluate 5 Requests for t-free-01"
for i in {1..5}; do
  echo "Request $i:"
  curl -s -X POST $BASE_URL/evaluate \
    -H "Content-Type: application/json" \
    -d '{
      "tenantId": "t-free-01",
      "route": "/api/inference"
    }' -i | grep -E "HTTP|X-RateLimit|allow"
  echo ""
done
echo ""

echo "=== Demo Complete ==="
