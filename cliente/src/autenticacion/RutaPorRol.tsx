import { Outlet } from 'react-router';
import type { Rol } from '../api/tipos';
import { PermisoInsuficiente } from '../paginas/PermisoInsuficiente';
import { useSesion } from './sesion-contexto';

/**
 * Bloquea en la interfaz las pantallas del otro rol. Es solo comodidad:
 * quien decide de verdad es la API, que responde 403.
 */
export function RutaPorRol({ rol }: { rol: Rol }) {
  const { sesion } = useSesion();
  if (sesion?.rol !== rol) return <PermisoInsuficiente />;
  return <Outlet />;
}
