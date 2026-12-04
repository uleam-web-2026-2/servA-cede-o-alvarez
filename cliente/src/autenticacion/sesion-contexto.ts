import { createContext, useContext } from 'react';
import type { DatosToken } from '../api/autenticacion';
import type { Rol } from '../api/tipos';

export interface Sesion extends DatosToken {
  token: string;
}

export interface ValorSesion {
  sesion: Sesion | null;
  /** Por qué se cerró la última sesión (vencida, 401…), para explicarlo en el login. */
  motivoCierre: string | null;
  iniciar: (token: string) => Sesion | null;
  cerrar: (motivo?: string) => void;
}

export const ContextoSesion = createContext<ValorSesion | null>(null);

export const CLAVE_TOKEN = 'nutribalance.sesion';

export function useSesion(): ValorSesion {
  const valor = useContext(ContextoSesion);
  if (!valor) throw new Error('useSesion debe usarse dentro de ProveedorSesion.');
  return valor;
}

/** La sesión ya confirmada; solo para pantallas dentro de RutaProtegida. */
export function useSesionActiva(): Sesion {
  const { sesion } = useSesion();
  if (!sesion) throw new Error('No hay una sesión activa.');
  return sesion;
}

export function rutaInicio(rol: Rol): string {
  return rol === 'nutricionista' ? '/admin' : '/app';
}

export const NOMBRE_ROL: Record<Rol, string> = {
  cliente: 'Cliente',
  nutricionista: 'Nutricionista',
};
