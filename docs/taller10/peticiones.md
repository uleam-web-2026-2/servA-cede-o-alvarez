# Taller 10 · Verificación de las seis peticiones

La columna **Antes** registra el contrato y las evidencias guardadas del Hito 2. La prueba HTTP posterior no se pudo ejecutar porque PostgreSQL local está detenido y el usuario de la sesión no pudo iniciar el servicio.

| Petición | Antes | Después |
| --- | --- | --- |
| 1 sin token | 401 | no ejecutada por HTTP; cubierta por prueba de rutas protegidas |
| 2 login | 200 | no ejecutada; requiere PostgreSQL |
| 3 con token | 200 | no ejecutada por HTTP; el acceso requiere que el servidor arranque con PostgreSQL |
| 4 rol sin permiso | 403 | no ejecutada por HTTP; cubierta por prueba de permisos |
| 5 cambio permitido | 200 | no ejecutada; requiere PostgreSQL |
| 6 transición prohibida | 422 | regla de estado probada; respuesta HTTP no ejecutada |

El flujo y los códigos de la columna **Antes** se describen en `docs/hito2_hoja.md` y `docs/hito2_bruno/README.md`. La evidencia completa de las seis peticiones queda pendiente de iniciar PostgreSQL y repetir la colección Bruno.
