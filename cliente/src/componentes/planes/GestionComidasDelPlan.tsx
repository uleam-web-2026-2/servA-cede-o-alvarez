import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { ChevronDown, Pencil, Plus, Trash2 } from 'lucide-react';
import { useId, useState } from 'react';
import { claves } from '../../api/claves';
import { mensajeDeError } from '../../api/cliente-http';
import {
  actualizarComida,
  actualizarDetalleComida,
  borrarComida,
  borrarDetalleComida,
  crearComida,
  crearDetalleComida,
  listarComidas,
  listarDetallesComida,
} from '../../api/planes';
import type { Alimento, Comida, DetalleComida, NuevaComida, NuevoDetalleComida } from '../../api/tipos';
import { ETIQUETA_MOMENTO, formatearNumero } from '../../utilidades/formato';
import { nombreAlimento, useCatalogoAlimentos } from '../seguimiento/useCatalogoAlimentos';
import { BloqueConsulta } from '../ui/BloqueConsulta';
import { Boton } from '../ui/Boton';
import { EstadoVacio } from '../ui/EstadoVacio';
import { MensajeError } from '../ui/MensajeError';
import { ModalConfirmacion } from '../ui/ModalConfirmacion';
import { Skeleton } from '../ui/Skeleton';
import { useToasts } from '../ui/toast-contexto';
import { FormularioComida } from './FormularioComida';
import { FormularioDetalle } from './FormularioDetalle';

const ORDEN_MOMENTO: Record<string, number> = { desayuno: 0, media_manana: 1, almuerzo: 2, media_tarde: 3, cena: 4 };

function useRefrescarDetalles(comidaId: number) {
  const queryClient = useQueryClient();
  return () => void queryClient.invalidateQueries({ queryKey: claves.detalles(comidaId) });
}

/** Una fila de alimento: se ve, se edita en su lugar o se quita con confirmación. */
function FilaDetalle({ detalle, comida, nombres, disponibles }: {
  detalle: DetalleComida;
  comida: Comida;
  nombres: Map<number, string>;
  disponibles: Alimento[];
}) {
  const refrescar = useRefrescarDetalles(comida.id);
  const { mostrar } = useToasts();
  const [editando, setEditando] = useState(false);
  const [confirmando, setConfirmando] = useState(false);
  const nombre = nombreAlimento(nombres, detalle.alimento_id);

  const guardar = useMutation({
    mutationFn: (valores: NuevoDetalleComida) => actualizarDetalleComida(detalle.id, valores),
    onSuccess: () => {
      refrescar();
      setEditando(false);
      mostrar({ tipo: 'exito', titulo: 'Alimento actualizado' });
    },
  });
  const quitar = useMutation({
    mutationFn: () => borrarDetalleComida(detalle.id),
    onSuccess: () => {
      setConfirmando(false);
      refrescar();
      mostrar({ tipo: 'exito', titulo: `${nombre} se quitó de «${comida.nombre}»` });
    },
  });

  if (editando) {
    return (
      <li className="detalle-editable detalle-editable--editando">
        <FormularioDetalle
          alimentos={disponibles}
          inicial={{ alimento_id: detalle.alimento_id, cantidad_g: detalle.cantidad_g }}
          textoEnviar="Guardar alimento"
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
    <li className="detalle-editable">
      <span className="detalle-editable__nombre">{nombre}</span>
      <span className="lista-alimentos__cantidad">{formatearNumero(detalle.cantidad_g)} g</span>
      <span className="acciones-fila">
        <Boton variante="fantasma" icono={<Pencil aria-hidden="true" size={16} />} aria-label={`Editar ${nombre}`} onClick={() => setEditando(true)}>
          Editar
        </Boton>
        <Boton variante="fantasma" icono={<Trash2 aria-hidden="true" size={16} />} aria-label={`Quitar ${nombre}`} onClick={() => setConfirmando(true)}>
          Quitar
        </Boton>
      </span>
      {quitar.isError && (
        <p className="aviso aviso--error detalle-editable__error" role="alert">
          {mensajeDeError(quitar.error)}
        </p>
      )}
      <ModalConfirmacion
        abierto={confirmando}
        titulo="¿Quitar este alimento?"
        descripcion={`Se quitará ${nombre} (${formatearNumero(detalle.cantidad_g)} g) de «${comida.nombre}».`}
        textoConfirmar="Quitar alimento"
        peligro
        procesando={quitar.isPending}
        alConfirmar={() => quitar.mutate()}
        alCancelar={() => setConfirmando(false)}
      />
    </li>
  );
}

/** Alimentos de una comida con su editor. Sin catálogo no se puede elegir ni nombrar alimentos: se dice y se ofrece reintentar. */
function AlimentosDeComida({ comida }: { comida: Comida }) {
  const detalles = useQuery({ queryKey: claves.detalles(comida.id), queryFn: () => listarDetallesComida(comida.id) });
  const catalogo = useCatalogoAlimentos();
  const refrescar = useRefrescarDetalles(comida.id);
  const { mostrar } = useToasts();
  const [version, setVersion] = useState(0);

  const agregar = useMutation({
    mutationFn: (valores: NuevoDetalleComida) => crearDetalleComida(comida.id, valores),
    onSuccess: () => {
      refrescar();
      setVersion((v) => v + 1);
      mostrar({ tipo: 'exito', titulo: `Alimento agregado a «${comida.nombre}»` });
    },
  });

  if (catalogo.isError) {
    return (
      <MensajeError
        error={catalogo.error}
        titulo="No pudimos cargar el catálogo de alimentos"
        alReintentar={() => void catalogo.refetch()}
        reintentando={catalogo.isFetching}
      />
    );
  }
  if (catalogo.isPending) return <Skeleton lineas={2} texto="Cargando el catálogo de alimentos…" />;

  const nombres = new Map(catalogo.data.map((alimento) => [alimento.id, alimento.nombre]));

  return (
    <div className="alimentos-comida">
      <BloqueConsulta
        consulta={detalles}
        textoCarga="Cargando los alimentos de esta comida…"
        tituloError="No pudimos cargar los alimentos de esta comida"
        vacio={<p className="texto-suave">Esta comida todavía no tiene alimentos.</p>}
      >
        {(lista) => (
          <ul className="lista-alimentos" aria-label={`Alimentos de ${comida.nombre}`}>
            {lista.map((detalle) => {
              // Al editar se puede conservar el mismo alimento o cambiarlo por uno que no esté en la comida.
              const usados = new Set(lista.filter((d) => d.id !== detalle.id).map((d) => d.alimento_id));
              return (
                <FilaDetalle
                  key={detalle.id}
                  detalle={detalle}
                  comida={comida}
                  nombres={nombres}
                  disponibles={catalogo.data.filter((alimento) => !usados.has(alimento.id))}
                />
              );
            })}
          </ul>
        )}
      </BloqueConsulta>

      {detalles.isSuccess &&
        (() => {
          const usados = new Set(detalles.data.map((d) => d.alimento_id));
          const disponibles = catalogo.data.filter((alimento) => !usados.has(alimento.id));
          if (catalogo.data.length === 0) {
            return <p className="aviso aviso--advertencia">El catálogo de alimentos está vacío: no hay alimentos para agregar.</p>;
          }
          if (disponibles.length === 0) {
            return <p className="texto-suave">Ya están todos los alimentos del catálogo en esta comida.</p>;
          }
          return (
            <div className="alimentos-comida__agregar">
              <h4 className="subtitulo">Agregar un alimento</h4>
              <FormularioDetalle
                key={version}
                alimentos={disponibles}
                textoEnviar="Agregar alimento"
                textoEnviando="Agregando…"
                procesando={agregar.isPending}
                error={agregar.isError ? mensajeDeError(agregar.error) : undefined}
                alEnviar={(valores) => agregar.mutate(valores)}
              />
            </div>
          );
        })()}
    </div>
  );
}

function TarjetaComida({ comida, planId }: { comida: Comida; planId: number }) {
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const idAlimentos = useId();
  const [editando, setEditando] = useState(false);
  const [abierta, setAbierta] = useState(false);
  const [confirmando, setConfirmando] = useState(false);
  const etiquetaMomento = ETIQUETA_MOMENTO[comida.momento] ?? comida.momento;

  const guardar = useMutation({
    mutationFn: (valores: NuevaComida) => actualizarComida(comida.id, valores),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: claves.comidas(planId) });
      setEditando(false);
      mostrar({ tipo: 'exito', titulo: 'Comida actualizada' });
    },
  });
  const eliminar = useMutation({
    mutationFn: () => borrarComida(comida.id),
    onSuccess: () => {
      setConfirmando(false);
      queryClient.removeQueries({ queryKey: claves.detalles(comida.id) });
      void queryClient.invalidateQueries({ queryKey: claves.comidas(planId) });
      mostrar({ tipo: 'exito', titulo: `Se eliminó «${comida.nombre}»` });
    },
  });

  return (
    <article className="comida-editable" aria-label={`${etiquetaMomento}: ${comida.nombre}`}>
      {editando ? (
        <FormularioComida
          inicial={{ dia_plan: comida.dia_plan, momento: comida.momento, nombre: comida.nombre }}
          textoEnviar="Guardar comida"
          textoEnviando="Guardando…"
          procesando={guardar.isPending}
          error={guardar.isError ? mensajeDeError(guardar.error) : undefined}
          alEnviar={(valores) => guardar.mutate(valores)}
          alCancelar={() => setEditando(false)}
        />
      ) : (
        <div className="comida-editable__cabecera">
          <div className="comida-editable__datos">
            <span className="comida__momento">{etiquetaMomento}</span>
            <span className="comida__nombre">{comida.nombre}</span>
          </div>
          <span className="acciones-fila">
            <Boton
              variante="fantasma"
              icono={<ChevronDown aria-hidden="true" size={16} className={abierta ? 'girado' : undefined} />}
              aria-expanded={abierta}
              aria-controls={idAlimentos}
              onClick={() => setAbierta((valor) => !valor)}
            >
              {abierta ? 'Ocultar alimentos' : 'Ver alimentos'}
            </Boton>
            <Boton variante="fantasma" icono={<Pencil aria-hidden="true" size={16} />} aria-label={`Editar ${comida.nombre}`} onClick={() => setEditando(true)}>
              Editar
            </Boton>
            <Boton variante="fantasma" icono={<Trash2 aria-hidden="true" size={16} />} aria-label={`Eliminar ${comida.nombre}`} onClick={() => setConfirmando(true)}>
              Eliminar
            </Boton>
          </span>
        </div>
      )}
      {eliminar.isError && (
        <p className="aviso aviso--error" role="alert">
          {mensajeDeError(eliminar.error)}
        </p>
      )}
      <div id={idAlimentos} hidden={!abierta}>
        {abierta && <AlimentosDeComida comida={comida} />}
      </div>
      <ModalConfirmacion
        abierto={confirmando}
        titulo="¿Eliminar esta comida?"
        descripcion={`Se eliminará «${comida.nombre}» del día ${comida.dia_plan} junto con sus alimentos. No se puede deshacer.`}
        textoConfirmar="Eliminar comida"
        peligro
        procesando={eliminar.isPending}
        alConfirmar={() => eliminar.mutate()}
        alCancelar={() => setConfirmando(false)}
      />
    </article>
  );
}

/** Editor del menú de un plan para el nutricionista: comidas por día y los alimentos de cada una. */
export function GestionComidasDelPlan({ planId }: { planId: number }) {
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const comidas = useQuery({ queryKey: claves.comidas(planId), queryFn: () => listarComidas(planId) });
  const [agregando, setAgregando] = useState(false);

  const crear = useMutation({
    mutationFn: (valores: NuevaComida) => crearComida(planId, valores),
    onSuccess: (comida) => {
      void queryClient.invalidateQueries({ queryKey: claves.comidas(planId) });
      setAgregando(false);
      mostrar({ tipo: 'exito', titulo: `Comida agregada al día ${comida.dia_plan}` });
    },
  });

  const ultimoDia = comidas.data?.reduce((mayor, comida) => Math.max(mayor, comida.dia_plan), 1) ?? 1;

  return (
    <div className="gestion-comidas">
      {agregando ? (
        <div className="gestion-comidas__nueva">
          <h3 className="subtitulo">Nueva comida</h3>
          <FormularioComida
            inicial={{ dia_plan: ultimoDia }}
            textoEnviar="Agregar comida"
            textoEnviando="Agregando…"
            procesando={crear.isPending}
            error={crear.isError ? mensajeDeError(crear.error) : undefined}
            alEnviar={(valores) => crear.mutate(valores)}
            alCancelar={() => setAgregando(false)}
          />
        </div>
      ) : (
        <Boton icono={<Plus aria-hidden="true" size={18} />} onClick={() => setAgregando(true)} className="gestion-comidas__boton">
          Agregar comida
        </Boton>
      )}

      <BloqueConsulta
        consulta={comidas}
        textoCarga="Cargando las comidas del plan…"
        tituloError="No pudimos cargar las comidas del plan"
        vacio={
          <EstadoVacio titulo="Este plan todavía no tiene comidas" descripcion="Agrega la primera comida y luego sus alimentos con la cantidad en gramos." />
        }
      >
        {(lista) => {
          const porDia = new Map<number, Comida[]>();
          for (const comida of lista) porDia.set(comida.dia_plan, [...(porDia.get(comida.dia_plan) ?? []), comida]);
          return (
            <div className="comidas">
              {[...porDia.entries()]
                .sort(([a], [b]) => a - b)
                .map(([dia, delDia]) => (
                  <section key={dia} className="comidas__dia" aria-labelledby={`dia-${planId}-${dia}`}>
                    <h3 id={`dia-${planId}-${dia}`} className="comidas__titulo-dia">
                      Día {dia}
                    </h3>
                    {[...delDia]
                      .sort((a, b) => (ORDEN_MOMENTO[a.momento] ?? 9) - (ORDEN_MOMENTO[b.momento] ?? 9) || a.id - b.id)
                      .map((comida) => (
                        <TarjetaComida key={comida.id} comida={comida} planId={planId} />
                      ))}
                  </section>
                ))}
            </div>
          );
        }}
      </BloqueConsulta>
    </div>
  );
}
