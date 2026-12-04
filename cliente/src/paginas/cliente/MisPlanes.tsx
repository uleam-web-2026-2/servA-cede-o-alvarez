import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router';
import { claves } from '../../api/claves';
import { listarPlanesAlimenticios } from '../../api/planes';
import type { PlanAlimenticio } from '../../api/tipos';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { EstadoPlan } from '../../componentes/ui/EstadoPlan';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { TablaResponsiva, type Columna } from '../../componentes/ui/TablaResponsiva';
import { formatearFecha, formatearNumero, ordenarPorFechaDesc } from '../../utilidades/formato';
import { CabeceraPagina } from '../Cabecera';

const columnas: Columna<PlanAlimenticio>[] = [
  {
    clave: 'nombre',
    titulo: 'Plan',
    celda: (plan) => (
      <Link className="enlace" to={`/app/planes/${plan.id}`}>
        {plan.nombre}
      </Link>
    ),
  },
  { clave: 'calorias', titulo: 'Calorías al día', numerica: true, celda: (plan) => `${formatearNumero(plan.calorias_diarias)} kcal` },
  { clave: 'estado', titulo: 'Estado', celda: (plan) => <EstadoPlan estado={plan.estado} /> },
  { clave: 'fecha', titulo: 'Solicitado', celda: (plan) => formatearFecha(plan.creado) },
];

export function MisPlanes() {
  const planes = useQuery({ queryKey: claves.planesAlimenticios, queryFn: listarPlanesAlimenticios });
  return (
    <div className="pagina">
      <CabeceraPagina
        titulo="Mis planes"
        descripcion="Todos los planes que solicitaste y en qué etapa está cada uno."
        acciones={
          <Link className="boton boton--primario" to="/app/solicitar">
            <span>Solicitar un plan</span>
          </Link>
        }
      />
      <BloqueConsulta
        consulta={planes}
        textoCarga="Cargando tus planes…"
        tituloError="No pudimos cargar tus planes"
        vacio={<EstadoVacio titulo="Todavía no tienes planes" descripcion="Solicita tu primer plan para empezar." />}
      >
        {(lista) => (
          <TablaResponsiva
            descripcion="Mis planes de alimentación"
            columnas={columnas}
            filas={ordenarPorFechaDesc(lista, (plan) => plan.creado)}
            claveFila={(plan) => plan.id}
          />
        )}
      </BloqueConsulta>
    </div>
  );
}
