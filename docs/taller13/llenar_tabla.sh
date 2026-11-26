#!/usr/bin/env bash
# Copia a docs/taller13/peticiones.md los códigos de seis_<etiqueta>.txt.
# Uso: bash docs/taller13/llenar_tabla.sh con_websocket   (o con_reto)
set -eu
ET=$1
case "$ET" in antes) COL=3 ;; con_websocket) COL=4 ;; con_reto) COL=5 ;; *) echo "etiqueta desconocida"; exit 1 ;; esac
CODIGOS=$(grep -E '^[1-6] ' "docs/taller13/seis_${ET}.txt" | awk '{printf "%s ", $NF}' | tr -d '\r')
awk -v col="$COL" -v c="$CODIGOS" '
  BEGIN { split(c, v, " ") }
  /^\| [1-6] / { n = split($0, f, "|"); i++; f[col] = " " v[i] " "
                 s = f[1]; for (k = 2; k <= n; k++) s = s "|" f[k]; print s; next }
  { print }' docs/taller13/peticiones.md > docs/taller13/peticiones.tmp
mv docs/taller13/peticiones.tmp docs/taller13/peticiones.md
cat docs/taller13/peticiones.md
