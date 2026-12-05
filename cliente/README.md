# NutriBalance · cliente web

Frontend del proyecto de planes de alimentación para déficit calórico (Hito 3). Consume la API Go de este mismo repositorio: sesión con JWT, planes, modelo completo, seguimiento y avisos por WebSocket.

## Requisitos

- Node.js 20 o superior y npm.
- La API corriendo (por ejemplo con `docker compose up -d --build` desde la raíz del repositorio) en `http://localhost:8080`.
- El navegador debe abrir el cliente en `http://localhost:5173`: es el único origen que la API permite en CORS y en `/ws`.

## Instalación

```bash
cd cliente
npm install
cp .env.example .env
```

## Variables de entorno

| Variable | Para qué | Ejemplo |
| --- | --- | --- |
| `VITE_API_URL` | Dirección base de la API REST | `http://localhost:8080` |
| `VITE_WS_URL` | Dirección base del WebSocket (si falta, se deriva de `VITE_API_URL`) | `ws://localhost:8080` |

`.env` no se sube al repositorio; solo `.env.example`, con valores de ejemplo.

## Levantar en desarrollo

```bash
npm run dev
```

Abre `http://localhost:5173`. Las cuentas de ejemplo son las que siembra la API (`cliente_demo`, `cliente_dos_demo`, `nutricionista_demo`), con las claves de su archivo de entorno local; ninguna contraseña está escrita en el código.

## Pruebas, revisión y producción

```bash
npm run lint
npm run test -- --run
npm run build      # revisa los tipos y genera dist/
npm run preview    # sirve dist/ en http://localhost:5173
```

Las pruebas usan Vitest y Testing Library, con `fetch` y `WebSocket` simulados: no llaman a la API, a pagos ni a servicios externos.

## Roles y rutas

| Rol | Ruta | Pantalla | API que usa |
| --- | --- | --- | --- |
| Público | `/login` | Iniciar sesión | `POST /login` |
| Público | `/registro` | Crear cuenta de cliente; muestra el cupón si llegó con `?ref=` | `POST /registro` |
| Público | `/privacidad` | Aviso de privacidad (seis títulos del enunciado) | — |
| Cliente | `/app` | Panel: plan reciente, objetivo, último peso, actividad, avisos y «Tu cuenta» | `GET /planes-alimenticios`, `/objetivos`, `/registros-peso`, `/actividades-fisicas`, `/mi-perfil`, `/salud`, `/ws` |
| Cliente | `/app/planes` | Mis planes | `GET /planes-alimenticios` |
| Cliente | `/app/planes/:id` | Detalle del plan con sus comidas y, si está activo o pagado, el pago de prueba (pendiente, aprobado o rechazado, en texto) | `GET /planes-alimenticios`, `/planes-alimenticios/{id}/comidas`, `/comidas/{id}/detalles`, `/alimentos`, `GET`/`POST /planes/{id}/pago` |
| Cliente | `/app/solicitar` | Solicitar plan | `POST /planes` |
| Cliente | `/app/consumos` | Consumos | `GET`/`POST /consumos`, `GET /alimentos` |
| Cliente | `/app/actividades` | Actividad física | `GET`/`POST /actividades-fisicas` |
| Cliente | `/app/peso` | Peso con gráfica | `GET`/`POST /registros-peso` |
| Nutricionista | `/admin` | Panel: planes por estado, solicitudes, avisos de planes nuevos y «Tu cuenta» | `GET /planes`, `/mi-perfil`, `/salud`, `/ws` |
| Nutricionista | `/admin/planes` | Gestión de planes con filtro por estado y registro de un plan para un cliente | `GET /planes?estado=`, `GET /usuarios`, `POST /planes` con `UsuarioClienteID` |
| Nutricionista | `/admin/planes/:id` | Detalle: editar, avanzar estado, eliminar y armar el menú (comidas y sus alimentos) | `GET`/`PUT`/`PATCH`/`DELETE /planes/{id}`, `GET`/`POST /planes-alimenticios/{id}/comidas`, `PUT`/`DELETE /comidas/{id}`, `GET`/`POST /comidas/{id}/detalles`, `PUT`/`DELETE /detalles-comida/{id}`, `GET /alimentos` |
| Nutricionista | `/admin/usuarios` | Usuarios con perfil y fichas nutricionales | `GET /usuarios`, `GET /clientes` |
| Nutricionista | `/admin/seguimiento` | Seguimiento de un cliente elegido, con creación y edición de objetivos | `GET /usuarios`, `GET /objetivos?usuario_id=`, `POST /objetivos`, `PUT /objetivos/{id}`, `/consumos?usuario_id=`, `/actividades-fisicas?usuario_id=`, `/registros-peso?usuario_id=`, `/alimentos` |
| Nutricionista | `/admin/reportes` | Reportes: planes por estado, alimentos más consumidos y llegadas por origen | `POST /graphql` (consultas en `src/api/reportes.ts`) |

Cualquier otra ruta muestra la página 404. Un rol que abre una pantalla del otro ve un aviso de permiso insuficiente; la autorización real la decide siempre la API (403).

## Llegada con `?ref=`, cupón y analítica

- `?ref=tiktok` en cualquier dirección guarda el origen y la hora de llegada en `localStorage`. El login y el registro muestran el cupón en un elemento con `data-cupon`, y el pago lo trae ya escrito.
- Variables del build: `VITE_CUPON_BIENVENIDA` (por defecto `BIENVENIDA10`), `VITE_CF_ANALYTICS_TOKEN` (token público de Cloudflare Web Analytics; sin él no se carga) y `VITE_URL_PUBLICA` (dirección pública del cliente, para la imagen de Open Graph).

## Cómo funciona la sesión

- El token se guarda en `sessionStorage` (se borra al cerrar la pestaña) y se envía como `Authorization: Bearer …`.
- El JWT se decodifica solo para mostrar nombre, rol y vencimiento; no se usa como autorización.
- Un `401` de la API cierra la sesión y lleva al login con una explicación; al vencer el JWT pasa lo mismo.
- El token nunca se imprime en consola ni se incluye en mensajes de error.

## Avisos en tiempo real

`ProveedorAvisos` abre una sola conexión a `/ws?token=…` por sesión, la cierra al cerrar sesión, reintenta con espera progresiva (1, 2, 4, 8 y 16 s, cinco intentos) y no reintenta con el token vencido. Cada aviso (`estado_cambiado` para el cliente, `plan_nuevo` para el nutricionista) se muestra como notificación accesible e invalida las consultas de planes y el detalle del plan; `estado_cambiado` invalida además sus comidas. Así la pantalla se actualiza sin recargar. `useAvisos()` expone el estado de la conexión y los avisos recibidos.

## Dependencias relevantes

React 19, Vite 6, TypeScript estricto, React Router 7, TanStack Query 5, React Hook Form con Zod, Lucide React (iconos), Recharts (solo la gráfica de peso, con datos reales), Inter (`@fontsource-variable/inter`), Vitest y Testing Library. Estilos con CSS propio y variables, sin frameworks de componentes.

## Limitaciones conocidas

### Resuelto: `POST /planes` y `ClienteID`

La API ya no exige `ClienteID` cuando quien solicita es un cliente: el dueño sale del token y la ficha histórica de `clientes` queda opcional (migración `db/migraciones/016_cliente_id_opcional.sql`). «Solicitar plan» envía solo nombre y calorías. Si la cuenta no tiene perfil en `usuarios`, la API responde 422 `sin_perfil` y la pantalla lo explica.

### Otras

- El cliente no puede ver el nombre del nutricionista asignado (`GET /usuarios` es solo para nutricionistas); el detalle muestra «Asignado» o «Aún sin asignar».
- El catálogo de alimentos es de solo lectura: la API todavía no tiene rutas para crear o editar alimentos, así que el editor del menú solo elige entre los existentes.
- Un alimento puede estar una sola vez en cada comida (restricción de la base). La interfaz no lo ofrece de nuevo y, si llega a enviarse, la API responde 422 `alimento_repetido` y se explica.
- Los objetivos se crean y se editan, pero la API no tiene ruta para eliminarlos.
- El servidor MCP no tiene pantalla: lo usan asistentes de IA (MCP Inspector, Claude) con el token de la persona.
