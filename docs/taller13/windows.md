# Taller 13 · Lo que falló en Windows y cómo lo resolvimos

1. **`&&` en PowerShell 5.** `go build ./... && go test ./...` dio `El token '&&' no es un separador de instrucciones válido en esta versión`, y PowerShell no ejecutó nada del bloque. Lo resolvimos escribiendo los comandos en líneas separadas.
2. **Evidencias en UTF-16.** El `>` de PowerShell 5 escribe en UTF-16 y GitHub mostraría el archivo como binario. Guardamos las salidas con el bash de Git: `& "C:\Program Files\Git\bin\bash.exe" -c "go test ... > docs/taller13/archivo.txt"`.
3. **`db-init` terminó con `exit 1`.** El `.env.compose` local seguía como en el taller 11: le faltaban `API_DB_USER` y `API_DB_PASSWORD` del reto del taller 12, y `DATABASE_URL` usaba `postgres`. Agregamos las dos variables, pasamos `DATABASE_URL` a `api_planes` y `docker compose up -d` levantó los tres servicios.
4. **Comillas en PowerShell.** Un `sed` con `\"` dentro de comillas dobles dejó a PowerShell esperando con `>>`, porque PowerShell no escapa comillas con `\`. Lo cancelamos con `Ctrl + C` y quitamos la comilla del patrón.
5. **`go run servir.go` en la misma terminal.** La página queda corriendo y no devuelve la terminal; al cortarla con `Ctrl + C` salió `exit status 0xc000013a`. La corrimos en una segunda terminal.
