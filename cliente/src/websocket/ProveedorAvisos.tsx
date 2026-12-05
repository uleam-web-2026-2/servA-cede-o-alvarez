import { useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react';
import { claves } from '../api/claves';
import { URL_API } from '../api/cliente-http';
import type { Aviso } from '../api/tipos';
import { useSesion } from '../autenticacion/sesion-contexto';
import { useToasts } from '../componentes/ui/toast-contexto';
import { ETIQUETA_ESTADO } from '../utilidades/formato';
import {
  ContextoAvisos,
  interpretarAviso,
  type AvisoRecibido,
  type EstadoConexion,
  type ValorAvisos,
} from './avisos-contexto';

const MAX_REINTENTOS = 5;
const ESPERA_MAXIMA_MS = 16_000;
/** Solo una conexión que se mantiene abierta este tiempo vuelve a dar cinco reintentos. */
const CONEXION_ESTABLE_MS = 30_000;

function urlAvisos(token: string): string {
  const base = (import.meta.env.VITE_WS_URL ?? URL_API.replace(/^http/, 'ws')).replace(/\/$/, '');
  return `${base}/ws?token=${encodeURIComponent(token)}`;
}

/**
 * Una sola conexión por sesión. Se cierra al cerrar sesión o al desmontar,
 * reintenta con espera progresiva limitada y no reintenta con el token vencido.
 */
export function ProveedorAvisos({ children }: { children: ReactNode }) {
  const { sesion } = useSesion();
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const [estado, setEstado] = useState<EstadoConexion>('conectando');
  const [recientes, setRecientes] = useState<AvisoRecibido[]>([]);

  const recibir = useCallback(
    (aviso: Aviso) => {
      setRecientes((anteriores) => [{ ...aviso, recibido: new Date() }, ...anteriores].slice(0, 10));
      // Todo aviso refresca las listas de planes, el detalle y el pago del plan;
      // estado_cambiado refresca además su menú.
      void queryClient.invalidateQueries({ queryKey: claves.todosLosPlanes });
      void queryClient.invalidateQueries({ queryKey: claves.planesAlimenticios });
      void queryClient.invalidateQueries({ queryKey: ['reporte'] });
      void queryClient.invalidateQueries({ queryKey: claves.plan(aviso.id) });
      void queryClient.invalidateQueries({ queryKey: claves.pago(aviso.id) });

      if (aviso.tipo === 'estado_cambiado') {
        void queryClient.invalidateQueries({ queryKey: claves.comidas(aviso.id) });
        mostrar({
          tipo: 'info',
          titulo: aviso.estado
            ? `Tu plan ${aviso.id} pasó a «${ETIQUETA_ESTADO[aviso.estado]}»`
            : `Tu plan ${aviso.id} cambió de estado`,
        });
      } else if (aviso.tipo === 'plan_nuevo') {
        mostrar({ tipo: 'info', titulo: `Llegó una nueva solicitud: plan ${aviso.id}` });
      } else if (aviso.tipo === 'pago_aprobado') {
        mostrar({ tipo: 'exito', titulo: `El pago del plan ${aviso.id} fue aprobado` });
      } else if (aviso.tipo === 'pago_rechazado') {
        mostrar({ tipo: 'error', titulo: `El pago del plan ${aviso.id} fue rechazado` });
      }
    },
    [queryClient, mostrar],
  );

  useEffect(() => {
    if (!sesion) return;
    let socket: WebSocket | null = null;
    let intentos = 0;
    let temporizador: number | undefined;
    let estable: number | undefined;
    let terminado = false;

    const conectar = () => {
      if (terminado) return;
      if (sesion.vence.getTime() <= Date.now()) {
        setEstado('desconectado');
        return;
      }
      setEstado(intentos === 0 ? 'conectando' : 'reintentando');
      socket = new WebSocket(urlAvisos(sesion.token));
      socket.onopen = () => {
        setEstado('conectado');
        // Si el servidor acepta y corta enseguida, los intentos siguen contando:
        // así no hay reconexiones infinitas.
        estable = window.setTimeout(() => {
          intentos = 0;
        }, CONEXION_ESTABLE_MS);
      };
      socket.onmessage = (evento: MessageEvent) => {
        const aviso = interpretarAviso(evento.data);
        if (aviso) recibir(aviso);
      };
      socket.onclose = () => {
        window.clearTimeout(estable);
        socket = null;
        if (terminado) return;
        if (intentos >= MAX_REINTENTOS) {
          setEstado('desconectado');
          return;
        }
        const espera = Math.min(1000 * 2 ** intentos, ESPERA_MAXIMA_MS);
        intentos += 1;
        setEstado('reintentando');
        temporizador = window.setTimeout(conectar, espera);
      };
    };

    conectar();
    return () => {
      terminado = true;
      window.clearTimeout(temporizador);
      window.clearTimeout(estable);
      socket?.close(1000, 'sesion_cerrada');
    };
  }, [sesion, recibir]);

  const valor = useMemo<ValorAvisos>(() => ({ estado, recientes }), [estado, recientes]);
  return <ContextoAvisos.Provider value={valor}>{children}</ContextoAvisos.Provider>;
}
