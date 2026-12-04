import { useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react';
import { leerToken } from '../api/autenticacion';
import { alRecibirNoAutorizado, usarToken } from '../api/cliente-http';
import { CLAVE_TOKEN, ContextoSesion, type Sesion, type ValorSesion } from './sesion-contexto';

const MOTIVO_401 = 'Tu sesión terminó. Inicia sesión de nuevo para continuar.';
const MOTIVO_VENCIDA = 'Tu sesión venció por seguridad. Inicia sesión de nuevo para continuar.';

function construirSesion(token: string): Sesion | null {
  const datos = leerToken(token);
  if (!datos || datos.vence.getTime() <= Date.now()) return null;
  return { ...datos, token };
}

function sesionGuardada(): Sesion | null {
  const token = sessionStorage.getItem(CLAVE_TOKEN);
  if (!token) return null;
  const sesion = construirSesion(token);
  if (!sesion) sessionStorage.removeItem(CLAVE_TOKEN);
  return sesion;
}

export function ProveedorSesion({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient();
  const [sesion, setSesion] = useState<Sesion | null>(() => {
    const guardada = sesionGuardada();
    usarToken(guardada?.token ?? null);
    return guardada;
  });
  const [motivoCierre, setMotivoCierre] = useState<string | null>(null);

  const cerrar = useCallback(
    (motivo?: string) => {
      sessionStorage.removeItem(CLAVE_TOKEN);
      usarToken(null);
      setSesion(null);
      setMotivoCierre(motivo ?? null);
      queryClient.clear();
    },
    [queryClient],
  );

  const iniciar = useCallback((token: string) => {
    const nueva = construirSesion(token);
    if (!nueva) return null;
    sessionStorage.setItem(CLAVE_TOKEN, token);
    usarToken(token);
    setSesion(nueva);
    setMotivoCierre(null);
    return nueva;
  }, []);

  // Cualquier 401 de la API cierra la sesión y la pantalla vuelve al login.
  useEffect(() => {
    alRecibirNoAutorizado(() => cerrar(MOTIVO_401));
    return () => alRecibirNoAutorizado(null);
  }, [cerrar]);

  // Al vencer el JWT se cierra la sesión explicando por qué.
  useEffect(() => {
    if (!sesion) return;
    const restante = Math.max(sesion.vence.getTime() - Date.now(), 0);
    const temporizador = window.setTimeout(() => cerrar(MOTIVO_VENCIDA), restante);
    return () => window.clearTimeout(temporizador);
  }, [sesion, cerrar]);

  const valor = useMemo<ValorSesion>(
    () => ({ sesion, motivoCierre, iniciar, cerrar }),
    [sesion, motivoCierre, iniciar, cerrar],
  );

  return <ContextoSesion.Provider value={valor}>{children}</ContextoSesion.Provider>;
}
