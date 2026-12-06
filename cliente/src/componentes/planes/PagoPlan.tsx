import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { claves } from '../../api/claves';
import { ErrorApi, mensajeDeError } from '../../api/cliente-http';
import { pagarPlan, verPagoPlan } from '../../api/planes';
import type { MedioPago, NuevoPago, Pago } from '../../api/tipos';
import { formatearCentavos, formatearFechaHora } from '../../utilidades/formato';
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
      {(pago.medio ?? 'tarjeta') === 'tarjeta' && (
        <div>
          <dt>Cupón</dt>
          <dd>{pago.cupon || 'Sin cupón'}</dd>
        </div>
      )}
      {pago.estado === 'aprobado' && (
        <div>
          <dt>Monto cobrado</dt>
          <dd>{formatearCentavos(pago.monto_cobrado)}</dd>
        </div>
      )}
    </dl>
  );
}

/** Pago en efectivo en el local o con DeUna: no lleva tarjeta y lo confirma el nutricionista. */
function PagoPorConfirmar({ planId, medio }: { planId: number; medio: Exclude<MedioPago, 'tarjeta'> }) {
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const pagar = useMutation({
    mutationFn: () => pagarPlan(planId, { medio }),
    onSuccess: (resultado) => {
      queryClient.setQueryData(claves.pago(planId), resultado);
      mostrar({
        tipo: 'info',
        titulo: medio === 'deuna' ? 'Referencia lista para transferir' : 'Pago en efectivo registrado',
        detalle: 'Tu nutricionista lo confirmará. El plan se habilita cuando lo haga.',
      });
    },
  });
  return (
    <div className="formulario">
      {medio === 'deuna' ? (
        <p className="texto-suave">
          Te mostraremos una referencia. Transfiere desde tu celular con DeUna escribiendo esa referencia; tu nutricionista confirma el pago con
          el número de comprobante. Tienes 24 horas.
        </p>
      ) : (
        <p className="texto-suave">Paga en el local. Tu nutricionista confirma el pago al recibirlo; tienes 2 horas para hacerlo.</p>
      )}
      {pagar.isError && (
        <p className="aviso aviso--error" role="alert">
          {mensajeDeError(pagar.error)}
        </p>
      )}
      <Boton onClick={() => pagar.mutate()} cargando={pagar.isPending} textoCargando="Registrando el pago…">
        {medio === 'deuna' ? 'Pagar con DeUna' : 'Pagar en efectivo en el local'}
      </Boton>
    </div>
  );
}

const OPCIONES_MEDIO: { valor: MedioPago; etiqueta: string }[] = [
  { valor: 'tarjeta', etiqueta: 'Tarjeta' },
  { valor: 'efectivo', etiqueta: 'Efectivo en el local' },
  { valor: 'deuna', etiqueta: 'DeUna' },
];

function AnteriorNoValio({ anterior }: { anterior?: Pago }) {
  if (anterior?.estado === 'rechazado') {
    return (
      <p className="aviso aviso--error" role="alert">
        El pago fue rechazado{anterior.motivo ? `: ${anterior.motivo}` : ''}. Puedes intentarlo otra vez.
      </p>
    );
  }
  if (anterior?.estado === 'vencido') {
    return (
      <p className="aviso aviso--advertencia" role="status">
        Tu pago anterior venció sin confirmarse. Puedes pagar otra vez con el medio que prefieras.
      </p>
    );
  }
  return null;
}

function FormularioPago({ planId, anterior }: { planId: number; anterior?: Pago }) {
  const [medio, setMedio] = useState<MedioPago>('tarjeta');
  return (
    <Tarjeta titulo="Pago de prueba">
      <AnteriorNoValio anterior={anterior} />
      <fieldset className="pago__medios">
        <legend>Medio de pago</legend>
        {OPCIONES_MEDIO.map((opcion) => (
          <label key={opcion.valor} className="pago__medio">
            <input type="radio" name="medio" value={opcion.valor} checked={medio === opcion.valor} onChange={() => setMedio(opcion.valor)} />
            {opcion.etiqueta}
          </label>
        ))}
      </fieldset>
      {medio === 'tarjeta' ? (
        <FormularioTarjeta planId={planId} rechazado={anterior?.estado === 'rechazado' ? anterior : undefined} />
      ) : (
        <PagoPorConfirmar planId={planId} medio={medio} />
      )}
    </Tarjeta>
  );
}

function FormularioTarjeta({ planId, rechazado }: { planId: number; rechazado?: Pago }) {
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
    <>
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
    </>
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
  if (actual?.estado === 'pendiente' && actual.medio === 'deuna') {
    return (
      <Tarjeta titulo="Paga con DeUna">
        <p className="aviso aviso--info" role="status">
          Transfiere {formatearCentavos(actual.monto)} desde tu celular con DeUna y escribe esta referencia. Tu nutricionista confirmará el pago
          con el número de comprobante.
        </p>
        <p className="pago__referencia" aria-label="Referencia del pago">
          {actual.referencia}
        </p>
        {actual.vence_en && <p className="texto-suave">Si no se confirma antes del {formatearFechaHora(actual.vence_en)}, el pago se vence.</p>}
        <MontosPago pago={actual} />
      </Tarjeta>
    );
  }
  if (actual?.estado === 'pendiente' && actual.medio === 'efectivo') {
    return (
      <Tarjeta titulo="Paga en el local">
        <p className="aviso aviso--info" role="status">
          Paga {formatearCentavos(actual.monto)} en efectivo en el local. Tu nutricionista confirmará el pago al recibirlo.
        </p>
        {actual.vence_en && <p className="texto-suave">Si no se confirma antes del {formatearFechaHora(actual.vence_en)}, el pago se vence.</p>}
        <MontosPago pago={actual} />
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
  return <FormularioPago planId={planId} anterior={actual} />;
}
