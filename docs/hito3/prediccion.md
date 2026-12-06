# Predicción · Cambio del cliente (criterios 8 y 9)

Rama `cambio-del-cliente`, creada desde `hito3` en `0893c70` (estado de la rama principal a las 08:00 del 6 de diciembre). Esta predicción cubre solo los criterios 8 (pago en efectivo en el local, confirmado por el nutricionista sin comprobante y vencido a las 2 horas) y 9 (cancelar un plan con el pago por confirmar anula ese pago; una confirmación posterior responde 409).

En nuestro producto, el «registro» que se paga es el plan de alimentación (tabla `planes`). El estado de pagado es `pagada`. Como la máquina de estados no tiene un estado equivalente a cancelar, agregamos `cancelado`.

## Archivos que creemos que vamos a tocar

1. `db/migraciones/022_pagos_efectivo_y_cancelacion.sql` (nuevo): agrega a `solicitudes_pago` las columnas `medio` (`tarjeta` o `efectivo`) y `vence_en`, y los estados `vencido` y `anulado`. Estos dos quedan fuera del índice `solicitudes_pago_un_pago_activo`, para que el plan quede libre después. Agrega `cancelado` a la restricción del estado del plan.
2. `compose.yaml`: monta y aplica la migración 022 en la base local, igual que las anteriores.
3. `internal/pagos/modelo.go`: constantes de los medios y de los estados nuevos, campos `Medio` y `VenceEn` en `SolicitudPago`, `Medio` en `PagoNuevo` y una interfaz nueva para confirmar, vencer y anular. No cambiamos la interfaz `Repositorio`, porque tiene una implementación falsa en una prueba existente.
4. `internal/pagos/servicio.go`: el pago en efectivo (sin tarjeta y sin mensaje a la cola, vence a las 2 horas), `Confirmar` (solo el nutricionista, sin comprobante para efectivo), el vencimiento calculado con un reloj inyectable y los errores de pago anulado o vencido.
5. `internal/pagos/manejador.go`: lee el medio, agrega `POST /planes/{id}/pago/confirmar` y traduce los errores a 403 (cliente que confirma) y 409 (pago anulado o vencido).
6. `internal/almacen/pagos.go`: implementa la interfaz nueva en PostgreSQL. Crea el pago en efectivo sin la cola, confirma con un `UPDATE ... WHERE estado = 'pendiente'` (si no cambia ninguna fila, el pago ya no vale), marca los vencidos y anula los pendientes de un plan.
7. `internal/planes/estado.go`: transiciones de `solicitado`, `en_revision` y `activo` hacia `cancelado`.
8. `internal/planes/modelos.go`: `cancelado` como estado válido de un plan.
9. `internal/planes/servicio.go`: al pasar un plan a `cancelado`, pide anular sus pagos por confirmar mediante una interfaz conectada con un setter. No cambia la interfaz `Repositorio`.
10. `main.go`: conecta la anulación de pagos al servicio de planes y el reloj al servicio de pagos.
11. `internal/pagos/criterios_test.go` (nuevo): `TestCriterio8_...` (el nutricionista confirma el efectivo sin comprobante, el pago vence a las 2 horas con un reloj falso, un plan pagado en efectivo no se vuelve a pagar y uno vencido queda libre) y `TestCriterio9_...` (cancelar anula el pago por confirmar y la confirmación posterior responde 409 con el plan cancelado).

## Lo que no vamos a tocar en esta parte

- `pagos/`: el efectivo no pasa por el microservicio ni por la cola.
- Las pruebas que ya existen (`*_test.go`): no se modifican ni se borran. Las pruebas nuevas van en un archivo nuevo.
- El cliente web (`cliente/`): los criterios 8 y 9 se comprueban con pruebas. Si se agregan botones, irá después de `docs/hito3/listos-8-9.md`.
- Además actualizaremos `docs/openapi.yaml` y `docs/hito3/esquema.sql`, que no cuentan para la medición.
