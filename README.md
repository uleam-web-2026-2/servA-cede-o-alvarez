# Proyecto de alimentacion para deficit calorico

Servidor HTTP en Go para gestionar clientes y planes de alimentacion orientados a deficit calorico.

**Hilo Servidor - ULEAM - Periodo 2026-2**  
Aplicaciones Web II (TDI-610) - Aplicacion para el Servidor Web (IS-503)

## Integrantes

| Integrante | Usuario de GitHub | Paralelo |
| --- | --- | --- |
| [Apellidos Nombres] | [usuario] | [Servidor Web A / Web II A / Web II B] |
| [Apellidos Nombres] | [usuario] | [Servidor Web A / Web II A / Web II B] |

## El producto

El negocio ofrece planes de alimentacion para personas que buscan deficit calorico. Un cliente puede tener varios planes, y cada plan pasa por estados como `solicitado`, `en_revision`, `activo` y `finalizado`.

## Como levantar el servidor

Antes de levantar el servidor, cree la base de datos en PostgreSQL:

```sql
CREATE DATABASE deficit_calorico;
```

La conexion configurada en `main.go` usa:

```text
host=localhost port=5432 user=postgres password=Sam@123xd dbname=deficit_calorico
```

Para crear las tablas desde cero y cargar datos de ejemplo:

```bash
go run . -reset
```

Para arrancar sin borrar datos:

```bash
go run .
```

El servidor responde en `http://localhost:8080`.

Requisitos: Go 1.22 o superior y PostgreSQL funcionando.

## Base de datos

La base usa GORM y PostgreSQL. `AutoMigrate` crea las tablas `clientes` y `planes`; `planes` tiene la clave foranea `cliente_id`.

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
| GET | `/explotar` | - | 500 `error_interno` |
| * | ruta inexistente | - | 404 `ruta_inexistente` |
| * | metodo no soportado | - | 405 `metodo_no_permitido` |

Ejemplo de cuerpo para crear un plan:

```json
{
  "ClienteID": 1,
  "Nombre": "Plan semanal bajo en calorias",
  "CaloriasDiarias": 1600,
  "Estado": "solicitado"
}
```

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
internal/respuesta/     -> envoltura JSON unica para exitos y errores
internal/tickets/       -> codigo de apoyo de la semana 2
pruebas.sh              -> script de revision del contrato HTTP de S2
main.go                 -> conexion, migracion y rutas
```
