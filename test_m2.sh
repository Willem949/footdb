#!/bin/bash
# Test script for Milestone 2 features

BASE_URL="http://localhost:8080"

echo "🚀 Testing FootDB Milestone 2 Features"
echo "========================================"
echo ""

# Wait for server
sleep 2

echo "1️⃣  Creating series..."
curl -s -X POST $BASE_URL/series \
  -H 'Content-Type: application/json' \
  -d '{"name":"test.m2.speed","value_type":"float64"}' | jq .
echo ""

echo "2️⃣  Inserting test data..."
curl -s -X POST $BASE_URL/points \
  -H 'Content-Type: application/json' \
  -d '{
    "series": "test.m2.speed",
    "points": [
      {"ts": 0, "value": 25.5},
      {"ts": 10, "value": 32.1},
      {"ts": 20, "value": 28.8},
      {"ts": 30, "value": 35.2},
      {"ts": 40, "value": 29.3},
      {"ts": 50, "value": 31.7},
      {"ts": 60, "value": 27.4}
    ]
  }' | jq .
echo ""

echo "3️⃣  Testing M2 Feature: AVG aggregate"
curl -s -X POST $BASE_URL/query \
  -H 'Content-Type: application/json' \
  -d '{"sql":"SELECT AVG(value) FROM test.m2.speed"}' | jq .
echo ""

echo "4️⃣  Testing M2 Feature: MAX aggregate"
curl -s -X POST $BASE_URL/query \
  -H 'Content-Type: application/json' \
  -d '{"sql":"SELECT MAX(value) FROM test.m2.speed"}' | jq .
echo ""

echo "5️⃣  Testing M2 Feature: MIN aggregate"
curl -s -X POST $BASE_URL/query \
  -H 'Content-Type: application/json' \
  -d '{"sql":"SELECT MIN(value) FROM test.m2.speed"}' | jq .
echo ""

echo "6️⃣  Testing M2 Feature: COUNT aggregate"
curl -s -X POST $BASE_URL/query \
  -H 'Content-Type: application/json' \
  -d '{"sql":"SELECT COUNT(value) FROM test.m2.speed"}' | jq .
echo ""

echo "7️⃣  Testing M2 Feature: Value filter (> 30)"
curl -s -X POST $BASE_URL/query \
  -H 'Content-Type: application/json' \
  -d '{"sql":"SELECT * FROM test.m2.speed WHERE value > 30"}' | jq .
echo ""

echo "8️⃣  Testing M2 Feature: Value filter (< 28)"
curl -s -X POST $BASE_URL/query \
  -H 'Content-Type: application/json' \
  -d '{"sql":"SELECT * FROM test.m2.speed WHERE value < 28"}' | jq .
echo ""

echo "9️⃣  Testing M2 Feature: Time filter (> 30)"
curl -s -X POST $BASE_URL/query \
  -H 'Content-Type: application/json' \
  -d '{"sql":"SELECT * FROM test.m2.speed WHERE time > 30"}' | jq .
echo ""

echo "🔟 Testing M2 Feature: Combined conditions"
curl -s -X POST $BASE_URL/query \
  -H 'Content-Type: application/json' \
  -d '{"sql":"SELECT * FROM test.m2.speed WHERE time > 20 AND value > 30"}' | jq .
echo ""

echo "1️⃣1️⃣  Testing M2 Feature: AVG with WHERE"
curl -s -X POST $BASE_URL/query \
  -H 'Content-Type: application/json' \
  -d '{"sql":"SELECT AVG(value) FROM test.m2.speed WHERE time BETWEEN 10 AND 40"}' | jq .
echo ""

echo "✅ All M2 tests completed!"
echo ""
echo "📊 Dashboard available at: http://localhost:8080"
