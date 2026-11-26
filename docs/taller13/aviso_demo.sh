#!/usr/bin/env bash
# Punto 3 · paso 3.2: cliente_demo crea un plan y el nutricionista le cambia
# el estado dos veces (en_revision y después activo). Las dos ventanas del
# navegador tienen que estar conectadas antes de correrlo.
# Uso: bash docs/taller13/aviso_demo.sh   (dos inicios de sesión)
set -u
B=${API:-http://localhost:8080}
ENV_FILE=${ENV_FILE:-.env.compose}
[ -f "$ENV_FILE" ] || ENV_FILE=.env
clave() { grep -E "^$1=" "$ENV_FILE" | head -n 1 | cut -d= -f2- | tr -d '\r'; }
login() { curl -s -X POST "$B/login" -H "Content-Type: application/json" \
  -d "{\"usuario\":\"$1\",\"clave\":\"$(clave "$2")\"}" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p'; }

TC=$(login cliente_demo CLIENTE_DEMO_CLAVE)
CREADO=$(curl -s -X POST "$B/planes" -H "Authorization: Bearer $TC" -H "Content-Type: application/json" \
  -d '{"ClienteID":1,"Nombre":"Plan para ver el aviso","CaloriasDiarias":1600}')
ID=$(echo "$CREADO" | sed -n 's/^{"ok":true,"datos":{"ID":\([0-9]*\).*/\1/p')
TN=$(login nutricionista_demo NUTRICIONISTA_DEMO_CLAVE)

{
  echo "POST /planes (token de cliente_demo): $CREADO"
  sleep 2
  echo "PATCH /planes/$ID -> en_revision: $(curl -s -o /dev/null -w '%{http_code}' -X PATCH "$B/planes/$ID" \
    -H "Authorization: Bearer $TN" -H "Content-Type: application/json" -d '{"Estado":"en_revision"}')"
  sleep 2
  echo "PATCH /planes/$ID -> activo: $(curl -s -o /dev/null -w '%{http_code}' -X PATCH "$B/planes/$ID" \
    -H "Authorization: Bearer $TN" -H "Content-Type: application/json" -d '{"Estado":"activo"}')"
} | tee docs/taller13/aviso_demo.txt
