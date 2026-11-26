# Taller 13 · Punto 3 · Las capturas del navegador

Las dos ventanas estaban abiertas simultáneamente en `http://localhost:5173` durante la vuelta del plan 9.

- `aviso_navegador.png`: captura única de las dos ventanas abiertas al mismo tiempo. `cliente_demo` aparece conectado y recibe el aviso `estado_cambiado` del plan 9; `cliente_dos_demo` aparece conectado y no recibe ningún aviso. Los logs confirman el `POST /planes`, el `PATCH /planes/9` y las dos conexiones `GET /ws -> 101`.
