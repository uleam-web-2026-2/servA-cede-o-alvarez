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
