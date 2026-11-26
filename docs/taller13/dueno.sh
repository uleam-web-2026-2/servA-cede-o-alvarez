#!/usr/bin/env bash
# Punto 1: comprueba que el dueño del plan sale del token y no del cuerpo.
# cliente_demo crea un plan y en el cuerpo intenta ponerlo a nombre de
# cliente_dos_demo; después se consulta el plan creado.
# Uso: bash docs/taller13/dueno.sh   (un inicio de sesión)
set -u
B=${API:-http://localhost:8080}
ENV_FILE=${ENV_FILE:-.env.compose}
[ -f "$ENV_FILE" ] || ENV_FILE=.env
clave() { grep -E "^$1=" "$ENV_FILE" | head -n 1 | cut -d= -f2- | tr -d '\r'; }

TC=$(curl -s -X POST "$B/login" -H "Content-Type: application/json" \
  -d "{\"usuario\":\"cliente_demo\",\"clave\":\"$(clave CLIENTE_DEMO_CLAVE)\"}" \
  | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

CUERPO='{"ClienteID":1,"Nombre":"Plan del punto 1","CaloriasDiarias":1600,"Dueno":"cliente_dos_demo"}'
CREADO=$(curl -s -X POST "$B/planes" -H "Authorization: Bearer $TC" -H "Content-Type: application/json" -d "$CUERPO")
ID=$(echo "$CREADO" | sed -n 's/^{"ok":true,"datos":{"ID":\([0-9]*\).*/\1/p')

{
  echo "Sesion iniciada como: cliente_demo"
  echo "POST /planes con el cuerpo: $CUERPO"
  echo "Respuesta: $CREADO"
  echo "GET /planes/$ID:"
  curl -s "$B/planes/$ID" -H "Authorization: Bearer $TC"
} | tee docs/taller13/dueno_del_plan.txt
