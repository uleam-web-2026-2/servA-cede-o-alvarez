import { createContext } from 'react';
import { ESTADOS_PLAN, type Aviso } from '../api/tipos';

export type EstadoConexion = 'conectando' | 'conectado' | 'reintentando' | 'desconectado';

export interface AvisoRecibido extends Aviso {
  recibido: Date;
}

export interface ValorAvisos {
  estado: EstadoConexion;
  recientes: AvisoRecibido[];
}

export const ContextoAvisos = createContext<ValorAvisos | null>(null);

/** Valida un mensaje del WebSocket: al menos tipo (texto) e id (número). */
export function interpretarAviso(dato: unknown): Aviso | null {
  if (typeof dato !== 'string') return null;
  try {
    const valor = JSON.parse(dato) as Record<string, unknown>;
    if (typeof valor.tipo !== 'string' || typeof valor.id !== 'number') return null;
    const estado = ESTADOS_PLAN.find((e) => e === valor.estado);
    return { tipo: valor.tipo, id: valor.id, estado };
  } catch {
    return null;
  }
}
