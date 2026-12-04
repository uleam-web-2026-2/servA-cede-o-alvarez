# Hito 3 · Declaración y pagos

## Declaración del hito 3

Pareja: Santiago Joel Alvarez Mendoza · Alejandro Emilio Cedeño Zambrano  
Producto: NutriBalance, planes y seguimiento nutricional

### 1. Plataforma del cliente

- **Elegimos:** aplicación web responsive con React, Vite y TypeScript.
- **Por qué:** clientes y nutricionistas pueden usarla desde un navegador de computadora o celular, sin instalar una aplicación adicional. El producto utiliza WebSocket para avisos en tiempo real y el frontend consume la API por HTTP.
- **Cómo llega una persona desde una publicación:** el enlace abre la aplicación web y conserva el código de campaña para el flujo comercial posterior.

### 2. Contrato de los mensajes de pagos

- **La cola:** tabla de pendientes `cola.mensajes` en la base de la API. Elegimos esta opción porque permite guardar la solicitud y el mensaje `cobro_pedido` dentro de una misma transacción, sin introducir todavía un broker externo.

| Mensaje | Campos | Lo publica | Lo consume |
|---|---|---|---|
| `cobro_pedido` | `clave: texto`, `plan_id: entero`, `monto: entero en centavos`, `cupon: texto`, `tarjeta: texto` | API | pagos |
| `cobro_resuelto` | `clave: texto`, `plan_id: entero`, `estado: aprobado o rechazado`, `monto_cobrado: entero en centavos`, `motivo: texto` | pagos | API |

- **Clave de idempotencia:** `clave`, respaldada por la restricción `UNIQUE` de `solicitudes_pago` en la API y por la `PRIMARY KEY` de `cobros` en la base independiente de pagos.
- **Prueba:** `TestMismoPagoDosVecesSeCobraUnaVez`, en `pagos/internal/cobros`.
- **Estado pagado:** un plan pasa de `activo` a `pagada` únicamente cuando la API recibe `cobro_resuelto` con estado `aprobado`. Un `PATCH` HTTP no puede asignar manualmente `pagada`.

## Flujo implementado

```text
Cliente → POST /planes/{id}/pago
API → guarda solicitud_pago + cobro_pedido en una transacción
API → responde 202 pendiente
pagos → cobra la tarjeta simulada y publica cobro_resuelto
API → actualiza solicitud_pago, cambia el plan y avisa por WebSocket
```

Tarjetas de prueba:

- `4242 4242 4242 4242`: aprobado.
- `4000 0000 0000 0002`: rechazado.

El cupón `BIENVENIDA10` aplica 10 % de descuento. El precio temporal del plan es 3000 centavos.

## Integración continua

El workflow `.github/workflows/hito3.yml` ejecuta `go test` y `go vet` en la API,
`go test` y `go vet` en `pagos/`, además de lint, pruebas y build del cliente web.
También ejecuta `govulncheck` en ambos módulos Go.
