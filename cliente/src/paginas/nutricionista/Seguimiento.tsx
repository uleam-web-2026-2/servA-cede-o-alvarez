import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Pencil, Plus } from 'lucide-react';
import { useState } from 'react';
import { useSearchParams } from 'react-router';
import { claves } from '../../api/claves';
import { mensajeDeError } from '../../api/cliente-http';
import {
  actualizarObjetivo,
  crearObjetivo,
  listarActividades,
  listarConsumos,
  listarObjetivos,
  listarPesos,
  listarUsuarios,
} from '../../api/seguimiento';
import type { NuevoObjetivo, Objetivo, Usuario } from '../../api/tipos';
import { FormularioObjetivo } from '../../componentes/seguimiento/FormularioObjetivo';
import { GraficaPeso } from '../../componentes/seguimiento/GraficaPeso';
import { nombreAlimento, useCatalogoAlimentos } from '../../componentes/seguimiento/useCatalogoAlimentos';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { Boton } from '../../componentes/ui/Boton';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { MensajeError } from '../../componentes/ui/MensajeError';
import { Select } from '../../componentes/ui/Select';
import { Skeleton } from '../../componentes/ui/Skeleton';
import { Tarjeta } from '../../componentes/ui/Tarjeta';
import { useToasts } from '../../componentes/ui/toast-contexto';
import {
  diaAIso,
  formatearDia,
  formatearFechaHora,
  formatearNumero,
  hoyParaCampo,
  isoADia,
  ordenarPorFechaDesc,
} from '../../utilidades/formato';
import type { ValoresObjetivo } from '../../validacion/esquemas';
import { CabeceraPagina } from '../Cabecera';

function cuerpoObjetivo(usuarioId: number, valores: ValoresObjetivo): NuevoObjetivo {
  return {
    usuario_id: usuarioId,
    peso_meta_kg: valores.peso_meta_kg,
    calorias_diarias_meta: valores.calorias_diarias_meta,
    fecha_inicio: diaAIso(valores.fecha_inicio),
    ...(valores.fecha_objetivo ? { fecha_objetivo: diaAIso(valores.fecha_objetivo) } : {}),
  };
}

function useRefrescarObjetivos(usuarioId: number) {
  const queryClient = useQueryClient();
  return () => void queryClient.invalidateQueries({ queryKey: claves.objetivos(usuarioId) });
}

function FilaObjetivo({ objetivo, usuarioId }: { objetivo: Objetivo; usuarioId: number }) {
  const refrescar = useRefrescarObjetivos(usuarioId);
  const { mostrar } = useToasts();
  const [editando, setEditando] = useState(false);
  const guardar = useMutation({
    mutationFn: (valores: ValoresObjetivo) => actualizarObjetivo(objetivo.id, cuerpoObjetivo(usuarioId, valores)),
    onSuccess: () => {
      refrescar();
      setEditando(false);
      mostrar({ tipo: 'exito', titulo: 'Objetivo actualizado' });
    },
  });

  if (editando) {
    return (
      <li className="objetivo objetivo--editando">
        <FormularioObjetivo
          inicial={{
            peso_meta_kg: objetivo.peso_meta_kg,
            calorias_diarias_meta: objetivo.calorias_diarias_meta,
            fecha_inicio: isoADia(objetivo.fecha_inicio),
            fecha_objetivo: isoADia(objetivo.fecha_objetivo),
          }}
          textoEnviar="Guardar objetivo"
          textoEnviando="Guardando…"
          procesando={guardar.isPending}
          error={guardar.isError ? mensajeDeError(guardar.error) : undefined}
          alEnviar={(valores) => guardar.mutate(valores)}
          alCancelar={() => setEditando(false)}
        />
      </li>
    );
  }

  return (
    <li className="objetivo">
      <span>
        {formatearNumero(objetivo.calorias_diarias_meta)} kcal al día · meta {formatearNumero(objetivo.peso_meta_kg)} kg
      </span>
      <span className="texto-suave">
        desde el {formatearDia(objetivo.fecha_inicio)}
        {objetivo.fecha_objetivo ? ` hasta el ${formatearDia(objetivo.fecha_objetivo)}` : ''}
      </span>
      <Boton
        variante="fantasma"
        icono={<Pencil aria-hidden="true" size={16} />}
        aria-label={`Editar el objetivo de ${formatearNumero(objetivo.calorias_diarias_meta)} kcal`}
        onClick={() => setEditando(true)}
      >
        Editar
      </Boton>
    </li>
  );
}

function ObjetivosDelCliente({ cliente }: { cliente: Usuario }) {
  const objetivos = useQuery({ queryKey: claves.objetivos(cliente.id), queryFn: () => listarObjetivos(cliente.id) });
  const refrescar = useRefrescarObjetivos(cliente.id);
  const { mostrar } = useToasts();
  const [creando, setCreando] = useState(false);
  const crear = useMutation({
    mutationFn: (valores: ValoresObjetivo) => crearObjetivo(cuerpoObjetivo(cliente.id, valores)),
    onSuccess: () => {
      refrescar();
      setCreando(false);
      mostrar({ tipo: 'exito', titulo: `Objetivo creado para ${cliente.nombre}` });
    },
  });

  return (
    <Tarjeta
      titulo="Objetivos"
      acciones={
        !creando && (
          <Boton variante="secundario" icono={<Plus aria-hidden="true" size={16} />} onClick={() => setCreando(true)}>
            Nuevo objetivo
          </Boton>
        )
      }
    >
      {creando && (
        <div className="bloque-formulario">
          <h3 className="subtitulo">Nuevo objetivo para {cliente.nombre}</h3>
          <FormularioObjetivo
            inicial={{ fecha_inicio: hoyParaCampo(), fecha_objetivo: '' }}
            textoEnviar="Crear objetivo"
            textoEnviando="Creando…"
            procesando={crear.isPending}
            error={crear.isError ? mensajeDeError(crear.error) : undefined}
            alEnviar={(valores) => crear.mutate(valores)}
            alCancelar={() => setCreando(false)}
          />
        </div>
      )}
      <BloqueConsulta
        consulta={objetivos}
        textoCarga="Cargando objetivos…"
        tituloError="No pudimos cargar los objetivos"
        vacio={<p className="texto-suave">Este cliente no tiene objetivos registrados.</p>}
      >
        {(lista) => (
          <ul className="lista-simple">
            {ordenarPorFechaDesc(lista, (o) => o.fecha_inicio).map((o) => (
              <FilaObjetivo key={o.id} objetivo={o} usuarioId={cliente.id} />
            ))}
          </ul>
        )}
      </BloqueConsulta>
    </Tarjeta>
  );
}

/** Todo se pide ya filtrado con ?usuario_id: el navegador no recibe registros de otras personas. */
function SeguimientoDe({ cliente }: { cliente: Usuario }) {
  const usuarioId = cliente.id;
  const consumos = useQuery({ queryKey: claves.consumos(usuarioId), queryFn: () => listarConsumos(usuarioId) });
  const actividades = useQuery({ queryKey: claves.actividades(usuarioId), queryFn: () => listarActividades(usuarioId) });
  const pesos = useQuery({ queryKey: claves.pesos(usuarioId), queryFn: () => listarPesos(usuarioId) });
  const catalogo = useCatalogoAlimentos();
  const nombres = new Map((catalogo.data ?? []).map((a) => [a.id, a.nombre]));

  return (
    <div className="rejilla rejilla--2">
      <ObjetivosDelCliente cliente={cliente} />

      <Tarjeta titulo="Peso">
        <BloqueConsulta
          consulta={pesos}
          textoCarga="Cargando el peso…"
          tituloError="No pudimos cargar el peso"
          vacio={<p className="texto-suave">Este cliente no ha registrado su peso.</p>}
        >
          {(lista) =>
            lista.length >= 2 ? (
              <GraficaPeso registros={lista} />
            ) : (
              <p>
                {formatearNumero(lista[0].peso_kg)} kg el {formatearFechaHora(lista[0].registrado)}. Con otro registro se verá la
                evolución.
              </p>
            )
          }
        </BloqueConsulta>
      </Tarjeta>

      <Tarjeta titulo="Consumos recientes">
        {catalogo.isError && (
          <MensajeError
            error={catalogo.error}
            titulo="No pudimos cargar el catálogo de alimentos"
            alReintentar={() => void catalogo.refetch()}
            reintentando={catalogo.isFetching}
          />
        )}
        <BloqueConsulta
          consulta={consumos}
          textoCarga="Cargando consumos…"
          tituloError="No pudimos cargar los consumos"
          vacio={<p className="texto-suave">Este cliente no ha registrado consumos.</p>}
        >
          {(lista) => (
            <ul className="lista-simple">
              {ordenarPorFechaDesc(lista, (c) => c.registrado)
                .slice(0, 10)
                .map((c) => (
                  <li key={c.id}>
                    <span>
                      {catalogo.isSuccess ? nombreAlimento(nombres, c.alimento_id) : `Alimento n.º ${c.alimento_id}`} ·{' '}
                      {formatearNumero(c.cantidad_g)} g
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
          tituloError="No pudimos cargar la actividad"
          vacio={<p className="texto-suave">Este cliente no ha registrado actividad.</p>}
        >
          {(lista) => (
            <ul className="lista-simple">
              {ordenarPorFechaDesc(lista, (a) => a.fecha_hora)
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
          <SeguimientoDe key={cliente.id} cliente={cliente} />
        ) : (
          <EstadoVacio
            titulo={clientes.length === 0 ? 'Todavía no hay clientes con perfil' : 'Elige un cliente'}
            descripcion={clientes.length === 0 ? undefined : 'Verás solo los registros de la persona que elijas.'}
          />
        ))}
    </div>
  );
}
