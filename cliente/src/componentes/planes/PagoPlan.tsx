import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { claves } from '../../api/claves';
import { ErrorApi, mensajeDeError } from '../../api/cliente-http';
import { pagarPlan, verPagoPlan } from '../../api/planes';
import type { NuevoPago } from '../../api/tipos';
import { useAvisos } from '../../websocket/useAvisos';
import { esquemaPago, type ValoresPago } from '../../validacion/esquemas';
import { Boton } from '../ui/Boton';
import { Campo } from '../ui/Campo';
import { MensajeError } from '../ui/MensajeError';
import { Skeleton } from '../ui/Skeleton';
import { Tarjeta } from '../ui/Tarjeta';
import { useToasts } from '../ui/toast-contexto';

export function PagoPlan({ planId }: { planId: number }) {
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const { recientes } = useAvisos();
  const pago = useQuery({
    queryKey: claves.pago(planId),
    queryFn: () => verPagoPlan(planId),
    retry: false,
  });
  const avisoPago = recientes.find((aviso) => aviso.id === planId && (aviso.tipo === 'pago_aprobado' || aviso.tipo === 'pago_rechazado'));
  const formulario = useForm<ValoresPago>({ resolver: zodResolver(esquemaPago), defaultValues: { tarjeta: '', cupon: '' } });
  const pagar = useMutation({
    mutationFn: (valores: ValoresPago) => {
      const cuerpo: NuevoPago = { tarjeta: valores.tarjeta, ...(valores.cupon ? { cupon: valores.cupon } : {}) };
      return pagarPlan(planId, cuerpo);
    },
    onSuccess: (resultado) => {
      queryClient.setQueryData(claves.pago(planId), resultado);
      mostrar({ tipo: 'info', titulo: 'Pago enviado', detalle: 'El cobro se está procesando.' });
    },
  });

  if (pago.isPending) return <Tarjeta titulo="Pago de prueba"><Skeleton lineas={2} texto="Consultando el pago…" /></Tarjeta>;
  if (pago.isError && !(pago.error instanceof ErrorApi && pago.error.estado === 404)) {
    return <Tarjeta titulo="Pago de prueba"><MensajeError error={pago.error} alReintentar={() => void pago.refetch()} /></Tarjeta>;
  }

  const actual = pago.data;
  if (actual?.estado === 'aprobado' || avisoPago?.tipo === 'pago_aprobado') {
    return <Tarjeta titulo="Pago aprobado"><p className="aviso aviso--exito">El pago fue aprobado. Monto cobrado: {((actual?.monto_cobrado ?? 0) / 100).toFixed(2)}.</p></Tarjeta>;
  }
  if (actual?.estado === 'pendiente') {
    return <Tarjeta titulo="Pago pendiente"><p className="aviso aviso--info">Tu pago está pendiente. Te avisaremos cuando termine.</p></Tarjeta>;
  }
  return (
    <Tarjeta titulo="Pago de prueba">
      {(actual?.estado === 'rechazado' || avisoPago?.tipo === 'pago_rechazado') && <p className="aviso aviso--error">{actual?.motivo || 'El pago fue rechazado. Puedes volver a intentarlo.'}</p>}
      <p className="texto-suave">Usa solo una tarjeta de prueba. No introduzcas una tarjeta real.</p>
      <p className="texto-suave">Aprobada: 4242 4242 4242 4242 · Rechazada: 4000 0000 0000 0002</p>
      <form className="formulario" noValidate onSubmit={formulario.handleSubmit((valores) => pagar.mutate(valores))}>
        <Campo etiqueta="Tarjeta de prueba" inputMode="numeric" autoComplete="off" error={formulario.formState.errors.tarjeta?.message} {...formulario.register('tarjeta')} />
        <Campo etiqueta="Cupón (opcional)" placeholder="BIENVENIDA10" error={formulario.formState.errors.cupon?.message} {...formulario.register('cupon')} />
        {pagar.isError && <p className="aviso aviso--error" role="alert">{mensajeDeError(pagar.error)}</p>}
        <Boton type="submit" cargando={pagar.isPending} textoCargando="Enviando pago…">Pagar de prueba</Boton>
      </form>
    </Tarjeta>
  );
}
