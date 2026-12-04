import { QueryClient } from '@tanstack/react-query';
import { ErrorApi } from './api/cliente-http';

export function crearQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 30_000,
        refetchOnWindowFocus: false,
        // No se reintenta lo que no va a cambiar: errores de permisos, datos o sesión.
        retry: (intentos, error) => !(error instanceof ErrorApi && error.estado >= 400 && error.estado < 500) && intentos < 2,
      },
      mutations: { retry: false },
    },
  });
}
