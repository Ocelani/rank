#!/usr/bin/env bash
# Cria um pedido via API orders (via Traefik em http://localhost/orders)
# Uso: ./create_order.sh [preço] [status]
# Exemplo: ./create_order.sh "99.90" "criado"

BASE_URL="${BASE_URL:-http://localhost/orders}"
PRICE="${1:-99.90}"
STATUS="${2:-criado}"

curl -s -X POST "${BASE_URL}/" \
  -H "Content-Type: application/json" \
  -d "{\"price\": \"${PRICE}\", \"status\": \"${STATUS}\"}" \
  -w "\nHTTP Status: %{http_code}\n"
