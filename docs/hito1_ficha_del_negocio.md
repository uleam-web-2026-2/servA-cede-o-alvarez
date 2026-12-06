# Hito 1 · Ficha del negocio

**Pareja:** Santiago Joel Alvarez Mendoza · Alejandro Emilio Cedeño Zambrano  
**Paralelo:** Aplicación para el Servidor Web A  
**Negocio en una línea:** Ofrecemos planes de alimentación para déficit calórico, revisados por un nutricionista y acompañados por herramientas para que cada cliente registre su alimentación, actividad física y peso.

## 1. Negocio de referencia

Stronger U, fundada por Mike Doehla, ofrece asesoría nutricional individual en línea: cada miembro trabaja con un coach o dietista registrado. En lugar de imponer un menú rígido, el servicio fija objetivos de proteína, grasa y carbohidratos y permite adaptar los alimentos que la persona prefiere. También incorpora educación nutricional, seguimiento semanal y una comunidad de apoyo. Su modelo vende acompañamiento personalizado continuo, no solo una lista de recetas; la entrevista no especifica el precio exacto del servicio, así que no lo suponemos. Doehla cuenta que empezó captando clientes mediante publicaciones en Facebook y que el boca a boca impulsó el crecimiento. Según sus propias cifras, en poco más de cuatro años el negocio superó los USD 500.000 mensuales y llegó a facturar ocho cifras al año. Estas cifras son declaraciones del fundador publicadas por Starter Story, no estados financieros auditados, por lo que sirven como referencia y no como garantía de que el modelo se repetirá.

**Enlace:** [Starter Story — How I Started A $6M Online Nutrition Coaching Business](https://www.starterstory.com/stories/how-i-started-a-6m-online-nutrition-coaching-business)

## 2. Caso de contraste

Refolo fue una aplicación de planificación de comidas vegetales creada por Lola Ojabowale. Ofrecía recetas personalizables mediante una suscripción de USD 15 al mes y permitía comprar sus ingredientes por servicios de entrega. La fundadora cerró el producto después de dos años: aunque reunió una comunidad de algo más de cien personas y obtuvo usuarios de prueba, no consiguió clientes que pagaran. Ojabowale explicó que no encontró un proceso repetible para captar compradores y que muchas personas resolvían esa necesidad con información gratuita. Nuestra hipótesis es que Refolo intentó cobrar por organizar recetas, una utilidad fácil de sustituir, sin demostrar suficiente disposición a pagar; Stronger U, en cambio, añadió seguimiento humano, educación y rendición de cuentas. La diferencia que nos interesa probar es si los clientes pagan por acompañamiento y adaptación a sus metas, no solo por recibir un menú. Esta explicación se basa en la entrevista de la fundadora; no afirma que una sola causa explique todo el cierre.

**Fuente:** [Failory — Spending Thousands While Failing to Build a Meal-Planning App](https://www.failory.com/interview/refolo)

## 3. Adaptación al Ecuador

1. **Alimentos y porciones locales:** un menú basado en catálogos extranjeros puede proponer productos, nombres o porciones que el cliente no encuentra o no usa en su localidad. El catálogo priorizará alimentos disponibles en Ecuador y permitirá al nutricionista sugerir sustituciones equivalentes para que el plan pueda seguirse con compras habituales.
2. **Acompañamiento fuera de una sola ciudad:** si el servicio depende de citas presenciales, clientes de otros cantones tendrían que trasladarse para recibir seguimiento. El modelo se plantea como atención y seguimiento digital, con registro de peso, consumos y actividad física; así el nutricionista revisa avances sin exigir entrega física de comidas ni visitas semanales.
3. **Cobro y formalización:** un servicio vendido en Ecuador debe considerar los medios de pago que pueda atender su operación y las obligaciones tributarias que correspondan. Se plantea ofrecer transferencia bancaria y registrar la verificación del pago antes de activar un plan pagado. El negocio deberá determinar con el SRI el régimen aplicable y emitir comprobantes electrónicos cuando corresponda; el SRI mantiene información y herramientas para su emisión, también para contribuyentes RIMPE.

**Qué cambió en el modelo por estas restricciones:** el producto se limita a planificar y dar seguimiento en línea; no prepara ni distribuye alimentos. Los planes priorizan alimentos y porciones locales, y el flujo comercial contempla verificar el pago y emitir el comprobante que corresponda antes de activar el servicio. La elección del régimen tributario y los medios de pago queda sujeta a la operación real del negocio.

**Fuentes para la adaptación tributaria:** [SRI — Facturación electrónica](https://www.sri.gob.ec/facturacion-electronica) · [SRI — RIMPE](https://www.sri.gob.ec/rimpe)

## 4. Modelo de datos

El modelo contempla las ocho entidades propuestas y agrega `DetalleComida` como entidad de unión: permite que una comida incluya varios alimentos y que un alimento aparezca en muchas comidas. `Usuario` representa a clientes y nutricionistas mediante su rol. El servidor actual tiene implementados los modelos `Cliente` y `Plan`; las demás entidades y relaciones son parte del modelo propuesto y todavía deben incorporarse al código antes de presentarlas como implementadas.

### Entidad: Usuario

| Atributo | Tipo | Obligatorio | Ejemplo |
|----------|------|-------------|---------|
| id | número entero | sí | 1 |
| nombre | texto | sí | Ana Pérez |
| correo | texto | sí | ana@example.com |
| rol | uno de: cliente, nutricionista | sí | cliente |

### Entidad: Objetivo

| Atributo | Tipo | Obligatorio | Ejemplo |
|----------|------|-------------|---------|
| id | número entero | sí | 20 |
| usuario_id | referencia a otra entidad (Usuario) | sí | 1 |
| peso_meta_kg | número decimal | sí | 65.0 |
| calorias_diarias_meta | número entero | sí | 1800 |
| fecha_inicio | fecha | sí | 2026-10-01 |
| fecha_objetivo | fecha | no | 2027-01-01 |

### Entidad: Alimento

| Atributo | Tipo | Obligatorio | Ejemplo |
|----------|------|-------------|---------|
| id | número entero | sí | 5 |
| nombre | texto | sí | Avena |
| porcion_base_g | número decimal | sí | 100 |
| calorias_kcal | número decimal | sí | 389 |
| proteinas_g | número decimal | sí | 16.9 |
| carbohidratos_g | número decimal | sí | 66.3 |
| grasas_g | número decimal | sí | 6.9 |

### Entidad: PlanAlimenticio

| Atributo | Tipo | Obligatorio | Ejemplo |
|----------|------|-------------|---------|
| id | número entero | sí | 8 |
| cliente_id | referencia a otra entidad (Usuario) | sí | 1 |
| nutricionista_id | referencia a otra entidad (Usuario) | sí | 2 |
| nombre | texto | sí | Plan inicial |
| calorias_diarias | número entero | sí | 1800 |
| estado | uno de: solicitado, en_revision, activo, pagada, finalizado | sí | solicitado |
| creado | fecha y hora | sí | 2026-09-30 10:00 |

### Entidad: Comida

| Atributo | Tipo | Obligatorio | Ejemplo |
|----------|------|-------------|---------|
| id | número entero | sí | 31 |
| plan_id | referencia a otra entidad (PlanAlimenticio) | sí | 8 |
| dia_plan | número entero | sí | 1 |
| momento | uno de: desayuno, media_manana, almuerzo, media_tarde, cena | sí | desayuno |
| nombre | texto | sí | Avena con fruta |

### Entidad: DetalleComida

| Atributo | Tipo | Obligatorio | Ejemplo |
|----------|------|-------------|---------|
| id | número entero | sí | 45 |
| comida_id | referencia a otra entidad (Comida) | sí | 31 |
| alimento_id | referencia a otra entidad (Alimento) | sí | 5 |
| cantidad_g | número decimal | sí | 50 |

### Entidad: Consumo

| Atributo | Tipo | Obligatorio | Ejemplo |
|----------|------|-------------|---------|
| id | número entero | sí | 70 |
| usuario_id | referencia a otra entidad (Usuario) | sí | 1 |
| alimento_id | referencia a otra entidad (Alimento) | sí | 5 |
| cantidad_g | número decimal | sí | 60 |
| registrado | fecha y hora | sí | 2026-09-30 08:15 |

### Entidad: ActividadFisica

| Atributo | Tipo | Obligatorio | Ejemplo |
|----------|------|-------------|---------|
| id | número entero | sí | 12 |
| usuario_id | referencia a otra entidad (Usuario) | sí | 1 |
| tipo | texto | sí | Caminata |
| duracion_min | número entero | sí | 35 |
| fecha_hora | fecha y hora | sí | 2026-09-30 17:00 |

### Entidad: RegistroPeso

| Atributo | Tipo | Obligatorio | Ejemplo |
|----------|------|-------------|---------|
| id | número entero | sí | 19 |
| usuario_id | referencia a otra entidad (Usuario) | sí | 1 |
| peso_kg | número decimal | sí | 72.4 |
| registrado | fecha y hora | sí | 2026-09-30 07:30 |

### Relaciones

| Entidades | Cardinalidad | Frase |
|-----------|--------------|-------|
| Usuario — Objetivo | 1:N | Un cliente puede registrar varios objetivos a lo largo del tiempo; cada objetivo pertenece a un cliente. |
| Usuario (cliente) — PlanAlimenticio | 1:N | Un cliente puede solicitar varios planes; cada plan pertenece a un cliente. |
| Usuario (nutricionista) — PlanAlimenticio | 1:N | Un nutricionista puede revisar varios planes; cada plan queda asignado a un nutricionista. |
| PlanAlimenticio — Comida | 1:N | Un plan contiene varias comidas programadas; cada comida pertenece a un plan. |
| Comida — Alimento | N:M | Una comida contiene varios alimentos y un alimento puede usarse en muchas comidas; DetalleComida guarda la cantidad de cada alimento. |
| Usuario — Consumo | 1:N | Un cliente registra muchos consumos; cada consumo pertenece a un cliente. |
| Alimento — Consumo | 1:N | Un alimento puede aparecer en muchos consumos; cada consumo registra un alimento. |
| Usuario — ActividadFisica | 1:N | Un cliente registra varias actividades físicas; cada actividad pertenece a un cliente. |
| Usuario — RegistroPeso | 1:N | Un cliente acumula registros de peso; cada registro pertenece a un cliente. |

### Structs en Go

Los structs siguientes describen el modelo propuesto. En el código actual solo existen `Cliente` y `Plan` en `internal/planes/modelos.go`; los demás structs son pendientes y no deben presentarse como implementados.

```go
type Usuario struct {
    ID     uint   `gorm:"primaryKey" json:"id"`
    Nombre string `gorm:"not null" json:"nombre"`
    Correo string `gorm:"not null;uniqueIndex" json:"correo"`
    Rol    string `gorm:"not null" json:"rol"`
}

type Objetivo struct {
    ID                  uint      `gorm:"primaryKey" json:"id"`
    UsuarioID           uint      `gorm:"not null;index" json:"usuario_id"`
    PesoMetaKg          float64   `gorm:"not null" json:"peso_meta_kg"`
    CaloriasDiariasMeta int       `gorm:"not null" json:"calorias_diarias_meta"`
    FechaInicio         time.Time `gorm:"not null" json:"fecha_inicio"`
    FechaObjetivo       *time.Time `json:"fecha_objetivo,omitempty"`
}

type Alimento struct {
    ID             uint    `gorm:"primaryKey" json:"id"`
    Nombre         string  `gorm:"not null" json:"nombre"`
    PorcionBaseG   float64 `gorm:"not null" json:"porcion_base_g"`
    CaloriasKcal   float64 `gorm:"not null" json:"calorias_kcal"`
    ProteinasG     float64 `gorm:"not null" json:"proteinas_g"`
    CarbohidratosG float64 `gorm:"not null" json:"carbohidratos_g"`
    GrasasG        float64 `gorm:"not null" json:"grasas_g"`
}

type PlanAlimenticio struct {
    ID              uint      `gorm:"primaryKey" json:"id"`
    ClienteID       uint      `gorm:"not null;index" json:"cliente_id"`
    NutricionistaID uint      `gorm:"not null;index" json:"nutricionista_id"`
    Nombre          string    `gorm:"not null" json:"nombre"`
    CaloriasDiarias int       `gorm:"not null" json:"calorias_diarias"`
    Estado          string    `gorm:"not null" json:"estado"`
    Creado          time.Time `gorm:"not null" json:"creado"`
}

type Comida struct {
    ID      uint   `gorm:"primaryKey" json:"id"`
    PlanID  uint   `gorm:"not null;index" json:"plan_id"`
    DiaPlan int    `gorm:"not null" json:"dia_plan"`
    Momento string `gorm:"not null" json:"momento"`
    Nombre  string `gorm:"not null" json:"nombre"`
}

type DetalleComida struct {
    ID        uint    `gorm:"primaryKey" json:"id"`
    ComidaID  uint    `gorm:"not null;index" json:"comida_id"`
    AlimentoID uint   `gorm:"not null;index" json:"alimento_id"`
    CantidadG float64 `gorm:"not null" json:"cantidad_g"`
}

type Consumo struct {
    ID          uint      `gorm:"primaryKey" json:"id"`
    UsuarioID   uint      `gorm:"not null;index" json:"usuario_id"`
    AlimentoID  uint      `gorm:"not null;index" json:"alimento_id"`
    CantidadG   float64   `gorm:"not null" json:"cantidad_g"`
    Registrado  time.Time `gorm:"not null" json:"registrado"`
}

type ActividadFisica struct {
    ID         uint      `gorm:"primaryKey" json:"id"`
    UsuarioID  uint      `gorm:"not null;index" json:"usuario_id"`
    Tipo       string    `gorm:"not null" json:"tipo"`
    DuracionMin int      `gorm:"not null" json:"duracion_min"`
    FechaHora  time.Time `gorm:"not null" json:"fecha_hora"`
}

type RegistroPeso struct {
    ID         uint      `gorm:"primaryKey" json:"id"`
    UsuarioID  uint      `gorm:"not null;index" json:"usuario_id"`
    PesoKg     float64   `gorm:"not null" json:"peso_kg"`
    Registrado time.Time `gorm:"not null" json:"registrado"`
}
```

**Decisión de tipos que tuvimos que pensar:** usamos `time.Time` para los registros con fecha y hora porque permiten ordenar el seguimiento cronológicamente; usamos `float64` para peso, porciones y nutrientes, que pueden tener decimales. `FechaObjetivo` es un puntero porque una meta puede no tener fecha límite.

### Diagrama del modelo completo

Diagramamodelocompleto.png

**Decisión discutible del modelo y por qué la tomamos:** separamos `DetalleComida` de `Consumo`. El primero representa lo que el nutricionista planifica; el segundo registra lo que el cliente realmente comió, con su cantidad y momento. Mezclarlos impediría comparar el plan con el seguimiento real.

## 5. Máquina de estados

**Entidad con estados:** PlanAlimenticio

| Estado | Qué significa |
|--------|---------------|
| (inicial) solicitado | El cliente envió los datos para pedir un plan. |
| en_revision | El nutricionista está revisando el objetivo y preparando el plan. |
| activo | El cliente puede consultar y seguir el plan aprobado. |
| finalizado | Terminó el período de seguimiento y el plan queda como historial. |

| De | A | Quién la hace | Condición |
|----|---|---------------|-----------|
| solicitado | en_revision | Nutricionista | La solicitud tiene los datos necesarios para revisar el objetivo. |
| en_revision | activo | Nutricionista | El plan fue elaborado y revisado antes de publicarlo al cliente. |
| activo | pagada | Sistema de pagos | El cobro fue aprobado para el plan. |
| pagada | finalizado | Nutricionista | Terminó el período acordado y se registró el cierre del seguimiento. |

**Transiciones prohibidas y por qué:** un plan `activo` no puede pasar directamente a `finalizado`; primero debe tener el pago aprobado y pasar a `pagada`. De `finalizado` no se vuelve a `activo`; el seguimiento cerrado debe conservarse como historial. Si el cliente necesita otro período, se crea un plan nuevo para no mezclar fechas ni resultados.

### Diagrama de estados

Diagramaestado.png

## 6. Roles y permisos

| Acción | Cliente | Nutricionista |
|--------|---------|---------------|
| Solicitar un plan | sí | sí |
| Consultar planes | solo los suyos | todos |
| Revisar y editar el contenido de un plan | no | sí |
| Cambiar el estado del plan | no | sí |
| Registrar consumo, actividad física y peso | sí | no |
| Consultar los registros de seguimiento | solo los suyos | todos |
| Eliminar un plan | no | sí |

## 7. Mapa de endpoints por rol

Las pantallas de la tabla son las previstas para el producto; el repositorio todavía no contiene una interfaz de usuario ni autenticación por roles.

| Endpoint | Rol que lo llama | Pantalla que lo consume | Qué devuelve | Qué valida | Código si falla |
|----------|------------------|-------------------------|--------------|------------|-----------------|
| `GET /planes` | Nutricionista | Panel de planes | Lista de planes, con cliente asociado | Si se envía `estado`, que pertenezca a la lista permitida | 422 estado inválido; 500 error de base de datos |
| `POST /planes` | Cliente (solicitud) | Solicitar plan | Plan recién creado | JSON, nombre, calorías entre 1200 y 3000, estado permitido y cliente existente | 400 JSON inválido; 422 datos inválidos o cliente inexistente; 500 error de base de datos |
| `GET /planes/{id}` | Cliente o nutricionista | Detalle del plan | Plan y cliente asociado | ID positivo y existencia del plan | 400 ID inválido; 404 no encontrado; 500 error de base de datos |
| `PUT /planes/{id}` | Nutricionista | Editar plan | Plan actualizado | ID, JSON, nombre, calorías entre 1200 y 3000 y estado permitido | 400 ID o JSON inválido; 404 no encontrado; 422 datos inválidos; 500 error de base de datos |
| `DELETE /planes/{id}` | Nutricionista | Detalle del plan | Confirmación de eliminación | ID positivo y existencia del plan | 400 ID inválido; 404 no encontrado; 500 error de base de datos |
| `GET /clientes` | Nutricionista | Lista de clientes | Clientes con sus planes | Consulta de base de datos | 500 error de base de datos |

### Matriz pantalla × endpoint

| Pantalla | `GET /planes` | `POST /planes` | `GET /planes/{id}` | `PUT /planes/{id}` | `DELETE /planes/{id}` | `GET /clientes` |
|----------|----------------|-----------------|---------------------|-------------------|------------------------|-----------------|
| Panel de planes (nutricionista) | X | | | | | |
| Solicitar plan (cliente) | | X | | | | |
| Detalle del plan (cliente/nutricionista) | | | X | X | X | |
| Lista de clientes (nutricionista) | | | | | | X |

**Endpoints que ya están funcionando y en qué archivo:** las seis rutas de la tabla están registradas en `internal/planes/manejadores.go`. La API actual valida campos e IDs, pero todavía no autentica usuarios, no aplica permisos por rol y no restringe las transiciones del plan; la regla del estado se valida como valor permitido, no como flujo. Los datos actuales están definidos en `internal/planes/modelos.go` y son `Cliente` y `Plan`.

## 8. Declaración de IA

ChatGPT se utilizó para analizar el enunciado, consultar fuentes públicas y preparar este borrador de las secciones 1 a 8. La pareja debe verificar las cifras, las fuentes y las decisiones del modelo antes de entregar.
