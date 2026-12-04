import react from '@vitejs/plugin-react';
import { loadEnv, type Plugin } from 'vite';
import { defineConfig } from 'vitest/config';

/**
 * WhatsApp y las redes sociales piden la imagen de la tarjeta con dirección
 * completa. En el build publicado VITE_URL_PUBLICA la da; sin ella queda una
 * ruta relativa, que sirve en desarrollo.
 */
function etiquetasOpenGraph(urlPublica: string): Plugin {
  const base = urlPublica.replace(/\/$/, '');
  return {
    name: 'etiquetas-open-graph',
    transformIndexHtml: (html) => html.replaceAll('__URL_PUBLICA__', base),
  };
}

export default defineConfig(({ mode }) => ({
  plugins: [react(), etiquetasOpenGraph(loadEnv(mode, '.', 'VITE_').VITE_URL_PUBLICA ?? '')],
  build: {
    rollupOptions: {
      output: {
        // Las librerías grandes en archivos propios: se cachean aparte y ningún archivo pasa de 500 kB.
        manualChunks: {
          react: ['react', 'react-dom', 'react-router'],
          datos: ['@tanstack/react-query', 'react-hook-form', 'zod', '@hookform/resolvers'],
          graficas: ['recharts'],
        },
      },
    },
  },
  server: { port: 5173, strictPort: true },
  preview: { port: 5173, strictPort: true },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/pruebas/setup.ts'],
    css: false,
    restoreMocks: true,
  },
}));
