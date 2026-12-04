# Hito 3 · Fases 0 y 1

## Estado de la base

- Rama de trabajo: `hito3`.
- La API conserva las rutas, permisos, estados y avisos WebSocket de los talleres anteriores.
- `go test ./...` termina correctamente.
- `docs/openapi.yaml` pasa `redocly lint` sin errores.
- Docker Compose aplica `db/migraciones/014_modelo_completo.sql` de forma idempotente y concede al rol de la API únicamente acceso a las tablas y secuencias.

## Modelo implementado

El paquete `internal/seguimiento` implementa las nueve entidades definidas en el Hito 1:

1. `Usuario`
2. `Objetivo`
3. `Alimento`
4. `PlanAlimenticio`
5. `Comida`
6. `DetalleComida`
7. `Consumo`
8. `ActividadFisica`
9. `RegistroPeso`

`Usuario.cuenta_nombre` es un dato interno que vincula el perfil del negocio con la cuenta autenticada. No se devuelve en JSON. Esta relación permite obtener el propietario desde el JWT y evita confiar en un `usuario_id` enviado por el cliente.

`/planes` conserva el flujo de solicitudes, estados y avisos WebSocket. `/planes-alimenticios` es una vista relacional de las mismas filas para consultar propietario, nutricionista, creación y comidas. La migración `015_unificar_planes.sql` elimina la duplicación como fuente de datos sin perder los registros anteriores.

## Rutas terminadas en esta fase

| Método | Ruta | Permiso |
|---|---|---|
| `GET` | `/usuarios` | Solo nutricionista |
| `GET` | `/objetivos` | Cliente: propios; nutricionista: todos |
| `GET` | `/alimentos` | Usuario autenticado |
| `GET` | `/planes-alimenticios` | Cliente: propios; nutricionista: todos |
| `GET` | `/planes-alimenticios/{id}/comidas` | Dueño o nutricionista |
| `GET` | `/comidas/{id}/detalles` | Dueño o nutricionista |
| `GET` | `/consumos` | Cliente: propios; nutricionista: todos |
| `POST` | `/consumos` | Solo cliente; dueño tomado del JWT |
| `GET` | `/actividades-fisicas` | Cliente: propias; nutricionista: todas |
| `POST` | `/actividades-fisicas` | Solo cliente; dueño tomado del JWT |
| `GET` | `/registros-peso` | Cliente: propios; nutricionista: todos |
| `POST` | `/registros-peso` | Solo cliente; dueño tomado del JWT |

## Validaciones principales

- Los identificadores de ruta deben ser enteros positivos.
- Un consumo exige alimento existente, cantidad positiva y fecha no futura.
- Una actividad exige tipo, duración entre 1 y 1440 minutos y fecha no futura.
- Un peso debe estar entre 20 y 500 kg y no puede registrarse en el futuro.
- Los cuerpos de creación rechazan campos desconocidos.
- Los nutricionistas no pueden crear seguimiento haciéndose pasar por clientes.
- Los clientes no pueden consultar datos de otro usuario.

## Verificación local realizada

```text
cliente alimentos: 200
cliente objetivos: 200
cliente planes completos: 200
cliente comidas: 200
nutri usuarios: 200
cliente usuarios: 403
crear consumo: 201
crear actividad: 201
crear peso: 201
```

Estas comprobaciones son técnicas y no sustituyen las evidencias finales del Hito 3.

## Extensión de la Fase 2

La API permite completar el plan desde el panel del nutricionista mediante objetivos,
comidas y detalles de alimentos. También ofrece `GET /mi-perfil`, `GET /salud` y filtros
seguros `usuario_id` para objetivos y seguimiento. Los clientes conservan lectura de
sus propios datos; las operaciones de escritura sobre objetivos, comidas y detalles
requieren rol `nutricionista`.
