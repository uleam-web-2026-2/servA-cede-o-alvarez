import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

export default defineConfig({
  plugins: [react()],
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
});
