# Proyecto de alimentacion para deficit calorico

Servidor HTTP en Go para gestionar planes de alimentación y seguimiento nutricional orientados a déficit calórico.

**Hilo Servidor - ULEAM - Periodo 2026-2**  
Aplicaciones Web II (TDI-610) - Aplicacion para el Servidor Web (IS-503)

## Integrantes

| Integrante | Usuario de GitHub | Paralelo |
| --- | --- | --- |
| [Alvarez Mendoza Santiago Joel] | [usuario] | [Servidor Web A] |
| [Cedeño Zambrano Alejandro Emilio] | [usuario] | [Servidor Web A] |

## El producto

El negocio ofrece planes de alimentacion para personas que buscan deficit calorico. Un cliente puede tener varios planes, y cada plan pasa por estados como `solicitado`, `en_revision`, `activo`, `pagada` y `finalizado`.

## Como levantar el servidor

Antes de levantar el servidor, cree la base de datos en PostgreSQL y configure las variables de `.env` a partir de `.env.example`:

```sql
CREATE DATABASE deficit_calorico;
```

La conexión se configura mediante `DATABASE_URL`. También debe definir una clave de firma JWT y las contraseñas de las cuentas de demostración en `CLAVE_FIRMA`, `CLIENTE_DEMO_CLAVE`, `CLIENTE_DOS_DEMO_CLAVE` y `NUTRICIONISTA_DEMO_CLAVE`.

Las cuentas `cliente_demo`, `cliente_dos_demo` y `nutricionista_demo` se crean desde esas variables cuando arranca el servidor.

Para crear las tablas desde cero y cargar datos de ejemplo:

```bash
go run . -reset
```

Para arrancar sin borrar datos:

```bash
go run .
```

El servidor responde en `http://localhost:8080`.

Requisitos: Go 1.27.1 o superior, PostgreSQL y sqlc 1.31.1 para regenerar el adaptador.

## Despliegue

La versión publicada usa tres servicios en Render desde la rama `hito3`:

- Cliente estático: https://nutribalance-cliente.onrender.com
- API: https://nutribalance-api-56gx.onrender.com
- Microservicio de pagos: https://nutribalance-pagos.onrender.com

Las bases de producción son PostgreSQL en Neon: `my-first-project` para la API y
`nutribalance-pagos` para pagos. Los secretos se configuran únicamente en Render.

Variables principales de la API: `DATABASE_URL`, `PUERTO`, `ORIGEN_FRONT`,
`CLAVE_FIRMA`, `CLIENTE_DEMO_CLAVE`, `CLIENTE_DOS_DEMO_CLAVE`,
`NUTRICIONISTA_DEMO_CLAVE`, `AUTO_MIGRATE`, `TIEMPO_ESPERA_SEGUNDOS`,
`LIMITE_IA_POR_HORA`, `PROVEEDOR_IA`, `GEMINI_API_KEY` y `GROQ_API_KEY`.
Pagos usa `PAGOS_DATABASE_URL` y `COLA_URL`. El cliente usa las variables
`VITE_API_URL`, `VITE_WS_URL`, `VITE_URL_PUBLICA`, `VITE_CUPON_BIENVENIDA` y
`VITE_CF_ANALYTICS_TOKEN`.

## Base de datos

La base usa GORM y PostgreSQL. Además de `clientes`, `planes` y `cuentas`, la migración `db/migraciones/014_modelo_completo.sql` crea usuarios, objetivos, alimentos, comidas y seguimiento. La migración `015_unificar_planes.sql` convierte `planes` en la única fuente para el flujo de estados y la vista completa. sqlc y el repositorio de seguimiento consultan esa misma tabla.

Para regenerar el código después de cambiar el esquema o las consultas:

```bash
sqlc generate
```

## Forma de respuesta

Todas las respuestas usan una de estas formas:

```json
{ "ok": true, "datos": {} }
```

```json
{ "ok": false, "error": { "codigo": "codigo_estable", "mensaje": "mensaje para personas" } }
```

## Rutas

| Metodo | Ruta | Exito | Errores posibles |
| --- | --- | --- | --- |
| GET | `/clientes` | 200 lista de clientes con sus planes (`Preload`) | 500 `error_base` |
| GET | `/planes` | 200 lista de planes | 422 `estado_invalido` - 500 `error_base` |
| GET | `/planes?estado=activo` | 200 planes filtrados con consulta parametrizada | 422 `estado_invalido` - 500 `error_base` |
| POST | `/planes` | 201 plan creado | 400 `json_invalido` - 422 `datos_invalidos` - 422 `cliente_no_existe` - 500 `error_base` |
| GET | `/planes/{id}` | 200 plan | 400 `id_invalido` - 404 `no_encontrado` - 500 `error_base` |
| PUT | `/planes/{id}` | 200 plan actualizado | 400 `id_invalido` - 400 `json_invalido` - 404 `no_encontrado` - 422 `datos_invalidos` - 500 `error_base` |
| DELETE | `/planes/{id}` | 200 mensaje de borrado | 400 `id_invalido` - 404 `no_encontrado` - 500 `error_base` |
| GET | `/usuarios` | 200 usuarios; solo nutricionista | 401 - 403 - 500 |
| GET | `/objetivos` | 200 objetivos permitidos | 401 - 500 |
| GET | `/alimentos` | 200 catálogo nutricional | 401 - 500 |
| GET | `/planes-alimenticios` | 200 planes permitidos | 401 - 500 |
| GET | `/planes-alimenticios/{id}/comidas` | 200 comidas del plan | 400 - 401 - 403 - 404 - 500 |
| GET | `/comidas/{id}/detalles` | 200 alimentos y cantidades | 400 - 401 - 403 - 404 - 500 |
| GET, POST | `/consumos` | 200 lista o 201 registro | 400 - 401 - 403 - 422 - 500 |
| GET, POST | `/actividades-fisicas` | 200 lista o 201 registro | 400 - 401 - 403 - 422 - 500 |
| GET, POST | `/registros-peso` | 200 lista o 201 registro | 400 - 401 - 403 - 422 - 500 |
| GET | `/mi-perfil` | 200 perfil autenticado | 401 - 404 - 500 |
| GET | `/salud` | 200 API disponible | 404 - 503 |
| POST, PUT | `/objetivos`, `/objetivos/{id}` | 201/200 objetivo; solo nutricionista | 400 - 401 - 403 - 404 - 422 |
| POST | `/planes-alimenticios/{id}/comidas` | 201 comida; solo nutricionista | 400 - 401 - 403 - 404 - 422 |
| PUT, DELETE | `/comidas/{id}` | 200 comida; solo nutricionista | 400 - 401 - 403 - 404 - 422 |
| POST | `/comidas/{id}/detalles` | 201 detalle; solo nutricionista | 400 - 401 - 403 - 404 - 422 |
| PUT, DELETE | `/detalles-comida/{id}` | 200 detalle; solo nutricionista | 400 - 401 - 403 - 404 - 422 |
| GET | `/explotar` | - | 500 `error_interno` |
| * | ruta inexistente | - | 404 `ruta_inexistente` |
| * | metodo no soportado | - | 405 `metodo_no_permitido` |

Ejemplo de cuerpo para crear un plan:

```json
{
  "ClienteID": 1,
  "Nombre": "Plan semanal bajo en calorias",
  "CaloriasDiarias": 1600
}
```

El servidor asigna el ID y crea el plan con estado `solicitado`. `PUT /planes/{id}` solo recibe `Nombre` y `CaloriasDiarias`; el estado se cambia con `PATCH`.

Revision cruzada: pendiente de ejecutar con otra pareja.

## Como correr las pruebas

```bash
go test ./...
```

Para probar desde PowerShell:

```powershell
Invoke-WebRequest -Uri "http://localhost:8080/planes" -Method POST -ContentType "application/json" -Body '{"ClienteID":1,"Nombre":"Plan semanal bajo en calorias","CaloriasDiarias":1600,"Estado":"solicitado"}'
```

Filtro seguro por estado:

```powershell
Invoke-WebRequest -Uri "http://localhost:8080/planes?estado=activo"
```

## Convenciones del repositorio

- Un commit de cada integrante como minimo por taller; el commit de cierre se hace en clase.
- Mensajes de commit: que cambio y por que, entendibles sin el autor presente.
- Uso de IA declarado en el cuerpo del commit: una linea con que herramienta y para que parte.
- Ningun secreto en el codigo ni en el historial: la configuracion se externaliza desde la semana 4.

## Estructura

```text
docs/ficha_negocio.md   -> ficha del negocio
docs/decisiones.md      -> decisiones tecnicas de los talleres
internal/middleware/    -> middleware propios de registro y recuperacion
internal/planes/         -> modelos, semilla y CRUD del negocio
internal/seguimiento/    -> modelo completo, permisos y registros de seguimiento
internal/almacen/        -> adaptadores de persistencia GORM y sqlc
internal/almacen/filas/  -> código generado por sqlc; no editar a mano
internal/respuesta/     -> envoltura JSON unica para exitos y errores
internal/tickets/       -> codigo de apoyo de la semana 2
pruebas.sh              -> script de revision del contrato HTTP de S2
main.go                 -> conexion, migracion y rutas
db/                      -> esquema y consultas SQL para sqlc
docs/taller10/           -> evidencias y notas del taller
```
