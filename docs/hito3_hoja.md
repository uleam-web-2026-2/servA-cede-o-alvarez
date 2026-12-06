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
- **Cierre condicionado al pago:** un plan `activo` no puede pasar directamente a `finalizado`; primero debe pasar a `pagada` mediante un pago aprobado.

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

## 7 · La IA

- **La función:** «Anotar con una frase». El cliente escribe lo que comió («desayuné avena con un banano») y la API devuelve los consumos sugeridos del catálogo, con sus gramos. La IA no guarda nada: la persona revisa la sugerencia y la confirma con `POST /consumos`, o lleva cada alimento al formulario para ajustarlo.
- **Ruta:** `POST /consumos/interpretar`, solo el rol cliente, con sesión.

```json
{"texto": "desayuné avena con un banano y en el almuerzo una pechuga de pollo"}
```

Respuesta `200`:

```json
{"ok": true, "datos": {"consumos": [
  {"alimento_id": 1, "nombre": "Avena", "cantidad_g": 40},
  {"alimento_id": 2, "nombre": "Banano", "cantidad_g": 120},
  {"alimento_id": 3, "nombre": "Pechuga de pollo", "cantidad_g": 150}]}}
```

- **Los dos proveedores:** Google Gemini (`gemini-3.5-flash-lite`) y Groq (`llama-3.3-70b-versatile`). El negocio (`internal/asistente`) solo conoce la interfaz `Modelo`; cada proveedor es un adaptador en `internal/modelos`.
- **La variable que los cambia:** `PROVEEDOR_IA=gemini` o `PROVEEDOR_IA=groq`. Las claves van en `GEMINI_API_KEY` y `GROQ_API_KEY` (solo en `.env.compose` y en Render). Si un modelo deja de existir o de ser gratuito, se cambia con `GEMINI_MODELO` o `GROQ_MODELO`, sin tocar el código.
- **El límite:** 10 llamadas por hora por usuario (`LIMITE_IA_POR_HORA`); pasado el límite, `429` con «Usaste el asistente muchas veces en la última hora…».
- **Si el modelo falla o tarda:** al modelo se le dan 4 segundos (`TIEMPO_ESPERA_SEGUNDOS` menos uno). Pasado ese tiempo, o con una clave mala, la API responde `503` con «El asistente no está disponible en este momento. Puedes registrar el consumo a mano.». Si el modelo responde algo que no es un consumo válido del catálogo (alimento inventado, cantidad absurda), `422`.
- **Qué se envía al modelo:** solo la frase y el catálogo de alimentos. Nunca el nombre, el correo ni el token de la persona.
- **Registro:** cada llamada escribe con `slog` el usuario, los milisegundos, el número de letras y el resultado (`ok`, `no_entendido`, `no_disponible`, `limite`). El detalle del error del proveedor va al registro, no al usuario; la frase y las claves nunca se registran.
- **Pruebas:** `internal/asistente` (un modelo falso que responde, tarda o falla), `internal/modelos` (proveedores falsos con `httptest` y la forma exacta de cada API) e `internal/transporte` (`429` por usuario, `503` a tiempo, `401` y `403`). Corren en la integración continua sin claves.

## 6 · Reportes por GraphQL

`POST /graphql`, con el esquema en `docs/esquema.graphql`. Solo el **nutricionista**: sin token responde `401` y con el rol cliente, `403`. El resto de la API sigue siendo REST. La pantalla es `/admin/reportes` y los textos de las consultas están en `cliente/src/api/reportes.ts`.

Planes por estado (rol nutricionista):

```graphql
query PlanesPorEstado {
  planesPorEstado {
    estado
    cantidad
  }
}
```

Alimentos más consumidos (rol nutricionista; variables `{"limite": 5}`):

```graphql
query AlimentosMasConsumidos($limite: Int) {
  alimentosMasConsumidos(limite: $limite) {
    alimento {
      id
      nombre
    }
    veces
    gramosTotales
    clientes
  }
}
```

Llegadas por origen del embudo (rol nutricionista):

```graphql
query EmbudoPorOrigen {
  embudoPorOrigen {
    origen
    registrados
    pagaronConCupon
    conversion
  }
}
```

- **Límite:** profundidad máxima **6**, configurada en el código con `graphql.MaxDepth(ProfundidadMaxima)` en `internal/reportesgql/reportesgql.go`. Se revisa antes de ejecutar la consulta.
- **El esquema permite pasarlo** (un plan tiene su cliente y el cliente, sus planes). Esta consulta tiene profundidad 8 y se rechaza con `errors` y sin `data`:

```graphql
{ planesPorEstado { planes { cliente { planes { cliente { planes { cliente { nombre } } } } } } } }
```

## 7 · Servidor MCP

- **Dirección:** `POST /mcp` en la misma API (Streamable HTTP, sin sesiones guardadas). El token es el mismo de `POST /login`, en la cabecera `Authorization: Bearer <token>` o en la dirección `…/mcp?token=<token>`. Sin token o con uno inválido, `401`.
- **Cómo actúa:** cada herramienta llama al servicio de planes con la persona del token (`planes.Visor`), nunca a la base. Las reglas de permiso están en el servicio (`CambiarEstadoPor`, `CrearPor`, `ListarPara`, `BuscarPara`), las mismas que usa la API. El paquete `internal/herramientas` no importa gorm, `database/sql` ni sqlc.
- **Registro:** cada llamada escribe con `slog` la herramienta, el usuario y el resultado; nunca el token.

| Herramienta | Qué hace | Cambia algo | Argumentos de ejemplo | Quién no la puede usar |
|---|---|---|---|---|
| `mis_planes` | Lista los planes que la persona puede ver (los suyos o, si es nutricionista, todos) | No | `{"estado": "activo"}` | — |
| `ver_plan` | Muestra un plan por su número | No | `{"id": 7}` | Un cliente con un plan ajeno: `404`, como en la API |
| `solicitar_plan` | Crea una solicitud de plan: el cliente, a su nombre; el nutricionista, para el cliente que indique | Sí | `{"nombre": "Plan semanal", "calorias_diarias": 1600}` | — (el cliente no puede crearlo para otra persona: se ignora `usuario_cliente_id`) |
| `cambiar_estado` | Cambia el estado con la máquina de estados de la API; el dueño recibe el aviso por WebSocket | Sí | `{"id": 7, "estado": "en_revision"}` | El **cliente**: `403` y el plan no cambia |

Quedan fuera borrar un plan (no se deshace). El pago se solicita con tarjeta, efectivo o DeUna según el cambio del cliente documentado en la parte 9.

## 9 · El cambio del cliente

- **Pull request:** «Cambio del cliente», de `cambio-del-cliente` hacia `hito3` (la rama principal), abierto sin fusionar: https://github.com/uleam-web-2026-2/servA-cede-o-alvarez/pull/2.
- **Qué pidió el cliente:** pagar también en efectivo en el local y con DeUna, con vencimiento si nadie confirma (2 horas el efectivo, 24 horas DeUna), y que cancelar un plan con el pago por confirmar anule ese pago.
- **Cómo quedó en nuestro producto:** el registro que se paga es el plan. Agregamos el estado `cancelado` (desde solicitado, en revisión o activo). El efectivo y DeUna no pasan por el microservicio de pagos: los confirma el nutricionista con `POST /planes/{id}/pago/confirmar` (DeUna con el número de comprobante) y el plan pasa a `pagada` igual que con tarjeta, con el aviso por WebSocket. El vencimiento se decide en el servicio con un reloj que las pruebas adelantan. Los reportes de GraphQL tienen `pagosPorMedio`.
- **Pruebas:** `TestCriterio8_…` y `TestCriterio9_…` (en `internal/pagos/criterios_test.go`), `TestCriterio1_…`, `TestCriterio2_…`, `TestCriterio4_…` y `TestCriterio5_…` (en `internal/pagos/criterios_deuna_test.go`) y `TestCriterio7_…` (en `internal/reportesgql/criterio7_test.go`). No se modificó ninguna prueba que existiera antes del cambio ni ningún archivo de `pagos/`.

Predicción (commit `2c20c50`) frente a lo que tocamos de verdad para los criterios 8 y 9 (hasta el commit `9fc0ee4`, `docs/hito3/listos-8-9.md`), sin contar `docs/`:

| Archivo | Predicho | Tocado |
|---|---|---|
| `db/migraciones/022_pagos_efectivo_y_cancelacion.sql` | Sí | Sí |
| `compose.yaml` | Sí | Sí |
| `internal/pagos/modelo.go` | Sí | Sí |
| `internal/pagos/servicio.go` | Sí | Sí |
| `internal/pagos/manejador.go` | Sí | Sí |
| `internal/almacen/pagos.go` | Sí | Sí |
| `internal/planes/estado.go` | Sí | Sí |
| `internal/planes/modelos.go` | Sí | Sí |
| `internal/planes/servicio.go` | Sí | Sí |
| `main.go` | Sí | Sí |
| `internal/pagos/criterios_test.go` | Sí | Sí |

Resultado: 11 de 11 archivos tocados estaban en la predicción (100 %) y se tocaron 11 de los 11 predichos (100 %). En esa parte se agregaron 723 líneas y se borraron 12.
