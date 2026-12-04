import { useContext } from 'react';
import { ContextoAvisos, type ValorAvisos } from './avisos-contexto';

/** Estado de la conexión en vivo y los avisos recibidos en esta sesión. */
export function useAvisos(): ValorAvisos {
  const valor = useContext(ContextoAvisos);
  if (!valor) throw new Error('useAvisos debe usarse dentro de ProveedorAvisos.');
  return valor;
}
