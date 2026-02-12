#!/usr/bin/env bash
# Busca um pedido por ID via API orders (via Traefik em http://localhost/orders)
# Uso: ./get_order.sh <id>
# Exemplo: ./get_order.sh 507f1f77bcf86cd799439011

BASE_URL="${BASE_URL:-http://localhost/orders}"
ORDER_ID="${1:?Informe o ID do pedido}"

curl -s -X GET "${BASE_URL}/${ORDER_ID}" \
  -w "\nHTTP Status: %{http_code}\n"
