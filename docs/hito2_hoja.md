# Hito 2 · API de planes de alimentación

## 1 · Usuarios de ejemplo

| Usuario | Rol | Configuración de contraseña |
| --- | --- | --- |
| `cliente_demo` | cliente | Variable `CLIENTE_DEMO_CLAVE` en `.env` |
| `nutricionista_demo` | nutricionista | Variable `NUTRICIONISTA_DEMO_CLAVE` en `.env` |

Las contraseñas se mantienen fuera del repositorio y se usan únicamente para la demostración local.

## 2 · Las seis peticiones

| # | Petición | Credencial | Debe responder |
| --- | --- | --- | --- |
| 1 | `GET /planes` | Ninguna | `401` |
| 2 | `POST /login` con `cliente_demo` | Ninguna | `200` y token |
| 3 | `GET /planes` | Token del cliente | `200` |
| 4 | `PATCH /planes/{id}` → `en_revision` | Token del cliente | `403` |
| 5 | `PATCH /planes/{id}` → `en_revision` | Token del nutricionista | `200` |
| 6 | `PATCH /planes/{id}` → `activo`, estando `solicitado` | Token del nutricionista | `422` |

La petición 5 usa un plan recién creado por la petición 0. La petición 6 usa otro plan que permanece en `solicitado`.

## 3 · Matriz ruta × rol

| Ruta | Sin sesión | Cliente | Nutricionista |
| --- | --- | --- | --- |
| `POST /login` | Sí | Sí | Sí |
| `GET /planes` | No (`401`) | Sí | Sí |
| `POST /planes` | No (`401`) | Sí | Sí |
| `GET /planes/{id}` | No (`401`) | Sí | Sí |
| `GET /clientes` | No (`401`) | Sí | Sí |
| `PUT /planes/{id}` | No (`401`) | No (`403`) | Sí |
| `PATCH /planes/{id}` | No (`401`) | No (`403`) | Sí |
| `DELETE /planes/{id}` | No (`401`) | No (`403`) | Sí |

## 4 · Recuadro de cumplimiento

- [ ] Los structs y tablas de las entidades existen.
- [ ] El validador OpenAPI termina sin errores ni avisos.
- [ ] La petición 0 y las seis peticiones están en la colección, en orden.
- [ ] Cada petición responde lo indicado en esta hoja.
- [ ] `go test ./...` termina correctamente y existe una prueba de integración.
- [ ] El código de `Plan` está organizado en capas.
- [ ] `docs/decisiones.md` explica la estructura elegida.
- [ ] Existe una captura de cada respuesta y de las pruebas.
