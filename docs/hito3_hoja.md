# Hito 3 · Declaración y pagos

## Declaración del hito 3

Pareja: Santiago Joel Alvarez Mendoza · Alejandro Emilio Cedeño Zambrano  
Producto: NutriBalance, planes y seguimiento nutricional

### 1. Plataforma del cliente

- **Elegimos:** aplicación web responsive con React, Vite y TypeScript.
- **Por qué:** clientes y nutricionistas pueden usarla desde un navegador de computadora o celular, sin instalar una aplicación adicional. El producto utiliza WebSocket para avisos en tiempo real y el frontend consume la API por HTTP.
- **Cómo llega una persona desde una publicación:** el enlace abre la aplicación web con su código de campaña (`?ref=tiktok`), muestra el cupón de bienvenida y lo conserva hasta el registro y el pago.
- **Palabras de «Datos creíbles» legítimas en el negocio:** «prueba», en «Pago de prueba» y «tarjeta de prueba». El enunciado exige que el formulario de pago diga «Pago de prueba» y que solo acepte las tarjetas de prueba.

### 2. Contrato de los mensajes de pagos

- **La cola:** tabla de pendientes `cola.mensajes` en la base de la API. Elegimos esta opción porque permite guardar la solicitud y el mensaje `cobro_pedido` dentro de una misma transacción, sin introducir todavía un broker externo.

| Mensaje | Campos | Lo publica | Lo consume |
|---|---|---|---|
| `cobro_pedido` | `clave: texto`, `plan_id: entero`, `monto: entero en centavos`, `cupon: texto`, `tarjeta: texto` | API | pagos |
| `cobro_resuelto` | `clave: texto`, `plan_id: entero`, `estado: aprobado o rechazado`, `monto_cobrado: entero en centavos`, `motivo: texto` | pagos | API |

- **Clave de idempotencia:** `clave`, respaldada por la restricción `UNIQUE` de `solicitudes_pago` en la API y por la `PRIMARY KEY` de `cobros` en la base independiente de pagos.
- **Un pago activo por plan:** el índice único parcial `solicitudes_pago_un_pago_activo` impide dos solicitudes `pendiente` o `aprobado` del mismo plan; un segundo intento responde `409 pago_en_curso`.
- **Prueba:** `TestMismoPagoDosVecesSeCobraUnaVez`, en `pagos/internal/cobros`. La acompaña `TestCobroCortadoEnProcesandoSeTerminaAlReintentar` (un cobro cortado a mitad de camino se termina con la misma clave y una sola llamada a la pasarela).
- **Estado pagado:** un plan pasa de `activo` a `pagada` únicamente cuando la API recibe `cobro_resuelto` con estado `aprobado`. Un `PATCH` HTTP no puede asignar manualmente `pagada`.

## Flujo implementado

```text
Cliente → POST /planes/{id}/pago
API → guarda solicitud_pago + cobro_pedido en una transacción
API → responde 202 pendiente
pagos → cobra la tarjeta simulada y publica cobro_resuelto
API → actualiza solicitud_pago, cambia el plan y avisa por WebSocket
```

## Resiliencia

- Con `pagos` detenido, `POST /planes/{id}/pago` responde `202` y el pago queda `pendiente`; la pantalla del cliente lo muestra en texto y lo vuelve a consultar cada 5 s.
- Al volver `pagos`, revisa la cola cada 2 s y atiende hasta 20 mensajes por vuelta, así lo pendiente se procesa en menos de un minuto sin reenviar nada.
- Un mensaje que falla no bloquea a los demás: queda pendiente con `intentos`, `ultimo_error` y `siguiente_intento` (espera de 2 s por intento, como máximo 30 s), y la cola sigue con el resto.
- `cobro_resuelto` es idempotente en la API: si el mensaje se repite, o un intento anterior guardó el resultado sin alcanzar a marcar el plan, vuelve a aplicar el pago aprobado y el plan termina en `pagada`. Pruebas: `TestAprobadoRepetidoTerminaDeMarcarElPlan` y `TestPagoAprobadoDeUnPlanFinalizadoNoTrabaLaCola`, en `internal/pagos`.

## Avisos del WebSocket por pagos

| Tipo | Cuándo | Lo recibe |
|---|---|---|
| `pago_aprobado` (con `estado: pagada`) | La API aplica un `cobro_resuelto` aprobado y el plan pasa a `pagada` | El dueño del plan |
| `pago_rechazado` | La API recibe un `cobro_resuelto` rechazado | El dueño del plan |

Tarjetas de prueba (la API rechaza cualquier otra con `422 tarjeta_no_permitida`, antes de guardar nada):

- `4242 4242 4242 4242`: aprobado.
- `4000 0000 0000 0002`: rechazado.

El cupón `BIENVENIDA10` aplica 10 % de descuento. El precio temporal del plan es 3000 centavos.

## Integración continua

El workflow `.github/workflows/hito3.yml` ejecuta `go test` y `go vet` en la API,
`go test` y `go vet` en `pagos/`, además de lint, pruebas y build del cliente web.
También ejecuta `govulncheck` en ambos módulos Go.

## Llegada desde una red social: el embudo

| Paso | Qué pasa | Dónde queda |
|---|---|---|
| 1. Llega | Abre `https://<cliente>/?ref=tiktok`. El cliente web guarda el origen y la hora de llegada en el navegador. | `localStorage` (`nutribalance.llegada`) |
| 2. Recibe el cupón | El inicio de sesión y el registro muestran el cupón `BIENVENIDA10` en un elemento con `data-cupon`. | Pantallas `/login` y `/registro` |
| 3. Se registra | `POST /registro` envía `origen` y `llego_en`. La API crea la cuenta de cliente, guarda el origen en `usuarios.origen` y crea la fila del embudo. | `usuarios`, `eventos_embudo` (`llego_en`, `registrado_en`) |
| 4. Paga con el cupón | El pago trae el cupón ya escrito. Cuando `cobro_resuelto` llega aprobado y el monto bajó, la API marca `completado_en` y el `cupon`. | `eventos_embudo` (`completado_en`, `cupon`) |

Una visita sola no crea filas: solo cuenta quien se registró. La consulta del embudo por origen es:

```sql
SELECT origen,
       count(*)                AS registrados,
       count(completado_en)    AS pagaron_con_cupon,
       min(llego_en)           AS primera_llegada,
       max(completado_en)      AS ultimo_pago
FROM eventos_embudo
GROUP BY origen
ORDER BY registrados DESC;
```

- **Aviso de privacidad:** ruta `/privacidad`, enlazada desde el registro, con los seis títulos del enunciado. El registro pide nombre, correo, usuario y contraseña; aceptar contacto es una casilla opcional, desmarcada por defecto. Nunca pide la cédula.
- **Analítica de un tercero:** Cloudflare Web Analytics. Se carga solo si el build tiene `VITE_CF_ANALYTICS_TOKEN` (el token es público, va en la página).
- **Tarjeta al compartir:** `og:title`, `og:description` y `og:image` (`/og.png`, 1200 × 630) en `cliente/index.html`. En el build publicado, `VITE_URL_PUBLICA` completa la dirección absoluta de la imagen.
