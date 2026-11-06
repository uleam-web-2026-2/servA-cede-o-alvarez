# Colección Bruno - Hito 2

## Variables del entorno `local`

Crear un entorno en Bruno con estas variables:

```text
baseUrl = http://localhost:8080
planId = ID de un plan en estado solicitado
planProhibidoId = ID de otro plan en estado solicitado
tokenCliente = token obtenido con cliente_demo
tokenNutricionista = token obtenido con nutricionista_demo
clienteDemoClave = valor de CLIENTE_DEMO_CLAVE en .env
nutricionistaDemoClave = valor de NUTRICIONISTA_DEMO_CLAVE en .env
```

Las contraseñas no se guardan en la colección; toma sus valores del archivo `.env` local.

## Preparación

1. Arranca el servidor con `go run .`.
2. Ejecuta `02-login-cliente.bru` y copia el token recibido en `tokenCliente`.
3. Realiza temporalmente un `POST /login` con `nutricionista_demo` y copia su token en `tokenNutricionista`.
4. Configura `planId` y `planProhibidoId` con dos planes nuevos en estado `solicitado`.
5. Ejecuta las peticiones en orden.

## Resultados esperados

| Petición | Resultado |
| --- | --- |
| 01 | 401 sin token |
| 02 | 200 y token de cliente |
| 03 | 200 con sesión |
| 04 | 403 para el cliente |
| 05 | 200; `planId` pasa a `en_revision` |
| 06 | 422; no se permite pasar directamente de `solicitado` a `activo` |

La petición 06 usa un segundo plan porque la petición 05 cambia el estado del primero.
