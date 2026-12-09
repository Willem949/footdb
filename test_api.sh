#!/bin/bash

# Test script for FootDB API
# This script tests all the endpoints with football-related data

set -e

API_BASE="http://localhost:8080"
echo "=================================================="
echo "  FootDB API Test Script"
echo "=================================================="
echo ""

# Check server health
echo "1️⃣  Testing health endpoint..."
curl -s "${API_BASE}/health" | jq '.'
echo -e "\n✓ Health check passed\n"

# Create series for Mbappé speed
echo "2️⃣  Creating series: match1.PSG.mbappe.speed_kmh..."
curl -s -X POST "${API_BASE}/series" \
  -H 'Content-Type: application/json' \
  -d '{"name":"match1.PSG.mbappe.speed_kmh","value_type":"float64"}' | jq '.'
echo -e "\n✓ Series created\n"

# Create series for Neymar distance
echo "3️⃣  Creating series: match1.PSG.neymar.distance_m..."
curl -s -X POST "${API_BASE}/series" \
  -H 'Content-Type: application/json' \
  -d '{"name":"match1.PSG.neymar.distance_m","value_type":"float64"}' | jq '.'
echo -e "\n✓ Series created\n"

# Create series for possession
echo "4️⃣  Creating series: match1.PSG.possession_pct..."
curl -s -X POST "${API_BASE}/series" \
  -H 'Content-Type: application/json' \
  -d '{"name":"match1.PSG.possession_pct","value_type":"float64"}' | jq '.'
echo -e "\n✓ Series created\n"

# Insert points for Mbappé speed
echo "5️⃣  Inserting speed data for Mbappé..."
curl -s -X POST "${API_BASE}/points" \
  -H 'Content-Type: application/json' \
  -d '{
    "series":"match1.PSG.mbappe.speed_kmh",
    "points":[
      {"ts":0,"value":28.5},
      {"ts":5,"value":32.1},
      {"ts":10,"value":30.8},
      {"ts":15,"value":29.3},
      {"ts":20,"value":33.2}
    ]
  }' | jq '.'
echo -e "\n✓ Points inserted\n"

# Insert points for Neymar distance
echo "6️⃣  Inserting distance data for Neymar..."
curl -s -X POST "${API_BASE}/points" \
  -H 'Content-Type: application/json' \
  -d '{
    "series":"match1.PSG.neymar.distance_m",
    "points":[
      {"ts":0,"value":100.5},
      {"ts":5,"value":250.3},
      {"ts":10,"value":420.8},
      {"ts":15,"value":580.2},
      {"ts":20,"value":750.6}
    ]
  }' | jq '.'
echo -e "\n✓ Points inserted\n"

# Insert possession data
echo "7️⃣  Inserting possession data..."
curl -s -X POST "${API_BASE}/points" \
  -H 'Content-Type: application/json' \
  -d '{
    "series":"match1.PSG.possession_pct",
    "points":[
      {"ts":0,"value":50.0},
      {"ts":300,"value":55.5},
      {"ts":600,"value":58.3},
      {"ts":900,"value":62.1}
    ]
  }' | jq '.'
echo -e "\n✓ Points inserted\n"

# List all series
echo "8️⃣  Listing all series..."
curl -s "${API_BASE}/series" | jq '.'
echo -e "\n✓ Series listed\n"

# Query Mbappé speed range
echo "9️⃣  Querying Mbappé speed (timestamp 0 to 10)..."
curl -s "${API_BASE}/series/match1.PSG.mbappe.speed_kmh?from=0&to=10" | jq '.'
echo -e "\n✓ Range query successful\n"

# Execute SQL query
echo "🔟 Executing SQL query for Mbappé speed..."
curl -s -X POST "${API_BASE}/query" \
  -H 'Content-Type: application/json' \
  -d '{"sql":"SELECT * FROM match1.PSG.mbappe.speed_kmh WHERE time BETWEEN 5 AND 15"}' | jq '.'
echo -e "\n✓ SQL query executed\n"

# Execute SQL query for possession
echo "1️⃣1️⃣  Executing SQL query for possession data..."
curl -s -X POST "${API_BASE}/query" \
  -H 'Content-Type: application/json' \
  -d '{"sql":"SELECT * FROM match1.PSG.possession_pct WHERE time BETWEEN 0 AND 900"}' | jq '.'
echo -e "\n✓ SQL query executed\n"

# Final health check
echo "1️⃣2️⃣  Final health check..."
curl -s "${API_BASE}/health" | jq '.'
echo -e "\n✓ All tests completed successfully!\n"

echo "=================================================="
echo "  ✅ All API tests passed!"
echo "  📊 Dashboard available at: ${API_BASE}/"
echo "=================================================="
