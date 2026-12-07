# Decisiones del taller S2

## D1 · Orden de los middleware

- **Decisión:** Registro afuera y Recuperacion adentro (`r.Use(middleware.Registro)` antes de `r.Use(middleware.Recuperacion)`).
- **Por qué:** Registro necesita ejecutarse despues del handler para saber el codigo HTTP final y la duracion. Si Recuperacion queda adentro, atrapa el panico, escribe el 500 y devuelve el control a Registro para que tambien registre esa peticion.
- **Alternativa descartada:** Recuperacion afuera y Registro adentro. En ese orden, el panico salta por encima de Registro y la peticion que falla no queda registrada.
- **Cómo lo comprobamos:** `GET /explotar` devuelve 500 con envoltura y el log muestra una linea `GET /explotar -> 500`.

## D2 · Código para JSON roto frente a datos inválidos

- **Decisión:** JSON roto o fuera del esquema responde 400 `cuerpo_malformado`; datos de negocio invalidos responden 422 `datos_invalidos`.
- **Por qué:** 400 indica que el servidor no pudo interpretar el cuerpo como una peticion valida. 422 indica que el JSON se entendio, pero el titulo o la prioridad violan reglas del dominio.
- **Alternativa descartada:** Usar 400 para todo. Funcionaria, pero el cliente no podria distinguir un problema de formato de un problema de reglas de negocio.
- **Cómo lo comprobamos:** `POST /tickets` con `{"titulo": "x` responde 400; con `{"titulo":"abc","prioridad":"alta"}` o prioridad `urgente` responde 422.

## D3 · Campos desconocidos en el cuerpo

- **Decisión:** Los campos desconocidos se rechazan con 400 `cuerpo_malformado`.
- **Por qué:** El cliente no debe poder enviar campos que el servidor no acepta, como `estado`, porque el ticket siempre debe nacer en `abierto`.
- **Alternativa descartada:** Ignorar campos desconocidos. Es mas tolerante, pero oculta errores del cliente y puede hacer creer que un campo fue aplicado cuando no lo fue.
- **Cómo lo comprobamos:** `POST /tickets` con `estado:"cerrado"` en el cuerpo responde 400 y no crea el ticket.

## D4 · Cuerpo demasiado grande

- **Decisión:** Un cuerpo mayor a 1 MB responde 413 `cuerpo_demasiado_grande`.
- **Por qué:** Es mas claro que devolver 400: el cuerpo si era una peticion HTTP, pero excedio el limite aceptado para este servidor.
- **Alternativa descartada:** Tratarlo como `cuerpo_malformado` con 400. Tambien rechaza el ticket, pero no comunica el motivo real.
- **Cómo lo comprobamos:** `pruebas.sh` genera un JSON con titulo de 2 MB y confirma que el servidor responde 413.

# Decisiones del taller S3

## D3 · ¿Qué campos se pueden cambiar al actualizar?

**Opciones:** permitir cambiar todos los campos del plan, incluido `ClienteID`, o permitir cambiar solo los datos propios del plan.

**Qué elegimos:** al actualizar un plan se pueden cambiar `Nombre`, `CaloriasDiarias` y `Estado`; no se puede cambiar `ClienteID`.

**Por qué, en nuestro negocio:** el plan pertenece al historial nutricional de un cliente. Si se cambia el cliente de un plan ya creado, se mezclan datos de seguimiento y se pierde trazabilidad.

**Qué pasaría con la otra opción:** permitir cambiar `ClienteID` podria mover un plan a otro cliente por error. Para corregir una asignacion equivocada, preferimos borrar el plan incorrecto y crear uno nuevo con el cliente correcto.

## Semana 7 · D1 · Qué nivel lleva cada ruta

| Ruta | Nivel | Por qué |
| --- | --- | --- |
| `POST /login` | Pública | Es la puerta para que el cliente o el nutricionista obtenga un token. |
| `GET /planes` | Con sesión | Los planes contienen información nutricional asociada a clientes y no deben consultarse de forma anónima. |
| `GET /planes/{id}` | Con sesión | La consulta de un plan requiere identificar al usuario que solicita la información. |
| `GET /clientes` | Con sesión | La lista de clientes contiene datos personales y solo debe estar disponible para usuarios autenticados. |
| `POST /planes` | Con sesión | La solicitud de un plan requiere una sesión para registrar una petición asociada a un cliente. |
| `PATCH /planes/{id}` | Solo `nutricionista` | Cambiar el estado representa una decisión profesional sobre la evolución del plan. |
| `PUT /planes/{id}` | Solo `nutricionista` | La modificación de los datos del plan debe quedar bajo control del profesional responsable. |
| `DELETE /planes/{id}` | Solo `nutricionista` | Eliminar un plan puede afectar el historial nutricional del cliente. |

## Semana 7 · D2 · La ruta de un solo rol

**Decisión:** `PATCH /planes/{id}` es una ruta exclusiva del rol `nutricionista`.

**Por qué:** el cambio de estado confirma que el plan fue revisado y aprobado profesionalmente. Si un cliente pudiera activarlo o finalizarlo, podría saltarse la revisión nutricional y alterar el seguimiento de su plan.

**Qué descartamos:** permitir que el cliente cambie directamente el estado. El cliente puede solicitar un plan, pero la revisión, activación y finalización corresponden al nutricionista.

## Semana 7 · D3 · La transición prohibida

**Transición:** de `solicitado` a `activo`.

**Por qué el negocio no la permite:** todo plan solicitado debe pasar primero por `en_revision`. Activarlo directamente permitiría utilizar un plan que todavía no ha sido evaluado por un nutricionista.

**Qué responde y dónde se valida:** responde `422` con el código `transicion_no_permitida`. La transición se valida en `internal/planes/estado.go`, mediante `puedePasar`, y se aplica en `internal/planes/manejadores.go`, dentro de `cambiarEstado`.

## Semana 8 · Estructura

**Estructura elegida:** organizamos la entidad principal `Plan` en tres responsabilidades: handler HTTP, servicio de negocio y repositorio de persistencia.

| Ubicación | Responsabilidad |
| --- | --- |
| `internal/planes/manejadores.go` | Recibe las peticiones HTTP, valida el formato de entrada, obtiene parámetros de la URL y construye las respuestas HTTP. |
| `internal/planes/servicio.go` | Coordina los casos de uso de `Plan`, especialmente el cambio de estado y sus reglas de negocio. No depende de HTTP. |
| `internal/planes/repositorio.go` | Concentra las operaciones de persistencia con GORM y PostgreSQL. |
| `internal/planes/estado.go` | Define la máquina de estados y determina si una transición está permitida. No conoce HTTP ni PostgreSQL. |
| `internal/planes/modelos.go` | Contiene los structs `Cliente` y `Plan`, además de los estados válidos. |

**Por qué:** esta separación evita mezclar el protocolo HTTP, las reglas del negocio y los detalles de la base de datos. También permite probar la máquina de estados sin levantar el servidor ni conectarse a PostgreSQL.

**Qué cambiaríamos si cambiara la base de datos:** modificaríamos principalmente `internal/planes/repositorio.go` y la configuración de conexión. Los handlers, el servicio, la máquina de estados y las pruebas de reglas del negocio no deberían cambiar porque no dependen directamente del motor de persistencia.

## Semana 10 · Transacciones

### D1 · El caso

Actualmente no hay un caso de uso implementado que escriba dos filas de negocio y que requiera una transacción explícita. Crear y actualizar un plan escriben una fila; cambiar el estado también guarda una sola fila. La semilla relaciona clientes y planes al iniciar el servidor, pero no es una operación iniciada por un usuario.

El caso equivalente a confirmar y cobrar, aplicado a nuestro negocio, sería **activar un plan y crear sus comidas**. La operación cambiaría el plan de `en_revision` a `activo` y registraría las comidas de ese plan. Si el cambio de estado se guarda pero falla la creación de una comida, el cliente tendría un plan activo incompleto. Por eso ambas escrituras deberían confirmarse o revertirse juntas.

Actualmente no lo implementamos porque `Comida` todavía es una entidad planificada y no existe como tabla activa ni como endpoint del servidor.

### D2 · Opciones que consideramos

1. Hacer que el servicio abra, confirme y revierta la transacción. Eso haría que el servicio conociera detalles de GORM o `database/sql` y complicaría el repositorio falso usado por sus pruebas.
2. Exponer en el repositorio una operación que agrupe el cambio del plan y la creación de sus comidas. Cada adaptador ejecutaría esa operación dentro de su propia transacción, mientras el servicio seguiría dependiendo solo de la interfaz.

### D3 · La que elegimos y por qué

Elegimos la segunda opción para la futura activación de un plan con sus comidas. El límite transaccional queda en el adaptador de persistencia: el adaptador GORM usaría una transacción de GORM y el adaptador sqlc usaría `BeginTx` y `Queries.WithTx`. El servicio conserva una dependencia únicamente sobre la interfaz del negocio.

### D4 · La que descartamos y por qué

Descartamos que el servicio administre `Begin`, `Commit` y `Rollback`: esos conceptos varían entre GORM y `database/sql`, filtrarían detalles del motor al caso de uso y exigirían que las pruebas falsas imitaran un ciclo de vida que no forma parte de la regla del negocio. Tampoco agregamos una entidad `Pago`, porque no forma parte del alcance actual del modelo.

### D5 · Con sqlc

Cuando se implemente `Comida`, el adaptador sqlc iniciaría una transacción con `BeginTx`, construiría las consultas con `Queries.WithTx(tx)`, cambiaría el estado del plan, insertaría sus comidas y haría `Commit`; ante cualquier error haría `Rollback`. El adaptador GORM usaría `DB.Transaction`. El servicio llamaría al mismo método del repositorio en ambos casos, así que su lógica y sus pruebas no cambiarían.

### D6 · Archivos

En esta entrega solo se documenta la decisión. No se agregan tablas, operaciones ni transacciones porque `Comida` todavía no está implementada. Si se implementa la activación de un plan con sus comidas, el cambio abarcaría la interfaz en `internal/planes/repositorio.go`, el servicio en `internal/planes/servicio.go`, los DTOs y las implementaciones de `internal/almacen` para GORM y sqlc. Las seis peticiones actuales no cambian.

## Semana 11 · El contenedor

### D1 · Qué entra en la imagen

La imagen final contiene únicamente el binario estático `/servidor`, construido en la primera etapa con Go 1.27 y `CGO_ENABLED=0`. La imagen final `deficit-api:latest` pesa aproximadamente 38.9 MB en disco y 11.7 MB de contenido, mientras que `deficit-api:compilacion` pesa aproximadamente 1.63 GB en disco y 389 MB de contenido. Las herramientas de compilación, el código fuente y las dependencias quedan en la etapa `compilacion`. El `.dockerignore` impide que `.env` y `.git` entren al contexto de construcción; sin esa exclusión, `.env` llegaría al contexto y podría terminar disponible durante la compilación.

### D2 · Dónde está la base, vista desde el contenedor

Dentro del contenedor, `localhost` apunta al propio contenedor de la API, no al PostgreSQL de la máquina. Para la prueba individual usamos `host.docker.internal`, que permite llegar al PostgreSQL publicado en el host. En un servidor real no dependeríamos de esa dirección: la API y la base deberían comunicarse mediante una red de Docker Compose y el nombre del servicio de base de datos.

### D3 · Los puertos

La opción `-p 8080:8080` publica el puerto `8080` de la máquina a través del puerto `8080` del contenedor. El número de la derecha debe coincidir con `PUERTO`, que es el puerto donde escucha la API dentro del contenedor. Si no coincide, Docker puede arrancar el contenedor, pero las peticiones no llegarán al servidor.

### D4 · La hora

Nuestra API actual no devuelve campos de fecha ni hora en sus respuestas, por lo que no observamos una diferencia horaria entre `go run` y el contenedor. En una futura versión sí afectaría a entidades como `RegistroPeso`, `Consumo`, `ActividadFisica` y `PlanAlimenticio`, porque contienen fechas y horas. En ese caso transportaríamos los instantes con zona horaria o UTC para evitar interpretaciones diferentes entre máquinas.

### D5 · Cómo encuentra la API a la base

En la ejecución standalone, `DATABASE_URL` usa `host.docker.internal` para que el contenedor pueda alcanzar PostgreSQL publicado en la máquina host. En Compose, la API usa `host=db`, porque `db` es el nombre DNS del servicio dentro de la red privada creada por Compose. No usamos `localhost` dentro de Compose: allí apuntaría al contenedor de la API.

### D6 · Orden de arranque

El servicio `db` tiene un healthcheck con `pg_isready`. `api` declara `depends_on` con la condición `service_healthy`, por lo que Compose espera a que PostgreSQL acepte conexiones antes de iniciar la API. Esto evita que el servidor falle durante la migración por una base que todavía está arrancando.

### D7 · Persistencia de datos

PostgreSQL usa el volumen nombrado `deficit-postgres-data`, montado en `/var/lib/postgresql`, que es la ruta compatible con la estructura versionada de PostgreSQL 18. El volumen conserva las tablas y filas cuando se recrean los contenedores. `docker compose down -v` lo elimina deliberadamente para repetir una prueba limpia.

### D8 · Manejo de secretos

`compose.yaml` no contiene contraseñas ni `CLAVE_FIRMA`. Los valores llegan desde `.env.compose`, un archivo local ignorado por Git. `.env.docker` se usa para la prueba standalone y también está ignorado. El `.dockerignore` evita que `.env` y los archivos locales de configuración entren al contexto de construcción.

### D9 · Puertos publicados

La API publica `PUERTO` del contenedor en el mismo puerto del host mediante `${PUERTO:-8080}:${PUERTO:-8080}`. PostgreSQL no publica su puerto hacia el host en Compose: la API lo alcanza internamente por `db:5432`. Así se mantiene la base dentro de la red del stack y solo se expone el endpoint HTTP.

## Semana 12 · La seguridad de la API

### D1 · Lo que encontramos y cerramos

La búsqueda produjo 19 coincidencias en el código Go. De ellas, 11 corresponden a operaciones o llamadas de persistencia que revisamos; las restantes son interfaces, configuración, rutas, mensajes o código sin SQL. No encontramos texto del cliente pegado directamente al SQL. El filtro usa `Where("estado = ?", estado)`, los identificadores se convierten con `strconv.Atoi` antes de consultar, `Delete` recibe un ID ya convertido y sqlc usa parámetros `$1`. La prueba con `estado=' OR 1=1 --` no devolvió registros adicionales; respondió `422` por estado inválido.

### D2 · El origen que puede leer nuestras respuestas

El origen permitido sale de `ORIGEN_FRONT`: en local es `http://localhost:5173` y en producción es `https://nutribalance-cliente.onrender.com`. Se mantiene una sola dirección, sin `/` final y sin `*`, porque permitiría que cualquier frontend leyera respuestas de la API. CORS está registrado inmediatamente después de crear el router, antes del guardia y de las rutas, para que las peticiones `OPTIONS` no reciban `401`. Desde `http://malo.example` no se entrega `Access-Control-Allow-Origin`, aunque `curl` puede ejecutar la petición porque no es un navegador.

### D3 · El límite del login

Limitamos `POST /login` a 5 intentos por minuto por IP. El límite se aplica solo al login porque es la operación costosa que procesa contraseñas con bcrypt; no debe bloquear las consultas normales ni las seis peticiones del Hito 2. En la ráfaga, los primeros cinco intentos respondieron `401` y el sexto respondió `429` con `Retry-After: 60`.

### D4 · Detrás de un proxy

La IP se obtiene con `middleware.ClientIPFromRemoteAddr`, desde la dirección real de la conexión. Si la API queda detrás de un proxy, todas las peticiones podrían parecer venir de la IP del proxy y compartirían el mismo límite. No confiamos directamente en `X-Forwarded-For`, porque el cliente puede escribir esa cabecera; solo se podría usar después de configurar una lista de proxies confiables.

## Semana 12 · Reto: mínimo privilegio en la base

### D5 · Con qué usuario se conecta la API

La API se conecta con el usuario `api_planes`, que no es superusuario ni dueño de las tablas. Tiene `CONNECT` sobre la base, `USAGE` sobre el esquema `public`, permisos `SELECT`, `INSERT`, `UPDATE` y `DELETE` sobre `clientes`, `planes` y `cuentas`, y permisos de uso sobre sus secuencias para poder generar IDs. Al intentar borrar `planes`, PostgreSQL respondió `ERROR: must be owner of table planes` y la transacción terminó con `ROLLBACK`.

### D6 · Quién crea y cambia las tablas

Las tablas las crea y modifica el usuario administrador durante la preparación de la base. La API se ejecuta con `AUTO_MIGRATE=false`, por lo que su usuario limitado no intenta ejecutar `AutoMigrate` ni necesita ser dueño de las tablas. Si cambia un modelo, primero se debe aplicar la migración con el usuario administrador y después volver a arrancar la API con `api_planes`.

### D7 · Lo que esto no frena

El usuario limitado evita que una inyección pueda borrar tablas, crear roles o administrar la base completa. Sin embargo, una inyección que logre ejecutarse con los permisos de `api_planes` todavía podría leer, insertar, modificar o borrar datos de las tablas autorizadas. Por eso el mínimo privilegio reduce el impacto, pero no reemplaza la parametrización de consultas.

## Semana 13 · los avisos en tiempo real

### D1 · Por qué WebSocket y no SSE ni sondeo

**Qué avisan y en qué sentido.** Cuando cambia el estado de un plan (`solicitado → en_revision → activo → pagada → finalizado`), el servidor le avisa al cliente dueño de ese plan con `{"tipo":"estado_cambiado","id":…,"estado":…}`. El aviso va en un solo sentido, del servidor al cliente: la página no manda nada por la conexión (`Conectar` usa `CloseRead`).

**Por qué no nos basta el sondeo.** Con sondeo, la página tendría que pedir `GET /planes` cada cierto tiempo. El aviso tardaría hasta un intervalo completo (por ejemplo, 30 s), y cada cliente conectado haría esas peticiones aunque su plan no cambie en días: casi todas responderían lo mismo.

**Por qué no SSE.** Para un aviso de un solo sentido, SSE bastaría. Quien se conecta hoy es el cliente desde el front en `http://localhost:5173`. `EventSource` solo existe en el navegador y tampoco deja poner `Authorization`, así que el token iría igual en la dirección. Elegimos WebSocket porque el hito 3 lo pide y porque tenemos prevista una app móvil para que el cliente siga su plan: allí no hay `EventSource`, y WebSocket tiene bibliotecas en todas las plataformas. No tenemos hoy mensajes del cliente hacia el servidor por esta conexión.

**Qué nos cuesta.** Una dependencia nueva (`github.com/coder/websocket`), una conexión abierta y una goroutine por cada pestaña conectada, y un canal con espacio para 8 avisos por conexión. Tuvimos que agregar `Hijack` al `grabador` de `internal/middleware/middleware.go`: sin eso, `Registro` no dejaba pasar de HTTP a WebSocket. La ruta queda fuera del guardia (D3) y los avisos viven en la memoria de una sola copia de la API (D2).

### D2 · Quién recibe cada aviso

**La llave del mapa.** `Avisos` (`internal/transporte/avisos.go`) guarda `canales map[string]...` con el **nombre de la cuenta** como llave: el `nombre` del token (`Sesion.Nombre`), que es único en la tabla `cuentas` (`cliente_demo`, `cliente_dos_demo`, `nutricionista_demo`).

**De dónde sale el dueño del plan.** Agregamos la columna `planes.dueno` (`Plan.Dueno`, migración `db/migraciones/013_planes_dueno.sql`). La llena `crear` en `internal/planes/manejadores.go` con `sesion.De(r).Nombre`. `CrearPlanPeticion` no tiene campo `Dueno`, así que el cuerpo no puede elegir otro dueño. No usamos `ClienteID` porque viene del cuerpo y apunta a la ficha nutricional de `clientes`, que no está unida a ninguna cuenta.

**Qué hicimos para que coincidan.** El dueño y la llave salen del mismo campo del mismo token, y `BuscarPlan` (sqlc) ahora devuelve `p.dueno`, así `CambiarEstado` llama `Enviar(plan.Dueno, …)` con el mismo texto con el que el cliente abrió `/ws`. Los planes anteriores quedaron con `dueno = ''`, y el servicio no avisa si no hay dueño.

**Si la conexión está lenta.** `Enviar` no espera: si el canal de esa conexión ya tiene 8 avisos sin entregar, el `select` con `default` descarta el nuevo. Así el `PATCH` no queda bloqueado mientras se tiene el mutex. El estado sí quedó guardado y el cliente lo ve al recargar `GET /planes`.

**Con dos copias de la API.** Cada copia tiene su propio mapa en memoria. Si el `PATCH` llega a la copia A y el cliente está conectado a la copia B, el aviso no le llega. Compartir los avisos entre copias queda para la semana 14.

### D3 · El token en la dirección

**Por qué `/ws` va fuera del guardia.** `tokens.Autenticar` busca `Authorization: Bearer …`, y el navegador no deja poner cabeceras en `new WebSocket(...)`. Dentro del guardia, `/ws` respondería siempre 401. Por eso en `main.go` está `r.Get("/ws", avisos.Conectar)`, fuera de `conSesion`, y `Conectar` revisa `?token=` con el mismo `tokens.Leer` (misma firma y mismo vencimiento que el guardia).

**Por qué antes de `Accept`.** Sin sesión, la respuesta es un 401 normal con nuestra envoltura (`sin_sesion`), y no se abre la conexión ni se registra nada en el mapa. Después de `Accept` ya no hay respuesta HTTP que dar: solo se podría cerrar el WebSocket con un código.

**Para qué sirve el origen si ya hay token.** El token dice quién es; el origen dice desde qué página se abrió la conexión. CORS no protege los WebSocket, así que `OriginPatterns` en `Accept` aplica la misma regla de D2 de la semana 12: solo `origenFront` (`http://localhost:5173`, la misma constante que usa CORS en `main.go`). Desde `http://malo.example` la respuesta es 403, aunque traiga un token válido.

**Dónde quedó escrito el token.** El token viaja en la dirección (`GET /ws?token=…`), así que puede quedar en el historial del navegador o en los registros de un proxy. Nuestro `Registro` escribe solo `r.URL.Path`: en `docs/taller13/logs_avisos.txt` la línea es `GET /ws -> 101 (…)`, sin el token. Igual pasamos el comando `sed` del taller sobre el archivo antes del commit.

**Si vence con la conexión abierta.** El token dura una hora (`sesion.Duracion`) y se revisa solo al abrir. Si vence con la conexión abierta, la conexión sigue y el cliente sigue recibiendo sus avisos. Al cerrarse, la página no reconecta sola, y al volver a abrir, `Leer` rechaza el token vencido con 401: hay que iniciar sesión otra vez. Cerrar la conexión justo al vencer el token es una mejora que no implementamos.

## Semana 13 · reto: lo nuevo, al negocio

### D4 · Cómo sabe a quién avisar

**De dónde sale el rol de cada conexión.** Del token: `Conectar` lee `s.Rol` con `tokens.Leer` al abrir `/ws` y lo guarda como valor del canal en el mapa (`map[chan planes.Aviso]string`), junto al nombre que ya era la llave. Nunca se toma de la dirección ni de un mensaje del cliente.

**Dónde se decide qué rol se entera: en `Avisos`, no en el servicio.** Cuando se crea un plan, `ServicioPlan.Crear` (`internal/planes/servicio.go`), después de guardarlo, llama `AvisarAdministracion(Aviso{Tipo: "plan_nuevo", ID, Estado}, plan.Dueno)`. El servicio solo sabe que un plan nuevo se avisa a quienes lo administran, menos a quien lo creó; no sabe de WebSocket ni qué rol es ese. El rol se le da a `Avisos` en `main.go` con `transporte.NuevosAvisos(tokens, origenFront, sesion.RolNutricionista)`, y `AvisarAdministracion` filtra en el servidor: solo escribe en las conexiones con ese rol y salta las de `excepto`. Así la regla del servicio y sus pruebas con el avisador falso no cambian si mañana otro rol administra los planes. Además, ningún cliente recibe un aviso que luego tenga que descartar.

**Si a alguien le cambian el rol con la conexión abierta.** El rol queda fijo en el mapa desde que se abrió la conexión, y además viaja en el token, que sigue valiendo hasta una hora con el rol viejo. Si un `nutricionista_demo` pasara a ser cliente, seguiría recibiendo los avisos de planes nuevos hasta cerrar la conexión y volver a iniciar sesión. Hoy los roles solo se asignan en `Sembrar` (`internal/sesion/usuarios.go`) y no hay una ruta para cambiarlos. Si la agregamos, tendría que cerrar las conexiones de esa cuenta en `Avisos` y acortar la vida del token.

## Hito 3 · pagos como microservicio

### D5 · Cola de pendientes en la base de la API

Elegimos una tabla `cola.mensajes` en lugar de una llamada HTTP directa o un broker externo. La API guarda `solicitudes_pago` y el mensaje `cobro_pedido` dentro de una misma transacción; por eso puede responder `202` aunque `pagos` esté detenido. El consumidor marca el mensaje como procesado únicamente después de atenderlo correctamente y usa `FOR UPDATE SKIP LOCKED` para que dos copias no tomen el mismo mensaje al mismo tiempo. Si atender un mensaje falla, no se queda bloqueando la cola: se anota el intento y el error, se programa el reintento (2 s por intento, hasta 30 s) y la cola sigue con los demás mensajes. Los errores que reintentar no arreglaría (por ejemplo, un pago aprobado para un plan que el nutricionista ya finalizó) se registran en el log y el mensaje se da por atendido.

### D6 · Idempotencia del cobro

Cada solicitud genera una clave aleatoria. La clave es `UNIQUE` en `solicitudes_pago` y `PRIMARY KEY` en `pagos.cobros`. Si el mensaje llega dos veces, `pagos` devuelve el resultado ya registrado y no vuelve a llamar a la pasarela simulada. `TestMismoPagoDosVecesSeCobraUnaVez` verifica esta regla.

### D7 · Separación de bases

`pagos/` es un módulo independiente con su propio `go.mod`, imagen y base. La API nunca consulta tablas de pagos; solo comparte la cola mediante `COLA_URL`. La API solo acepta las dos tarjetas de prueba públicas del enunciado y rechaza cualquier otro número antes de guardar nada, así que por la cola nunca viaja una tarjeta real. `pagos` guarda únicamente los últimos cuatro dígitos y las claves permanecen en variables de entorno.

### D8 · Un pago activo por plan

La revisión «¿ya hay un pago pendiente?» y el insert no son atómicos: dos clics simultáneos podían crear dos cobros. Un índice único parcial sobre `solicitudes_pago(plan_id)` para los estados `pendiente` y `aprobado` lo impide en la base; el segundo insert falla y la API responde `409 pago_en_curso`. Por la misma clave foránea, un plan con pagos no se borra: responde `409 plan_con_pagos`.

### D9 · El embudo se arma con datos que la persona no escribe

El origen sale del enlace (`?ref=`) y la hora de llegada la toma el navegador al abrirlo; viajan con el registro y la API los valida: un origen con caracteres raros se descarta y una llegada en el futuro o de hace más de 30 días se reemplaza por la hora del registro. El último paso no lo marca el cliente web: lo marca la API al recibir de pagos un cobro aprobado cuyo monto bajó con el cupón. Así la tabla `eventos_embudo` no se puede inflar desde el navegador, y sus números se contrastan con la analítica de Cloudflare y las estadísticas de la red social, que el equipo no controla.

## Hito 3

### 4 · Por qué los reportes van por GraphQL y el resto por REST

#### Qué elegimos

Los reportes del nutricionista (planes por estado, alimentos más consumidos y llegadas por origen) se piden por `POST /graphql`, con el esquema en `docs/esquema.graphql` y la librería `graph-gophers/graphql-go`, que lee ese esquema tal cual y trae el límite de profundidad (`MaxDepth`). El resto de la API sigue en REST.

#### Qué descartamos

Hacer toda la API con GraphQL, porque las operaciones de escritura (solicitar, cambiar estado, pagar) ya tienen sus códigos HTTP, su contrato OpenAPI y sus pruebas, y no ganan nada. También descartamos `gqlgen`, porque genera código y agrega un paso de compilación que no necesitamos para tres consultas.

#### Por qué

Un reporte combina datos (un plan con su cliente y los planes de ese cliente) y cada pantalla pide campos distintos: GraphQL deja que el cliente web pida exactamente eso en una sola petición. Su riesgo propio es una consulta anidada a propósito para tumbar el servidor; lo cortamos con profundidad máxima 6 y con el permiso revisado tanto en la ruta (solo nutricionista) como en el servicio.

### 7 · Los dos proveedores de IA y cómo se cambia de uno a otro

#### Qué elegimos

Google Gemini (`gemini-3.5-flash-lite`) y Groq (`llama-3.3-70b-versatile`), los dos con nivel gratuito sin tarjeta, para la función «Anotar con una frase» (`POST /consumos/interpretar`). El negocio, en `internal/asistente`, solo conoce la interfaz `Modelo` con un método `Completar(ctx, instrucciones, texto)`. Cada proveedor es un adaptador en `internal/modelos`, y `main.go` elige cuál con la variable `PROVEEDOR_IA`. Para cambiar de proveedor se cambia esa variable; para agregar uno nuevo, se agrega un archivo en `internal/modelos` y un `case` en `Elegir`. `internal/asistente` no se toca.

#### Qué descartamos

Llamar al modelo desde el cliente web, porque la clave quedaría a la vista de cualquiera. Usar el SDK de un proveedor dentro del manejador, porque sin interfaz cambiar de modelo obliga a tocar el negocio. Dejar que el modelo guarde los consumos directamente, porque puede inventar alimentos o cantidades.

#### Por qué

La regla del negocio (qué alimentos existen, cuántos gramos son razonables, cuánto se espera) no debe depender de quién responde. Lo que dice el modelo se revisa con las mismas reglas que valida la API al guardar un consumo, y la persona confirma antes de guardar. Con dos adaptadores detrás de una interfaz, si un proveedor cae, cambia de modelo o deja de ser gratuito, se cambia una variable en Render y la API sigue igual.

### 8 · Qué herramientas MCP y qué dejamos fuera

#### Qué elegimos

Un servidor MCP en la misma API (`/mcp`), con el SDK oficial de Go, y cuatro herramientas sobre los planes: `mis_planes`, `ver_plan`, `solicitar_plan` y `cambiar_estado`. Cada una actúa con el token de la persona y llama al servicio de planes. Para eso las reglas de permiso bajaron del enrutador al servicio (`CambiarEstadoPor`, `CrearPor`), y ahora las usan la API y el MCP.

#### Qué descartamos

Un tercer servicio aparte para el MCP, porque lo que hace la IA no dispararía el aviso por WebSocket, que vive en la API. Las herramientas para borrar un plan, porque no se puede deshacer, y para pagar, porque pediría una tarjeta a través de un asistente.

#### Por qué

Si la regla «solo el nutricionista cambia el estado» se quedaba en el enrutador HTTP, la IA se la saltaba, porque el MCP es otra puerta. En el servicio, la IA no puede más que la persona: un cliente que pide `cambiar_estado` recibe `403` y el plan no cambia, igual que en la API.

## Hito 3 · resumen de las ocho decisiones exigidas

Esta sección reúne las decisiones del hito en un mismo formato. Los apartados
anteriores conservan la explicación técnica y las pruebas de cada elección.

### H3-1 · Cola de pagos

**Qué elegimos:** una cola persistida en la tabla `cola.mensajes` de la base de
la API. La solicitud de pago y el mensaje `cobro_pedido` se guardan en una
misma transacción; el microservicio `pagos` consume el mensaje y publica
`cobro_resuelto`.

**Qué descartamos:** una llamada HTTP directa de la API al microservicio y un
broker externo para esta entrega.

**Por qué:** la API puede responder `202` y conservar el pago pendiente aunque
`pagos` esté detenido. La cola permite reintentos, evita perder mensajes y
mantiene el alcance de infraestructura del proyecto.

### H3-2 · Idempotencia y un pago activo

**Qué elegimos:** una clave única por solicitud, respaldada por una restricción
`UNIQUE` en `solicitudes_pago`, una clave primaria en `pagos.cobros` y un índice
único parcial para impedir dos pagos `pendiente` o `aprobado` del mismo plan.

**Qué descartamos:** confiar únicamente en que el cliente web no repita el
botón o hacer una comprobación seguida de un `INSERT` sin restricción en la
base.

**Por qué:** dos clics, reintentos o mensajes duplicados no deben producir dos
cobros. La base garantiza la regla incluso si existen solicitudes simultáneas;
los mensajes repetidos reutilizan el resultado ya registrado.

### H3-3 · Microservicio y separación de bases

**Qué elegimos:** `pagos/` como módulo, imagen y base independientes. La API
no consulta las tablas de pagos; ambos servicios solo comparten la cola por
`COLA_URL`. El servicio de pagos conserva únicamente los últimos cuatro dígitos
de la tarjeta.

**Qué descartamos:** guardar los cobros dentro de la base principal o enviar
tarjetas reales entre servicios.

**Por qué:** separamos responsabilidades y reducimos la exposición de datos
de pago. Además, la API valida las dos tarjetas de prueba permitidas antes de
publicar el mensaje.

### H3-4 · Cambio anunciado: efectivo, DeUna y cancelación

**Qué elegimos:** permitir `tarjeta`, `efectivo` y `deuna`. El efectivo vence a
las 2 horas; DeUna vence a las 24 horas y requiere una referencia y un número
de comprobante. El nutricionista confirma esos dos medios. Si se cancela un
plan con un pago pendiente, el pago pasa a `anulado` y una confirmación
posterior responde `409`.

**Qué descartamos:** enviar efectivo o DeUna al microservicio de tarjeta,
confirmar pagos sin control del nutricionista o dejar un pago pendiente activo
después de cancelar el plan.

**Por qué:** son medios con flujos de confirmación distintos. La referencia y
el comprobante permiten relacionar una transferencia con el plan; el
vencimiento libera el plan para otro intento y la anulación evita confirmar un
pago de un plan que ya no está vigente.

### H3-5 · WebSocket para avisos

**Qué elegimos:** WebSocket en `/ws` para avisar al dueño del plan y al rol
administrativo cuando corresponde. El aviso se emite después de aplicar el
resultado del pago o el cambio de estado.

**Qué descartamos:** depender solamente de sondeo periódico o usar SSE.

**Por qué:** el cliente recibe el cambio sin recargar y se reducen peticiones
repetitivas. WebSocket también deja preparada la integración con una futura
aplicación móvil; el token se valida al abrir la conexión y el origen se
restringe.

### H3-6 · GraphQL para reportes y REST para operaciones

**Qué elegimos:** mantener las escrituras y operaciones del negocio en REST, y
usar `POST /graphql` únicamente para reportes del nutricionista: estados de
planes, alimentos consumidos, embudo y pagos por medio. Se aplica una
profundidad máxima de 6.

**Qué descartamos:** convertir toda la API a GraphQL y usar generación de
código adicional para las consultas del hito.

**Por qué:** los reportes necesitan combinar datos y cada pantalla solicita
campos distintos; GraphQL evita respuestas excesivas. REST conserva códigos
HTTP y contratos claros para autenticación, planes y pagos.

### H3-7 · Dos proveedores para la IA

**Qué elegimos:** una interfaz común `Modelo` con adaptadores para Gemini y
Groq. El proveedor y el modelo se cambian mediante variables de entorno; la
API valida que los alimentos y las cantidades pertenezcan al catálogo antes de
mostrar una sugerencia para guardar.

**Qué descartamos:** llamar al proveedor desde el navegador, guardar la clave
en el cliente o permitir que la IA escriba consumos directamente en la base.

**Por qué:** las claves no se exponen y el negocio conserva el control sobre
alimentos, cantidades y confirmación. Si un proveedor falla, se puede cambiar
sin modificar el caso de uso.

### H3-8 · MCP dentro de la API

**Qué elegimos:** un servidor MCP en `POST /mcp` con cuatro herramientas:
`mis_planes`, `ver_plan`, `solicitar_plan` y `cambiar_estado`. Las herramientas
usan el token de la persona y reutilizan las reglas del servicio de planes.

**Qué descartamos:** un tercer servicio MCP separado, herramientas para borrar
planes y una herramienta para pagar solicitando tarjetas.

**Por qué:** al vivir en la API, una acción MCP puede producir el mismo aviso
WebSocket que una acción HTTP. Las reglas quedan en el servicio de dominio, de
modo que un cliente recibe `403` al intentar cambiar estados y no puede saltar
los permisos del REST.

### Estado de verificación

- Las decisiones se verifican con las pruebas Go, las pruebas del cliente,
  Docker Compose y el Pull Request del cambio anunciado.
- Las capturas de demostración se guardan en `docs/hito3/capturas/`.
- Las pruebas con cinco usuarios quedan pendientes de incorporar cuando las
  entregue el compañero. La evidencia de red social ya está documentada en
  `docs/hito3/red_social/`, con sus capturas de TikTok, Cloudflare y embudo.
- La funcionalidad de pagos está comprobada localmente y el despliegue remoto
  fue corregido aplicando permisos al rol `pagos_app` en la base `pagos` de
  Neon. Después del redespliegue, el servicio quedó operativo y la prueba de
  pago remoto fue confirmada por el equipo. El error histórico de Render fue
  `permission denied for schema public` y no representa el estado actual.
