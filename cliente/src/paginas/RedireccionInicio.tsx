import { Navigate } from 'react-router';
import { rutaInicio, useSesion } from '../autenticacion/sesion-contexto';

export function RedireccionInicio() {
  const { sesion } = useSesion();
  return <Navigate to={sesion ? rutaInicio(sesion.rol) : '/login'} replace />;
}
