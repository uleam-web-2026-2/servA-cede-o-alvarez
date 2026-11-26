# Taller 13 · Pendientes

## Las líneas de cierre del WebSocket del plan 9 en `logs_avisos.txt`

**Qué probamos.** En la vuelta de la captura (plan 9), las dos ventanas iniciaron sesión (`POST /login -> 200` a las 16:37:14 y 16:37:56) y recibimos los `PATCH /planes/9 -> 200`. Para que aparezcan las líneas `GET /ws -> 101` hay que cerrar las ventanas antes de copiar el registro, porque `Registro` escribe la línea cuando `Conectar` termina.

**Qué salió.** Copiamos el registro tres veces con las ventanas todavía abiertas, y después reconstruimos la API para el reto (`docker compose up -d --build`). Al recrear el contenedor, `docker compose logs` ya no muestra el registro del anterior, así que las dos líneas de cierre de esa vuelta no quedaron guardadas.

**Lo que sí está.** `logs_avisos.txt` tiene los inicios de sesión, el `POST /planes` y los dos `PATCH /planes/9` de la vuelta de la captura, y dos líneas `GET /ws -> 101`: la del curl (16:20:47) y la de la ventana de la vuelta del plan 7 (16:28:38, abierta 3 min). En ninguna aparece el token: `Registro` escribe solo `r.URL.Path`.
