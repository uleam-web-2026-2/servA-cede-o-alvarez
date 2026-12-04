import { useQuery } from '@tanstack/react-query';
import { Activity, Apple, FilePlus2, Scale } from 'lucide-react';
import { Link } from 'react-router';
import { claves } from '../../api/claves';
import { listarPlanesAlimenticios } from '../../api/planes';
import { listarActividades, listarObjetivos, listarPesos } from '../../api/seguimiento';
import { useSesionActiva } from '../../autenticacion/sesion-contexto';
import { RecorridoEstado } from '../../componentes/planes/RecorridoEstado';
import { TarjetaPerfil } from '../../componentes/cuenta/TarjetaPerfil';
import { useMiPerfil } from '../../componentes/cuenta/useMiPerfil';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { EstadoPlan } from '../../componentes/ui/EstadoPlan';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { Tarjeta } from '../../componentes/ui/Tarjeta';
import { useAvisos } from '../../websocket/useAvisos';
import {
  DESCRIPCION_ESTADO,
  ETIQUETA_ESTADO,
  formatearFecha,
  formatearFechaHora,
  formatearHora,
  formatearNumero,
  masReciente,
  ordenarPorFechaDesc,
} from '../../utilidades/formato';
import { CabeceraPagina } from '../Cabecera';

export function PanelCliente() {
  const sesion = useSesionActiva();
  const perfil = useMiPerfil();
  const { recientes } = useAvisos();
  const planes = useQuery({ queryKey: claves.planesAlimenticios, queryFn: listarPlanesAlimenticios });
  const objetivos = useQuery({ queryKey: claves.objetivos(), queryFn: () => listarObjetivos() });
  const pesos = useQuery({ queryKey: claves.pesos(), queryFn: () => listarPesos() });
  const actividades = useQuery({ queryKey: claves.actividades(), queryFn: () => listarActividades() });

  return (
    <div className="pagina">
      <CabeceraPagina titulo={`Hola, ${perfil.data?.nombre ?? sesion.nombre}`} descripcion="Así va tu plan y tu seguimiento." />

      <Tarjeta titulo="Tu plan más reciente" className="panel__plan">
        <BloqueConsulta
          consulta={planes}
          textoCarga="Cargando tu plan…"
          vacio={
            <EstadoVacio
              titulo="Todavía no tienes un plan"
              descripcion="Solicita uno y un nutricionista lo preparará para ti."
              accion={
                <Link className="boton boton--primario" to="/app/solicitar">
                  <FilePlus2 aria-hidden="true" size={18} />
                  <span>Solicitar un plan</span>
                </Link>
              }
            />
          }
        >
          {(lista) => {
            const plan = masReciente(lista, (p) => p.creado);
            if (!plan) return null;
            return (
              <div className="plan-destacado">
                <div className="plan-destacado__cabecera">
                  <div>
                    <p className="plan-destacado__nombre">{plan.nombre}</p>
                    <p className="texto-suave">
                      {formatearNumero(plan.calorias_diarias)} kcal al día · solicitado el {formatearFecha(plan.creado)}
                    </p>
                  </div>
                  <EstadoPlan estado={plan.estado} />
                </div>
                <RecorridoEstado estado={plan.estado} />
                <p className="plan-destacado__explicacion">{DESCRIPCION_ESTADO[plan.estado]}</p>
                <Link className="enlace" to={`/app/planes/${plan.id}`}>
                  Ver el detalle del plan
                </Link>
              </div>
            );
          }}
        </BloqueConsulta>
      </Tarjeta>

      <div className="rejilla rejilla--3">
        <Tarjeta titulo="Objetivo calórico" nivel={2}>
          <BloqueConsulta
            consulta={objetivos}
            textoCarga="Cargando tu objetivo…"
            vacio={<p className="texto-suave">Tu nutricionista aún no registra un objetivo.</p>}
          >
            {(lista) => {
              const objetivo = masReciente(lista, (o) => o.fecha_inicio);
              if (!objetivo) return null;
              return (
                <p className="dato">
                  <span className="dato__valor">{formatearNumero(objetivo.calorias_diarias_meta)}</span>
                  <span className="dato__unidad">kcal al día</span>
                  <span className="dato__nota">Meta de peso: {formatearNumero(objetivo.peso_meta_kg)} kg</span>
                </p>
              );
            }}
          </BloqueConsulta>
        </Tarjeta>

        <Tarjeta titulo="Último peso">
          <BloqueConsulta
            consulta={pesos}
            textoCarga="Cargando tu peso…"
            vacio={
              <EstadoVacio
                titulo="Sin registros de peso"
                accion={
                  <Link className="enlace" to="/app/peso">
                    Registrar mi peso
                  </Link>
                }
              />
            }
          >
            {(lista) => {
              const ultimo = masReciente(lista, (p) => p.registrado);
              if (!ultimo) return null;
              return (
                <p className="dato">
                  <span className="dato__valor">{formatearNumero(ultimo.peso_kg)}</span>
                  <span className="dato__unidad">kg</span>
                  <span className="dato__nota">{formatearFechaHora(ultimo.registrado)}</span>
                </p>
              );
            }}
          </BloqueConsulta>
        </Tarjeta>

        <Tarjeta titulo="Actividad reciente">
          <BloqueConsulta
            consulta={actividades}
            textoCarga="Cargando tu actividad…"
            vacio={
              <EstadoVacio
                titulo="Sin actividad registrada"
                accion={
                  <Link className="enlace" to="/app/actividades">
                    Registrar una actividad
                  </Link>
                }
              />
            }
          >
            {(lista) => (
              <ul className="lista-simple">
                {ordenarPorFechaDesc(lista, (a) => a.fecha_hora)
                  .slice(0, 3)
                  .map((actividad) => (
                    <li key={actividad.id}>
                      <span>
                        {actividad.tipo} · {actividad.duracion_min} min
                      </span>
                      <span className="texto-suave">{formatearFechaHora(actividad.fecha_hora)}</span>
                    </li>
                  ))}
              </ul>
            )}
          </BloqueConsulta>
        </Tarjeta>
      </div>

      <div className="rejilla rejilla--2">
        <Tarjeta titulo="Registrar seguimiento">
          <ul className="acciones-rapidas">
            <li>
              <Link to="/app/consumos" className="accion-rapida">
                <Apple aria-hidden="true" size={20} />
                <span>Lo que comí</span>
              </Link>
            </li>
            <li>
              <Link to="/app/actividades" className="accion-rapida">
                <Activity aria-hidden="true" size={20} />
                <span>Actividad física</span>
              </Link>
            </li>
            <li>
              <Link to="/app/peso" className="accion-rapida">
                <Scale aria-hidden="true" size={20} />
                <span>Mi peso</span>
              </Link>
            </li>
          </ul>
        </Tarjeta>

        <Tarjeta titulo="Avisos de esta sesión">
          {recientes.length === 0 ? (
            <p className="texto-suave">Cuando tu nutricionista cambie el estado de un plan, te avisaremos aquí al instante.</p>
          ) : (
            <ul className="lista-simple" aria-live="polite">
              {recientes.map((aviso) => (
                <li key={`${aviso.id}-${aviso.recibido.getTime()}`}>
                  <span>
                    Plan {aviso.id}
                    {aviso.estado ? ` pasó a «${ETIQUETA_ESTADO[aviso.estado]}»` : ' cambió'}
                  </span>
                  <span className="texto-suave">{formatearHora(aviso.recibido)}</span>
                </li>
              ))}
            </ul>
          )}
        </Tarjeta>
      </div>
      <TarjetaPerfil rol="cliente" />
    </div>
  );
}
