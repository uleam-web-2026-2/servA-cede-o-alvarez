# Taller 10 · Notas de Windows

La primera comprobación de `sqlc version` indicó que el comando no estaba en el `PATH`. Se instaló sqlc v1.31.1 desde PowerShell con `go install`, usando `GOBIN` dentro de una carpeta temporal del proyecto; luego se ejecutó `sqlc generate` desde la raíz y la generación terminó correctamente. La carpeta temporal de compilación no forma parte de los archivos de entrega.

La ejecución de las seis peticiones quedó pendiente: PostgreSQL 18 está instalado, pero su servicio local `postgresql-x64-18` aparece detenido. `Start-Service` devolvió que no se pudo abrir el servicio, incluso al intentar la operación con permisos elevados. El servidor, por eso, no pudo conectar a `localhost:5432`. Docker está instalado, pero su daemon tampoco está activo.
