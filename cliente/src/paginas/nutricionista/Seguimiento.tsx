import { useQuery } from '@tanstack/react-query';
import { useSearchParams } from 'react-router';
import { claves } from '../../api/claves';
import {
  listarActividades,
  listarAlimentos,
  listarConsumos,
  listarObjetivos,
  listarPesos,
  listarUsuarios,
} from '../../api/seguimiento';
import { GraficaPeso } from '../../componentes/seguimiento/GraficaPeso';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { MensajeError } from '../../componentes/ui/MensajeError';
import { Select } from '../../componentes/ui/Select';
import { Skeleton } from '../../componentes/ui/Skeleton';
import { Tarjeta } from '../../componentes/ui/Tarjeta';
import { formatearFecha, formatearFechaHora, formatearNumero, ordenarPorFechaDesc } from '../../utilidades/formato';
import { CabeceraPagina } from '../Cabecera';

function SeguimientoDe({ usuarioId }: { usuarioId: number }) {
  const objetivos = useQuery({ queryKey: claves.objetivos(usuarioId), queryFn: () => listarObjetivos(usuarioId) });
  const consumos = useQuery({ queryKey: claves.consumos(usuarioId), queryFn: () => listarConsumos(usuarioId) });
  const actividades = useQuery({ queryKey: claves.actividades(usuarioId), queryFn: () => listarActividades(usuarioId) });
  const pesos = useQuery({ queryKey: claves.pesos(usuarioId), queryFn: () => listarPesos(usuarioId) });
  const alimentos = useQuery({ queryKey: claves.alimentos, queryFn: listarAlimentos, staleTime: 10 * 60_000 });
  const nombres = new Map((alimentos.data ?? []).map((a) => [a.id, a.nombre]));
  const delCliente = <T extends { usuario_id: number }>(lista: T[]) => lista.filter((r) => r.usuario_id === usuarioId);

  return (
    <div className="rejilla rejilla--2">
      <Tarjeta titulo="Objetivos">
        <BloqueConsulta
          consulta={objetivos}
          textoCarga="Cargando objetivos…"
          esVacio={(lista) => delCliente(lista).length === 0}
          vacio={<p className="texto-suave">Este cliente no tiene objetivos registrados.</p>}
        >
          {(lista) => (
            <ul className="lista-simple">
              {ordenarPorFechaDesc(delCliente(lista), (o) => o.fecha_inicio).map((o) => (
                <li key={o.id}>
                  <span>
                    {formatearNumero(o.calorias_diarias_meta)} kcal al día · meta {formatearNumero(o.peso_meta_kg)} kg
                  </span>
                  <span className="texto-suave">
                    desde el {formatearFecha(o.fecha_inicio)}
                    {o.fecha_objetivo ? ` hasta el ${formatearFecha(o.fecha_objetivo)}` : ''}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </BloqueConsulta>
      </Tarjeta>

      <Tarjeta titulo="Peso">
        <BloqueConsulta
          consulta={pesos}
          textoCarga="Cargando el peso…"
          esVacio={(lista) => delCliente(lista).length === 0}
          vacio={<p className="texto-suave">Este cliente no ha registrado su peso.</p>}
        >
          {(lista) => {
            const propios = delCliente(lista);
            return propios.length >= 2 ? (
              <GraficaPeso registros={propios} />
            ) : (
              <p>
                {formatearNumero(propios[0].peso_kg)} kg el {formatearFechaHora(propios[0].registrado)}. Con otro registro se verá la
                evolución.
              </p>
            );
          }}
        </BloqueConsulta>
      </Tarjeta>

      <Tarjeta titulo="Consumos recientes">
        {alimentos.isError && (
          <MensajeError
            error={alimentos.error}
            titulo="No pudimos cargar el catálogo de alimentos"
            alReintentar={() => void alimentos.refetch()}
            reintentando={alimentos.isFetching}
          />
        )}
        <BloqueConsulta
          consulta={consumos}
          textoCarga="Cargando consumos…"
          esVacio={(lista) => delCliente(lista).length === 0}
          vacio={<p className="texto-suave">Este cliente no ha registrado consumos.</p>}
        >
          {(lista) => (
            <ul className="lista-simple">
              {ordenarPorFechaDesc(delCliente(lista), (c) => c.registrado)
                .slice(0, 10)
                .map((c) => (
                  <li key={c.id}>
                    <span>
                      {nombres.get(c.alimento_id) ?? 'Alimento sin nombre'} · {formatearNumero(c.cantidad_g)} g
                    </span>
                    <span className="texto-suave">{formatearFechaHora(c.registrado)}</span>
                  </li>
                ))}
            </ul>
          )}
        </BloqueConsulta>
      </Tarjeta>

      <Tarjeta titulo="Actividad física">
        <BloqueConsulta
          consulta={actividades}
          textoCarga="Cargando actividad…"
          esVacio={(lista) => delCliente(lista).length === 0}
          vacio={<p className="texto-suave">Este cliente no ha registrado actividad.</p>}
        >
          {(lista) => (
            <ul className="lista-simple">
              {ordenarPorFechaDesc(delCliente(lista), (a) => a.fecha_hora)
                .slice(0, 10)
                .map((a) => (
                  <li key={a.id}>
                    <span>
                      {a.tipo} · {a.duracion_min} min
                    </span>
                    <span className="texto-suave">{formatearFechaHora(a.fecha_hora)}</span>
                  </li>
                ))}
            </ul>
          )}
        </BloqueConsulta>
      </Tarjeta>
    </div>
  );
}

export function Seguimiento() {
  const [parametros, setParametros] = useSearchParams();
  const usuarios = useQuery({ queryKey: claves.usuarios, queryFn: listarUsuarios });
  const elegido = Number(parametros.get('usuario'));
  const clientes = (usuarios.data ?? []).filter((u) => u.rol === 'cliente');
  const cliente = clientes.find((u) => u.id === elegido);

  return (
    <div className="pagina">
      <CabeceraPagina
        titulo={cliente ? `Seguimiento de ${cliente.nombre}` : 'Seguimiento'}
        descripcion="Objetivos, peso, consumos y actividad de un cliente."
      />
      {usuarios.isPending && <Skeleton lineas={1} texto="Cargando los clientes…" />}
      {usuarios.isError && <MensajeError error={usuarios.error} alReintentar={() => void usuarios.refetch()} />}
      {usuarios.isSuccess && (
        <div className="filtros">
          <Select
            etiqueta="Cliente"
            value={cliente ? String(cliente.id) : ''}
            onChange={(evento) => {
              const valor = evento.target.value;
              setParametros(valor ? { usuario: valor } : {}, { replace: true });
            }}
          >
            <option value="">Elige un cliente</option>
            {clientes.map((u) => (
              <option key={u.id} value={u.id}>
                {u.nombre} ({u.correo})
              </option>
            ))}
          </Select>
        </div>
      )}
      {usuarios.isSuccess &&
        (cliente ? (
          <SeguimientoDe key={cliente.id} usuarioId={cliente.id} />
        ) : (
          <EstadoVacio
            titulo={clientes.length === 0 ? 'Todavía no hay clientes con perfil' : 'Elige un cliente'}
            descripcion={clientes.length === 0 ? undefined : 'Verás solo los registros de la persona que elijas.'}
          />
        ))}
    </div>
  );
}
