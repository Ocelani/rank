#!/usr/bin/env bash
# Verifica o health da API orders (via Traefik em http://localhost)
# Uso: ./health_check.sh
# Exemplo: ./health_check.sh

BASE_URL="${BASE_URL:-http://localhost}"

curl -s -X GET "${BASE_URL}/health" \
  -w "\nHTTP Status: %{http_code}\n"
