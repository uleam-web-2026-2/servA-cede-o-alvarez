import { createContext, useContext } from 'react';

export type TipoToast = 'exito' | 'info' | 'error';

export interface DatosToast {
  tipo: TipoToast;
  titulo: string;
  detalle?: string;
}

export interface ValorToasts {
  mostrar: (toast: DatosToast) => void;
}

export const ContextoToasts = createContext<ValorToasts | null>(null);

export function useToasts(): ValorToasts {
  const valor = useContext(ContextoToasts);
  if (!valor) throw new Error('useToasts debe usarse dentro de ProveedorToasts.');
  return valor;
}
