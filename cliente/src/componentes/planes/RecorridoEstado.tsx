import { Check } from 'lucide-react';
import { RECORRIDO_PLAN, type EstadoPlan } from '../../api/tipos';
import { ETIQUETA_ESTADO } from '../../utilidades/formato';

/**
 * El recorrido de un plan por la máquina de estados del negocio:
 * solicitado → en revisión → activo → pagada → finalizado. Un plan cancelado
 * salió del recorrido: se dice en texto.
 */
export function RecorridoEstado({ estado }: { estado: EstadoPlan }) {
  if (estado === 'cancelado') {
    return (
      <p className="aviso aviso--advertencia" role="status">
        Plan cancelado: se canceló antes de pagarse y queda en el historial.
      </p>
    );
  }
  const actual = RECORRIDO_PLAN.indexOf(estado);
  return (
    <ol className="recorrido" aria-label={`Etapa del plan: ${ETIQUETA_ESTADO[estado]}`}>
      {RECORRIDO_PLAN.map((paso, indice) => {
        const situacion = indice < actual ? 'hecho' : indice === actual ? 'actual' : 'pendiente';
        return (
          <li
            key={paso}
            className={`recorrido__paso recorrido__paso--${situacion} recorrido__paso--${paso}`}
            aria-current={situacion === 'actual' ? 'step' : undefined}
          >
            <span className="recorrido__marca" aria-hidden="true">
              {situacion === 'hecho' ? <Check size={14} strokeWidth={3} /> : indice + 1}
            </span>
            <span className="recorrido__texto">
              {ETIQUETA_ESTADO[paso]}
              {situacion === 'hecho' && <span className="solo-lectores"> (completado)</span>}
              {situacion === 'pendiente' && <span className="solo-lectores"> (pendiente)</span>}
            </span>
          </li>
        );
      })}
    </ol>
  );
}
