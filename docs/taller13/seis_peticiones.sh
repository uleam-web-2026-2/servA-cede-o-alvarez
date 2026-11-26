#!/usr/bin/env bash
# Corre las seis peticiones del hito 2 contra la API y guarda los códigos.
# Uso, en Git Bash desde la raíz del repositorio:
#   bash docs/taller13/seis_peticiones.sh antes
#   bash docs/taller13/seis_peticiones.sh con_websocket
#   bash docs/taller13/seis_peticiones.sh con_reto
# Opcionales: API=http://localhost:8080 ENV_FILE=.env.compose
# Hace dos inicios de sesión: el límite del taller 12 permite cinco por minuto.
set -u

ETIQUETA=${1:?indique la etiqueta: antes, con_websocket o con_reto}
B=${API:-http://localhost:8080}
ENV_FILE=${ENV_FILE:-.env.compose}
[ -f "$ENV_FILE" ] || ENV_FILE=.env
SALIDA="docs/taller13/seis_${ETIQUETA}.txt"
CUERPO="${TMPDIR:-/tmp}/seis_cuerpo.json"

clave() { grep -E "^$1=" "$ENV_FILE" | head -n 1 | cut -d= -f2- | tr -d '\r'; }
pedir() { curl -s -o "$CUERPO" -w '%{http_code}' "$@"; }
token() { sed -n 's/.*"token":"\([^"]*\)".*/\1/p' "$CUERPO"; }

c1=$(pedir "$B/planes")

c2=$(pedir -X POST "$B/login" -H "Content-Type: application/json" \
  -d "{\"usuario\":\"cliente_demo\",\"clave\":\"$(clave CLIENTE_DEMO_CLAVE)\"}")
TC=$(token)

c3=$(pedir "$B/planes" -H "Authorization: Bearer $TC")

pedir -X POST "$B/login" -H "Content-Type: application/json" \
  -d "{\"usuario\":\"nutricionista_demo\",\"clave\":\"$(clave NUTRICIONISTA_DEMO_CLAVE)\"}" > /dev/null
TN=$(token)

# Un plan nuevo para las peticiones 4 a 6 (la 5 gasta el plan).
pedir -X POST "$B/planes" -H "Authorization: Bearer $TC" -H "Content-Type: application/json" \
  -d '{"ClienteID":1,"Nombre":"Plan de las seis peticiones","CaloriasDiarias":1600}' > /dev/null
ID=$(sed -n 's/^{"ok":true,"datos":{"ID":\([0-9]*\).*/\1/p' "$CUERPO")

c4=$(pedir -X PATCH "$B/planes/$ID" -H "Authorization: Bearer $TC" -H "Content-Type: application/json" \
  -d '{"Estado":"en_revision"}')
c5=$(pedir -X PATCH "$B/planes/$ID" -H "Authorization: Bearer $TN" -H "Content-Type: application/json" \
  -d '{"Estado":"en_revision"}')
c6=$(pedir -X PATCH "$B/planes/$ID" -H "Authorization: Bearer $TN" -H "Content-Type: application/json" \
  -d '{"Estado":"solicitado"}')

rm -f "$CUERPO"
{
  echo "API: $B · plan usado en 4 a 6: ${ID:-no se pudo crear} · $(date '+%Y-%m-%d %H:%M:%S')"
  echo "1 sin token             $c1"
  echo "2 login                 $c2"
  echo "3 con token             $c3"
  echo "4 rol sin permiso       $c4"
  echo "5 cambio permitido      $c5"
  echo "6 transicion prohibida  $c6"
} | tee "$SALIDA"
