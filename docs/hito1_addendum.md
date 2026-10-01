# Hito 1 · Addendum técnico

**Pareja:** Santiago Joel Alvarez Mendoza · Alejandro Emilio Cedeño Zambrano  
**Paralelo:** Aplicación para el Servidor Web A

## A. Estructura del proyecto

```text
.
├── main.go                         # Configura la base de datos, las rutas y el servidor HTTP.
├── go.mod                          # Módulo y dependencias de Go.
├── go.sum                          # Versiones verificadas de las dependencias.
├── .env.example                    # Plantilla de variables de entorno; no contiene credenciales reales.
├── pruebas.sh                      # Pruebas del contrato HTTP de talleres anteriores.
├── Deficit Calorico API/           # Colección de solicitudes para probar la API.
│   ├── opencollection.yml          # Configuración de la colección.
│   ├── Crear plan.yml              # Solicitud de creación de un plan.
│   └── Listar planes.yml           # Solicitud de listado de planes.
├── internal/
│   ├── config/                     # Lectura y validación de la configuración.
│   ├── middleware/                 # Registro de peticiones y recuperación de errores inesperados.
│   ├── planes/                     # Modelos, datos de ejemplo, rutas y manejadores de clientes y planes.
│   ├── respuesta/                  # Formato JSON común para respuestas correctas y errores.
│   └── tickets/                    # Código de apoyo de un taller anterior.
└── docs/                           # Ficha del negocio, addendum y decisiones técnicas.
```

## B. Configuración y secretos

| Variable | Para qué sirve | Ejemplo (sin datos reales) |
|----------|----------------|----------------------------|
| `DATABASE_URL` | Cadena de conexión a PostgreSQL. Es obligatoria. | `host=localhost user=postgres password=CAMBIE_ESTO dbname=deficit_calorico port=5432 sslmode=disable` |
| `PUERTO` | Puerto donde escucha el servidor. Si no se define, usa `8080`. | `8080` |
| `TIEMPO_ESPERA_SEGUNDOS` | Tiempo máximo para leer los encabezados de una petición. Debe ser entero positivo; por defecto usa `5`. | `5` |

**Archivo de ejemplo:** `.env.example`. Cada integrante debe copiarlo a `.env` y completar localmente la conexión a su base de datos. `.env` está excluido del control de versiones, pero `.env.example` también está siendo ignorado por la regla `.env.*` y todavía no está versionado; habrá que corregir esa regla o agregar el ejemplo al repositorio antes de entregar. Además, el README contiene una cadena de conexión con una contraseña escrita directamente: hay que confirmar que sea un valor de ejemplo y sustituirla por un marcador antes de publicar el repositorio. No se debe subir `.env` ni incluir contraseñas reales en capturas o documentación.

## C. Pruebas

El repositorio contiene seis funciones de prueba, con doce casos contando sus subpruebas. La corrida de `go test ./...` terminó correctamente: los paquetes `config` y `planes` reportan `ok`, y los demás no tienen archivos de prueba.

| Prueba | Qué caso cubre |
|--------|----------------|
| `TestCargarSinDatabaseURLFalla` | La configuración devuelve un error claro cuando falta `DATABASE_URL`. |
| `TestManejadorCrearRechazaJSONInvalido` | `POST /planes` rechaza JSON malformado y campos desconocidos con `400 json_invalido`. |
| `TestManejadorCrearRechazaDatosInvalidos` | `POST /planes` rechaza nombre vacío, calorías fuera del rango configurado y estado no permitido con `422 datos_invalidos`. |
| `TestManejadorListarRechazaEstadoInvalido` | `GET /planes?estado=...` rechaza un estado no permitido con `422 estado_invalido`. |
| `TestManejadoresRechazanIDInvalido` | `GET /planes/{id}` rechaza IDs cero, negativos o no numéricos con `400 id_invalido`. |
| `TestManejadorActualizarRechazaCuerpoInvalido` | `PUT /planes/{id}` rechaza un cuerpo JSON malformado con `400 json_invalido`. |

**Captura de `go test ./...`:** ![Pruebas](hito1_pruebas.png)

## D. Boceto de la pantalla principal

Panel principal del nutricionista, consumidor de `GET /planes`. Muestra cliente, nombre del plan, calorías diarias y estado con datos ficticios.

![Boceto del panel de planes](hito1_boceto.png)

## E. Diagrama de secuencia del caso de uso principal

Caso: el cliente solicita un plan enviando el estado `solicitado`. La validación de campos y la existencia del cliente están implementadas; la autenticación y la autorización por rol todavía no están implementadas. La API acepta cualquier estado permitido al crear un plan, por lo que todavía no fuerza que toda creación empiece en `solicitado`.

## F. Capturas de respuestas

Se realizaron las dos solicitudes contra el servidor local; las imágenes muestran el comando, el código HTTP y el cuerpo JSON devuelto.

**Caso correcto (`POST /planes`, HTTP 201):** ![Respuesta HTTP 201](hito1_respuesta_ok.png)

**Caso con error de validación (`POST /planes`, HTTP 422):** ![Respuesta HTTP 422](hito1_respuesta_error.png)
