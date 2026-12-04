import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { claves } from '../../api/claves';
import { ErrorApi, mensajeDeError } from '../../api/cliente-http';
import { pagarPlan, verPagoPlan } from '../../api/planes';
import type { NuevoPago, Pago } from '../../api/tipos';
import { formatearCentavos } from '../../utilidades/formato';
import { CUPON_BIENVENIDA, leerLlegada } from '../../utilidades/origen';
import { esquemaPago, type ValoresPago } from '../../validacion/esquemas';
import { Boton } from '../ui/Boton';
import { Campo } from '../ui/Campo';
import { MensajeError } from '../ui/MensajeError';
import { Skeleton } from '../ui/Skeleton';
import { Tarjeta } from '../ui/Tarjeta';
import { useToasts } from '../ui/toast-contexto';

/** Mientras el pago está pendiente se vuelve a consultar, por si el aviso en vivo no llega. */
const CONSULTA_PENDIENTE_MS = 5000;

function MontosPago({ pago }: { pago: Pago }) {
  return (
    <dl className="pago__montos">
      <div>
        <dt>Precio del plan</dt>
        <dd>{formatearCentavos(pago.monto)}</dd>
      </div>
      <div>
        <dt>Cupón</dt>
        <dd>{pago.cupon || 'Sin cupón'}</dd>
      </div>
      {pago.estado === 'aprobado' && (
        <div>
          <dt>Monto cobrado</dt>
          <dd>{formatearCentavos(pago.monto_cobrado)}</dd>
        </div>
      )}
    </dl>
  );
}

function FormularioPago({ planId, rechazado }: { planId: number; rechazado?: Pago }) {
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const { register, handleSubmit, formState } = useForm<ValoresPago>({
    resolver: zodResolver(esquemaPago),
    // Quien llegó por un enlace de campaña ya tiene el cupón escrito.
    defaultValues: { tarjeta: '', cupon: rechazado?.cupon ?? (leerLlegada() ? CUPON_BIENVENIDA : '') },
  });
  const pagar = useMutation({
    mutationFn: (valores: ValoresPago) => {
      const cuerpo: NuevoPago = { tarjeta: valores.tarjeta, ...(valores.cupon ? { cupon: valores.cupon } : {}) };
      return pagarPlan(planId, cuerpo);
    },
    onSuccess: (resultado) => {
      queryClient.setQueryData(claves.pago(planId), resultado);
      mostrar({ tipo: 'info', titulo: 'Pago enviado', detalle: 'Queda pendiente hasta que se procese el cobro.' });
    },
  });

  return (
    <Tarjeta titulo="Pago de prueba">
      {rechazado && (
        <p className="aviso aviso--error" role="alert">
          El pago fue rechazado{rechazado.motivo ? `: ${rechazado.motivo}` : ''}. Puedes intentarlo otra vez.
        </p>
      )}
      <p className="texto-suave">Es un pago simulado: no se cobra dinero. Usa solo una de estas tarjetas de prueba, nunca una real.</p>
      <ul className="pago__tarjetas">
        <li>4242 4242 4242 4242: el pago se aprueba.</li>
        <li>4000 0000 0000 0002: el pago se rechaza.</li>
      </ul>
      <form className="formulario" noValidate onSubmit={handleSubmit((valores) => pagar.mutate(valores))}>
        <Campo
          etiqueta="Tarjeta de prueba"
          inputMode="numeric"
          autoComplete="off"
          placeholder="4242 4242 4242 4242"
          error={formState.errors.tarjeta?.message}
          {...register('tarjeta')}
        />
        <Campo
          etiqueta="Cupón (opcional)"
          autoComplete="off"
          ayuda="Si tienes un cupón válido, el monto baja al procesar el pago."
          error={formState.errors.cupon?.message}
          {...register('cupon')}
        />
        {pagar.isError && (
          <p className="aviso aviso--error" role="alert">
            {mensajeDeError(pagar.error)}
          </p>
        )}
        <Boton type="submit" cargando={pagar.isPending} textoCargando="Enviando pago…">
          Pagar de prueba
        </Boton>
      </form>
    </Tarjeta>
  );
}

/**
 * Pago del plan para su dueño. Muestra el estado en texto (pendiente, aprobado
 * o rechazado). Los avisos del WebSocket refrescan la consulta; si la conexión
 * se cortó, el estado pendiente se vuelve a consultar cada pocos segundos.
 */
export function PagoPlan({ planId, planPagado = false }: { planId: number; planPagado?: boolean }) {
  const pago = useQuery({
    queryKey: claves.pago(planId),
    queryFn: () => verPagoPlan(planId),
    retry: false,
    refetchInterval: (consulta) => (consulta.state.data?.estado === 'pendiente' ? CONSULTA_PENDIENTE_MS : false),
  });

  if (pago.isPending) {
    return (
      <Tarjeta titulo="Pago de prueba">
        <Skeleton lineas={2} texto="Consultando el pago…" />
      </Tarjeta>
    );
  }
  const sinPago = pago.isError && pago.error instanceof ErrorApi && pago.error.estado === 404;
  if (pago.isError && !sinPago) {
    return (
      <Tarjeta titulo="Pago de prueba">
        <MensajeError error={pago.error} titulo="No pudimos consultar el pago" alReintentar={() => void pago.refetch()} reintentando={pago.isFetching} />
      </Tarjeta>
    );
  }

  const actual = sinPago ? undefined : pago.data;
  if (actual?.estado === 'aprobado' || (planPagado && !actual)) {
    return (
      <Tarjeta titulo="Pago aprobado">
        <p className="aviso aviso--exito" role="status">
          El pago fue aprobado y tu plan quedó habilitado.
        </p>
        {actual && <MontosPago pago={actual} />}
      </Tarjeta>
    );
  }
  if (actual?.estado === 'pendiente') {
    return (
      <Tarjeta titulo="Pago pendiente">
        <p className="aviso aviso--info" role="status">
          Tu pago está pendiente: se está procesando el cobro. Esta pantalla se actualiza sola cuando termine.
        </p>
        <MontosPago pago={actual} />
      </Tarjeta>
    );
  }
  return <FormularioPago planId={planId} rechazado={actual?.estado === 'rechazado' ? actual : undefined} />;
}
