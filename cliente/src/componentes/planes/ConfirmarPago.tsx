import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { claves } from '../../api/claves';
import { ErrorApi, mensajeDeError } from '../../api/cliente-http';
import { confirmarPagoPlan, verPagoPlan } from '../../api/planes';
import { ETIQUETA_MEDIO, formatearCentavos, formatearFechaHora } from '../../utilidades/formato';
import { Boton } from '../ui/Boton';
import { Campo } from '../ui/Campo';
import { useToasts } from '../ui/toast-contexto';

/**
 * Para el nutricionista, con el plan activo: si el cliente eligió pagar en
 * efectivo o con DeUna, aquí se confirma. El efectivo no lleva comprobante;
 * DeUna se confirma con el número de comprobante de la transferencia.
 */
export function ConfirmarPago({ planId, alConfirmar }: { planId: number; alConfirmar: () => void }) {
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const [comprobante, setComprobante] = useState('');
  const pago = useQuery({ queryKey: claves.pago(planId), queryFn: () => verPagoPlan(planId), retry: false });
  const confirmar = useMutation({
    mutationFn: (medio: string) => confirmarPagoPlan(planId, medio === 'deuna' ? comprobante.trim() : undefined),
    onSuccess: (resultado) => {
      queryClient.setQueryData(claves.pago(planId), resultado);
      mostrar({ tipo: 'exito', titulo: 'Pago confirmado', detalle: 'El plan pasó a «Pagada» y el cliente recibió el aviso.' });
      alConfirmar();
    },
    onError: () => void pago.refetch(),
  });

  const sinPago = pago.isError && pago.error instanceof ErrorApi && pago.error.estado === 404;
  const actual = pago.data;
  const porConfirmar = actual?.estado === 'pendiente' && (actual.medio === 'efectivo' || actual.medio === 'deuna');

  if (pago.isPending || sinPago || !porConfirmar) {
    return (
      <p className="texto-suave">
        Esperando el pago del cliente. Si paga en efectivo o con DeUna, aquí podrás confirmarlo; con tarjeta, el plan pasará solo a «Pagada».
      </p>
    );
  }

  return (
    <div className="confirmar-pago">
      <p className="aviso aviso--info" role="status">
        El cliente eligió {ETIQUETA_MEDIO[actual.medio ?? 'tarjeta']} por {formatearCentavos(actual.monto)}.
        {actual.medio === 'deuna' && actual.referencia ? ` Referencia: ${actual.referencia}.` : ''}
        {actual.vence_en ? ` Se vence el ${formatearFechaHora(actual.vence_en)}.` : ''}
      </p>
      {actual.medio === 'deuna' && (
        <Campo
          etiqueta="Número de comprobante"
          autoComplete="off"
          ayuda="El número que aparece en el comprobante de la transferencia DeUna."
          value={comprobante}
          onChange={(evento) => setComprobante(evento.target.value)}
        />
      )}
      {confirmar.isError && (
        <p className="aviso aviso--error" role="alert">
          {mensajeDeError(confirmar.error)}
        </p>
      )}
      <Boton onClick={() => confirmar.mutate(actual.medio ?? '')} cargando={confirmar.isPending} textoCargando="Confirmando…">
        {actual.medio === 'deuna' ? 'Confirmar transferencia DeUna' : 'Confirmar pago en efectivo'}
      </Boton>
    </div>
  );
}
