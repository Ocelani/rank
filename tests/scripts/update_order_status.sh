#!/usr/bin/env bash
# Atualiza o status de um pedido via API orders (via Traefik em http://localhost/orders)
# Uso: ./update_order_status.sh <id> <status>
# Status válidos: criado, em processamento, enviado, entregue
# Exemplo: ./update_order_status.sh 507f1f77bcf86cd799439011 enviado

BASE_URL="${BASE_URL:-http://localhost/orders}"
ORDER_ID="${1:?Informe o ID do pedido}"
STATUS="${2:?Informe o novo status}"

curl -s -X PATCH "${BASE_URL}/${ORDER_ID}/status" \
  -H "Content-Type: application/json" \
  -d "{\"status\": \"${STATUS}\"}" \
  -w "\nHTTP Status: %{http_code}\n"
