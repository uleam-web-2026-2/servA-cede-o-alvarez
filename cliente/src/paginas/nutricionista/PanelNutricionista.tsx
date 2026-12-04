import { useQuery } from '@tanstack/react-query';
import { ChartLine, ClipboardList, Users } from 'lucide-react';
import { Link } from 'react-router';
import { claves } from '../../api/claves';
import { listarPlanes } from '../../api/planes';
import { ESTADOS_PLAN } from '../../api/tipos';
import { TarjetaPerfil } from '../../componentes/cuenta/TarjetaPerfil';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { EstadoPlan } from '../../componentes/ui/EstadoPlan';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { Tarjeta } from '../../componentes/ui/Tarjeta';
import { useAvisos } from '../../websocket/useAvisos';
import { ETIQUETA_ESTADO, formatearFecha, formatearHora, formatearNumero, ordenarPorFechaDesc } from '../../utilidades/formato';
import { CabeceraPagina } from '../Cabecera';

export function PanelNutricionista() {
  const planes = useQuery({ queryKey: claves.planes(), queryFn: () => listarPlanes() });
  const { recientes } = useAvisos();
  const nuevos = recientes.filter((aviso) => aviso.tipo === 'plan_nuevo');

  return (
    <div className="pagina">
      <CabeceraPagina titulo="Panel del nutricionista" descripcion="Las solicitudes que esperan revisión y el estado de todos los planes." />

      <BloqueConsulta
        consulta={planes}
        textoCarga="Cargando los planes…"
        vacio={<EstadoVacio titulo="Todavía no hay planes" descripcion="Cuando un cliente solicite un plan, aparecerá aquí." />}
      >
        {(lista) => (
          <>
            <ul className="resumen-estados" aria-label="Planes por estado">
              {ESTADOS_PLAN.map((estado) => (
                <li key={estado} className={`resumen-estados__item resumen-estados__item--${estado}`}>
                  <Link to={`/admin/planes?estado=${estado}`} className="resumen-estados__enlace">
                    <span className="resumen-estados__cantidad">{lista.filter((plan) => plan.Estado === estado).length}</span>
                    <span>{ETIQUETA_ESTADO[estado]}</span>
                  </Link>
                </li>
              ))}
            </ul>

            <Tarjeta titulo="Solicitudes recientes">
              {(() => {
                const solicitudes = ordenarPorFechaDesc(
                  lista.filter((plan) => plan.Estado === 'solicitado'),
                  (plan) => plan.Creado,
                ).slice(0, 5);
                if (solicitudes.length === 0) {
                  return <p className="texto-suave">No hay solicitudes esperando revisión.</p>;
                }
                return (
                  <ul className="lista-simple">
                    {solicitudes.map((plan) => (
                      <li key={plan.ID}>
                        <Link className="enlace" to={`/admin/planes/${plan.ID}`}>
                          {plan.Nombre}
                        </Link>
                        <span className="texto-suave">
                          {formatearNumero(plan.CaloriasDiarias)} kcal · {formatearFecha(plan.Creado)}
                        </span>
                        <EstadoPlan estado={plan.Estado} />
                      </li>
                    ))}
                  </ul>
                );
              })()}
            </Tarjeta>
          </>
        )}
      </BloqueConsulta>

      <div className="rejilla rejilla--2">
        <Tarjeta titulo="Accesos">
          <ul className="acciones-rapidas">
            <li>
              <Link to="/admin/planes" className="accion-rapida">
                <ClipboardList aria-hidden="true" size={20} />
                <span>Gestionar planes</span>
              </Link>
            </li>
            <li>
              <Link to="/admin/usuarios" className="accion-rapida">
                <Users aria-hidden="true" size={20} />
                <span>Usuarios</span>
              </Link>
            </li>
            <li>
              <Link to="/admin/seguimiento" className="accion-rapida">
                <ChartLine aria-hidden="true" size={20} />
                <span>Seguimiento de clientes</span>
              </Link>
            </li>
          </ul>
        </Tarjeta>
        <Tarjeta titulo="Planes nuevos en esta sesión">
          {nuevos.length === 0 ? (
            <p className="texto-suave">Cuando llegue una solicitud nueva la verás aquí, sin recargar.</p>
          ) : (
            <ul className="lista-simple" aria-live="polite">
              {nuevos.map((aviso) => (
                <li key={`${aviso.id}-${aviso.recibido.getTime()}`}>
                  <Link className="enlace" to={`/admin/planes/${aviso.id}`}>
                    Plan {aviso.id}
                  </Link>
                  <span className="texto-suave">recibido a las {formatearHora(aviso.recibido)}</span>
                </li>
              ))}
            </ul>
          )}
        </Tarjeta>
      </div>
      <TarjetaPerfil rol="nutricionista" />
    </div>
  );
}
