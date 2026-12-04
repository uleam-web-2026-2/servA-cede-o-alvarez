import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { claves } from '../../api/claves';
import { ErrorApi } from '../../api/cliente-http';
import { listarComidas, listarDetallesComida } from '../../api/planes';
import { listarAlimentos } from '../../api/seguimiento';
import type { Comida } from '../../api/tipos';
import { ETIQUETA_MOMENTO, formatearNumero } from '../../utilidades/formato';
import { EstadoVacio } from '../ui/EstadoVacio';
import { MensajeError } from '../ui/MensajeError';
import { Skeleton } from '../ui/Skeleton';

function DetallesComida({ comidaId }: { comidaId: number }) {
  const detalles = useQuery({ queryKey: claves.detalles(comidaId), queryFn: () => listarDetallesComida(comidaId) });
  const alimentos = useQuery({ queryKey: claves.alimentos, queryFn: listarAlimentos, staleTime: 10 * 60_000 });

  if (detalles.isPending || alimentos.isPending) return <Skeleton lineas={2} texto="Cargando los alimentos de esta comida…" />;
  if (detalles.isError) return <MensajeError error={detalles.error} alReintentar={() => void detalles.refetch()} />;
  if (alimentos.isError) {
    return (
      <MensajeError
        error={alimentos.error}
        titulo="No pudimos cargar los nombres de los alimentos"
        alReintentar={() => void alimentos.refetch()}
        reintentando={alimentos.isFetching}
      />
    );
  }
  if (detalles.data.length === 0) return <p className="texto-suave">Esta comida todavía no tiene alimentos asignados.</p>;

  const nombres = new Map((alimentos.data ?? []).map((alimento) => [alimento.id, alimento.nombre]));
  return (
    <ul className="lista-alimentos">
      {detalles.data.map((detalle) => (
        <li key={detalle.id}>
          <span>{nombres.get(detalle.alimento_id) ?? 'Alimento sin nombre'}</span>
          <span className="lista-alimentos__cantidad">{formatearNumero(detalle.cantidad_g)} g</span>
        </li>
      ))}
    </ul>
  );
}

/** Los detalles se piden solo al abrir cada comida, para no hacer consultas que nadie mira. */
function FilaComida({ comida }: { comida: Comida }) {
  const [abierta, setAbierta] = useState(false);
  return (
    <details className="comida" onToggle={(evento) => setAbierta(evento.currentTarget.open)}>
      <summary className="comida__resumen">
        <span className="comida__momento">{ETIQUETA_MOMENTO[comida.momento] ?? comida.momento}</span>
        <span className="comida__nombre">{comida.nombre}</span>
      </summary>
      {abierta && <DetallesComida comidaId={comida.id} />}
    </details>
  );
}

export function ComidasDelPlan({ planId }: { planId: number }) {
  const comidas = useQuery({ queryKey: claves.comidas(planId), queryFn: () => listarComidas(planId) });

  if (comidas.isPending) return <Skeleton texto="Cargando las comidas del plan…" />;
  // La API responde 404 cuando el plan aún no está vinculado al modelo de comidas.
  const sinComidas = comidas.isError && comidas.error instanceof ErrorApi && comidas.error.estado === 404;
  if (comidas.isError && !sinComidas) {
    return <MensajeError error={comidas.error} alReintentar={() => void comidas.refetch()} />;
  }
  if (sinComidas || !comidas.data || comidas.data.length === 0) {
    return (
      <EstadoVacio
        titulo="Este plan todavía no tiene comidas programadas"
        descripcion="Cuando el nutricionista arme el menú, aparecerá aquí día por día."
      />
    );
  }

  const porDia = new Map<number, Comida[]>();
  for (const comida of comidas.data) {
    porDia.set(comida.dia_plan, [...(porDia.get(comida.dia_plan) ?? []), comida]);
  }

  return (
    <div className="comidas">
      {[...porDia.entries()]
        .sort(([a], [b]) => a - b)
        .map(([dia, lista]) => (
          <section key={dia} className="comidas__dia" aria-label={`Día ${dia}`}>
            <h3 className="comidas__titulo-dia">Día {dia}</h3>
            {lista.map((comida) => (
              <FilaComida key={comida.id} comida={comida} />
            ))}
          </section>
        ))}
    </div>
  );
}
