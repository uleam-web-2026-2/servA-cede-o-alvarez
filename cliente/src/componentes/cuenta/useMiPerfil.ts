import { useQuery } from '@tanstack/react-query';
import { claves } from '../../api/claves';
import { ErrorApi } from '../../api/cliente-http';
import { obtenerMiPerfil } from '../../api/seguimiento';

/** Perfil real de la cuenta. Solo informa: quien decide los permisos es la API. */
export function useMiPerfil() {
  return useQuery({ queryKey: claves.miPerfil, queryFn: obtenerMiPerfil, staleTime: 5 * 60_000 });
}

/** La API responde 404 cuando la cuenta todavía no tiene un perfil de negocio. */
export function esSinPerfil(error: unknown): boolean {
  return error instanceof ErrorApi && error.estado === 404;
}
