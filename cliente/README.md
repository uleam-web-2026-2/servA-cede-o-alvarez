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
| Cliente | `/app` | Panel: plan reciente, objetivo, último peso, actividad, avisos | `GET /planes-alimenticios`, `/objetivos`, `/registros-peso`, `/actividades-fisicas`, `/ws` |
| Cliente | `/app/planes` | Mis planes | `GET /planes-alimenticios` |
| Cliente | `/app/planes/:id` | Detalle del plan con sus comidas | `GET /planes-alimenticios`, `/planes-alimenticios/{id}/comidas`, `/comidas/{id}/detalles`, `/alimentos` |
| Cliente | `/app/solicitar` | Solicitar plan | `POST /planes` |
| Cliente | `/app/consumos` | Consumos | `GET`/`POST /consumos`, `GET /alimentos` |
| Cliente | `/app/actividades` | Actividad física | `GET`/`POST /actividades-fisicas` |
| Cliente | `/app/peso` | Peso con gráfica | `GET`/`POST /registros-peso` |
| Nutricionista | `/admin` | Panel: planes por estado, solicitudes, avisos de planes nuevos | `GET /planes`, `/ws` |
| Nutricionista | `/admin/planes` | Gestión de planes con filtro por estado | `GET /planes?estado=` |
| Nutricionista | `/admin/planes/:id` | Detalle: editar, avanzar estado, eliminar, comidas | `GET`/`PUT`/`PATCH`/`DELETE /planes/{id}`, `/planes-alimenticios/{id}/comidas` |
| Nutricionista | `/admin/usuarios` | Usuarios con perfil | `GET /usuarios` |
| Nutricionista | `/admin/seguimiento` | Seguimiento de un cliente elegido | `GET /usuarios`, `/objetivos`, `/consumos`, `/actividades-fisicas`, `/registros-peso`, `/alimentos` |

Cualquier otra ruta muestra la página 404. Un rol que abre una pantalla del otro ve un aviso de permiso insuficiente; la autorización real la decide siempre la API (403).

## Cómo funciona la sesión

- El token se guarda en `sessionStorage` (se borra al cerrar la pestaña) y se envía como `Authorization: Bearer …`.
- El JWT se decodifica solo para mostrar nombre, rol y vencimiento; no se usa como autorización.
- Un `401` de la API cierra la sesión y lleva al login con una explicación; al vencer el JWT pasa lo mismo.
- El token nunca se imprime en consola ni se incluye en mensajes de error.

## Avisos en tiempo real

`ProveedorAvisos` abre una sola conexión a `/ws?token=…` por sesión, la cierra al cerrar sesión, reintenta con espera progresiva (1, 2, 4, 8 y 16 s, cinco intentos) y no reintenta con el token vencido. Cada aviso (`estado_cambiado` para el cliente, `plan_nuevo` para el nutricionista) se muestra como notificación accesible e invalida las consultas de planes, así la pantalla se actualiza sin recargar. `useAvisos()` expone el estado de la conexión y los avisos recibidos.

## Dependencias relevantes

React 19, Vite 6, TypeScript estricto, React Router 7, TanStack Query 5, React Hook Form con Zod, Lucide React (iconos), Recharts (solo la gráfica de peso, con datos reales), Inter (`@fontsource-variable/inter`), Vitest y Testing Library. Estilos con CSS propio y variables, sin frameworks de componentes.

## Limitaciones conocidas

### Resuelto: `POST /planes` y `ClienteID`

La API ya no exige `ClienteID` cuando quien solicita es un cliente: el dueño sale del token y la ficha histórica de `clientes` queda opcional (migración `db/migraciones/016_cliente_id_opcional.sql`). «Solicitar plan» envía solo nombre y calorías. Si la cuenta no tiene perfil en `usuarios`, la API responde 422 `sin_perfil` y la pantalla lo explica.

### Otras

- El cliente no puede ver el nombre del nutricionista asignado (`GET /usuarios` es solo para nutricionistas); el detalle muestra «Asignado» o «Aún sin asignar».
- `GET /clientes` (fichas históricas, solo nutricionista) no tiene pantalla propia.
- El seguimiento del nutricionista filtra en memoria por `usuario_id`, porque la API le devuelve los registros de todos los clientes.
