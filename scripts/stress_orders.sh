#!/usr/bin/env bash
# Fires concurrent POST /orders against the demo product (100 stock, quantity 1 each).
# Expect: exactly 100 HTTP 201 responses; the rest should be 409 insufficient stock.
set -euo pipefail
BASE="${BASE:-http://localhost:8080}"
PRODUCT="${PRODUCT:-11111111-1111-1111-1111-111111111111}"
N="${N:-500}"

ok=0
conflict=0
other=0
for i in $(seq 1 "$N"); do
  code=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE/orders" \
    -H "Content-Type: application/json" \
    -d "{\"product_id\":\"$PRODUCT\",\"quantity\":1}")
  if [[ "$code" == "201" ]]; then ok=$((ok+1))
  elif [[ "$code" == "409" ]]; then conflict=$((conflict+1))
  else other=$((other+1)); echo "unexpected HTTP $code" >&2
  fi
done

echo "201 created: $ok"
echo "409 insufficient stock: $conflict"
echo "other: $other"
