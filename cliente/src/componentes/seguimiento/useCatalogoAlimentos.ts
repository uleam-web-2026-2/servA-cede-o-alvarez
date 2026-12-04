import { useQuery } from '@tanstack/react-query';
import { claves } from '../../api/claves';
import { listarAlimentos } from '../../api/seguimiento';

/** Catálogo real de GET /alimentos, compartido por todas las pantallas. Cambia poco: se guarda 10 minutos. */
export function useCatalogoAlimentos() {
  return useQuery({ queryKey: claves.alimentos, queryFn: listarAlimentos, staleTime: 10 * 60_000 });
}

/**
 * Nombre visible de un alimento. Si el catálogo no lo trae, se muestra su número
 * en vez de un texto genérico, para que se note que falta el dato.
 */
export function nombreAlimento(nombres: Map<number, string>, id: number): string {
  return nombres.get(id) ?? `Alimento n.º ${id}`;
}
