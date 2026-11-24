# Auditoría de posibles inyecciones SQL

| Línea o grupo | ¿Arma SQL? | ¿Llega texto del cliente? | ¿Va parametrizado? | Revisión |
| --- | --- | --- | --- | --- |
| `internal/almacen/filas/consultas.sql.go:40` (`QueryRowContext`) | Sí | El `id` llega desde la ruta, convertido a `uint` | Sí, la consulta generada usa `$1` | Segura; código generado por sqlc. |
| `internal/almacen/filas/consultas.sql.go:74` (`ExecContext`) | Sí | Datos del plan provenientes del servicio | Sí, usa parámetros generados por sqlc | Segura; código generado por sqlc. |
| `internal/almacen/planes.go:23` (`Where("id = ?", clienteID)`) | Sí | `clienteID` viene del JSON | Sí, usa `?` | Segura. |
| `internal/almacen/planes.go:28-32` (`Where("estado = ?", estado)`) | Sí | `estado` viene de `?estado=` | Sí, usa `?` | Segura contra `' OR 1=1 --`. |
| `internal/almacen/planes.go:43` (`First(&plan, id)`) | Sí | El ID viene de la ruta, pero ya fue convertido a `uint` | Sí, GORM recibe el ID como valor | Segura. |
| `internal/almacen/planes.go:37, 43` (`Find`/`Preload`) | Sí | No incorporan texto del cliente al SQL | GORM construye la consulta | Seguras. |
| `internal/almacen/planes.go:55` (`Delete(&planes.Plan{}, id)`) | Sí | El ID viene de la ruta, pero ya fue convertido a `uint` | Sí, GORM recibe el ID como valor | Segura. |
| `internal/sesion/usuarios.go:36,60` (`Where("nombre = ?", ...)`) | Sí | El usuario viene del cuerpo de login | Sí, usa `?` | Segura. |
| `main.go:92` y `config.go` | No | No | No aplica | Son configuración o mensajes, no consultas SQL. |

## Resultado

No se encontró ninguna consulta que concatene texto del cliente dentro del SQL. El filtro por estado usa parámetros y el ID de la ruta se valida antes de llegar al repositorio.
