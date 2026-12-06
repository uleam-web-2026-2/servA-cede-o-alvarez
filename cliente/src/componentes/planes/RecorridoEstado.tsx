import { Check } from 'lucide-react';
import { ESTADOS_PLAN, type EstadoPlan } from '../../api/tipos';
import { ETIQUETA_ESTADO } from '../../utilidades/formato';

/**
 * El recorrido de un plan por la máquina de estados del negocio:
 * solicitado → en revisión → activo → pagada → finalizado.
 */
export function RecorridoEstado({ estado }: { estado: EstadoPlan }) {
  const actual = ESTADOS_PLAN.indexOf(estado);
  return (
    <ol className="recorrido" aria-label={`Etapa del plan: ${ETIQUETA_ESTADO[estado]}`}>
      {ESTADOS_PLAN.map((paso, indice) => {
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
