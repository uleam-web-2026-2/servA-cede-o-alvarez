import { useQuery } from '@tanstack/react-query';
import { ArrowLeft } from 'lucide-react';
import { Link, useParams } from 'react-router';
import { claves } from '../../api/claves';
import { listarPlanesAlimenticios } from '../../api/planes';
import { ComidasDelPlan } from '../../componentes/planes/ComidasDelPlan';
import { PagoPlan } from '../../componentes/planes/PagoPlan';
import { RecorridoEstado } from '../../componentes/planes/RecorridoEstado';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { EstadoPlan } from '../../componentes/ui/EstadoPlan';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { Tarjeta } from '../../componentes/ui/Tarjeta';
import { DESCRIPCION_ESTADO, formatearFecha, formatearNumero } from '../../utilidades/formato';
import { CabeceraPagina } from '../Cabecera';

export function DetallePlanCliente() {
  const { id } = useParams();
  const planId = Number(id);
  // La lista ya viene filtrada por dueño y suele estar en caché: no hace falta otra consulta.
  const planes = useQuery({ queryKey: claves.planesAlimenticios, queryFn: listarPlanesAlimenticios });

  const volver = (
    <Link className="enlace enlace--con-icono" to="/app/planes">
      <ArrowLeft aria-hidden="true" size={16} />
      Volver a mis planes
    </Link>
  );

  return (
    <div className="pagina">
      {volver}
      <BloqueConsulta
        consulta={planes}
        textoCarga="Cargando el plan…"
        esVacio={(lista) => !lista.some((plan) => plan.id === planId)}
        vacio={
          <EstadoVacio
            titulo="No encontramos este plan"
            descripcion="Puede que no exista o que no sea tuyo. Revisa tu lista de planes."
          />
        }
      >
        {(lista) => {
          const plan = lista.find((p) => p.id === planId);
          if (!plan) return null;
          return (
            <>
              <CabeceraPagina titulo={plan.nombre} acciones={<EstadoPlan estado={plan.estado} />} />
              <Tarjeta titulo="Etapa del plan">
                <RecorridoEstado estado={plan.estado} />
                <p className="plan-destacado__explicacion">{DESCRIPCION_ESTADO[plan.estado]}</p>
                <dl className="datos-plan">
                  <div>
                    <dt>Calorías al día</dt>
                    <dd>{formatearNumero(plan.calorias_diarias)} kcal</dd>
                  </div>
                  <div>
                    <dt>Solicitado</dt>
                    <dd>{formatearFecha(plan.creado)}</dd>
                  </div>
                  <div>
                    <dt>Nutricionista</dt>
                    <dd>{plan.nutricionista_id ? 'Asignado' : 'Aún sin asignar'}</dd>
                  </div>
                </dl>
              </Tarjeta>
              <Tarjeta titulo="Comidas del plan">
                <ComidasDelPlan planId={plan.id} />
              </Tarjeta>
              {(plan.estado === 'activo' || plan.estado === 'pagada') && (
                <PagoPlan planId={plan.id} planPagado={plan.estado === 'pagada'} />
              )}
            </>
          );
        }}
      </BloqueConsulta>
    </div>
  );
}
