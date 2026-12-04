/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API_URL?: string;
  readonly VITE_WS_URL?: string;
  /** Cupón que se muestra a quien llega con ?ref= (por defecto BIENVENIDA10). */
  readonly VITE_CUPON_BIENVENIDA?: string;
  /** Token público de Cloudflare Web Analytics; sin él no se carga la analítica. */
  readonly VITE_CF_ANALYTICS_TOKEN?: string;
  /** Dirección pública del cliente, para las etiquetas Open Graph. */
  readonly VITE_URL_PUBLICA?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
