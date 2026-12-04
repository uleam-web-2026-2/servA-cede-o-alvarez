import { Navigate, Outlet, useLocation } from 'react-router';
import { useSesion } from './sesion-contexto';

/** Deja pasar solo con sesión; si no, lleva al login y recuerda a dónde iba. */
export function RutaProtegida() {
  const { sesion } = useSesion();
  const ubicacion = useLocation();
  if (!sesion) {
    return <Navigate to="/login" replace state={{ desde: ubicacion.pathname }} />;
  }
  return <Outlet />;
}
