#!/usr/bin/env bash
# Punto 2 · paso 2.3: las tres respuestas de /ws con curl.
# Inicia sesión con cliente_demo para tener su token y guarda:
#   ws_sin_token.txt (401), ws_otro_origen.txt (403), ws_permitido.txt (101).
# El token no se guarda en ningún archivo: solo se usa en la dirección.
# Uso: bash docs/taller13/curl_ws.sh   (un inicio de sesión)
set -u
B=${API:-http://localhost:8080}
ENV_FILE=${ENV_FILE:-.env.compose}
[ -f "$ENV_FILE" ] || ENV_FILE=.env
clave() { grep -E "^$1=" "$ENV_FILE" | head -n 1 | cut -d= -f2- | tr -d '\r'; }

SU_TOKEN=$(curl -s -X POST "$B/login" -H "Content-Type: application/json" \
  -d "{\"usuario\":\"cliente_demo\",\"clave\":\"$(clave CLIENTE_DEMO_CLAVE)\"}" \
  | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

ws() { # $1 = origen, $2 = consulta, $3 = archivo
  curl -s -i -m 2 -H "Connection: Upgrade" -H "Upgrade: websocket" -H "Sec-WebSocket-Version: 13" \
    -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" -H "Origin: $1" \
    "$B/ws$2" > "docs/taller13/$3"
  echo "== $3"; cat "docs/taller13/$3"; echo
}

ws "http://localhost:5173" "" ws_sin_token.txt
ws "http://malo.example" "?token=$SU_TOKEN" ws_otro_origen.txt
ws "http://localhost:5173" "?token=$SU_TOKEN" ws_permitido.txt
