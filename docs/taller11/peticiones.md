# Taller 11 · Verificación de las seis peticiones

| Petición | Con go run | En el contenedor | Con Compose |
| --- | --- | --- | --- |
| 1 sin token | 401 | 401 | 401 |
| 2 login | 200 | 200 | 200 |
| 3 con token | 200 | 200 | 200 |
| 4 rol sin permiso | 403 | 403 | 403 |
| 5 cambio permitido | 200 | 200 | 200 |
| 6 transición prohibida | 422 | 422 | 422 |

## Respuesta completa de la petición 3

La respuesta completa obtenida de `GET /planes` con el token de sesión quedó guardada en:

```text
docs/taller11/respuesta_peticion_3.txt
```
