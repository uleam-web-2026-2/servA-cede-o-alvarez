import { Inbox } from 'lucide-react';
import type { ReactNode } from 'react';

interface PropsEstadoVacio {
  titulo: string;
  descripcion?: string;
  accion?: ReactNode;
}

/** Una pantalla vacía es una invitación a actuar: dice qué falta y cómo seguir. */
export function EstadoVacio({ titulo, descripcion, accion }: PropsEstadoVacio) {
  return (
    <div className="vacio">
      <Inbox aria-hidden="true" size={28} className="vacio__icono" />
      <p className="vacio__titulo">{titulo}</p>
      {descripcion && <p className="vacio__descripcion">{descripcion}</p>}
      {accion && <div className="vacio__accion">{accion}</div>}
    </div>
  );
}
