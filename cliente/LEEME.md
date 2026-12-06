# Cliente web de NutriBalance

El cliente es una aplicación web responsive hecha con React, Vite y TypeScript.
Permite que clientes y nutricionistas gestionen planes, seguimiento, pagos de
prueba, avisos en vivo, consumos y reportes.

## Ejecutar en local

```bash
cd cliente
npm install
copy .env.example .env
npm run dev
```

Configure en `.env` las variables `VITE_API_URL`, `VITE_WS_URL`,
`VITE_CUPON_BIENVENIDA`, `VITE_URL_PUBLICA` y, opcionalmente,
`VITE_CF_ANALYTICS_TOKEN`. Los archivos `.env` no se suben al repositorio.

## Construir y revisar

```bash
npm run lint
npm test -- --run
npm run build
```

## Publicación

- Cliente: https://nutribalance-cliente.onrender.com
- API: https://nutribalance-api-56gx.onrender.com

Enlace de campaña de ejemplo:

https://nutribalance-cliente.onrender.com/?ref=tiktok

Consulta el `README.md` del cliente para conocer las rutas y el detalle de la
arquitectura.
