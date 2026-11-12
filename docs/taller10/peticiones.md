# Taller 10 · Verificación de las seis peticiones

La columna **Antes** registra el contrato y la columna **Después** registra la repetición con el repositorio sqlc conectado.

| Petición | Antes | Después |
| --- | --- | --- |
| 1 sin token | 401 | 401 |
| 2 login | 200 | 200 |
| 3 con token | 200 | 200 |
| 4 rol sin permiso | 403 | 403 |
| 5 cambio permitido | 200 | 200 |
| 6 transición prohibida | 422 | 422 |

El flujo y los códigos de ambas columnas se describen en `docs/hito2_hoja.md` y `docs/hito2_bruno/README.md`. Las seis peticiones conservaron sus códigos después de conectar el repositorio sqlc.
