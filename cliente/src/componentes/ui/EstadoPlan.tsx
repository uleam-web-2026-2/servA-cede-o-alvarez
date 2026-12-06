import { Archive, Ban, CircleCheck, CircleDashed, Clock3 } from 'lucide-react';
import type { EstadoPlan as Estado } from '../../api/tipos';
import { ETIQUETA_ESTADO } from '../../utilidades/formato';

const ICONO = {
  solicitado: CircleDashed,
  en_revision: Clock3,
  activo: CircleCheck,
  pagada: CircleCheck,
  finalizado: Archive,
  cancelado: Ban,
};

/** Insignia del estado: icono y texto, nunca solo color. */
export function EstadoPlan({ estado }: { estado: Estado }) {
  const Icono = ICONO[estado];
  return (
    <span className={`estado estado--${estado}`}>
      <Icono aria-hidden="true" size={14} />
      {ETIQUETA_ESTADO[estado]}
    </span>
  );
}
