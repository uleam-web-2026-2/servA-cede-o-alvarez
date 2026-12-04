import { Link } from 'react-router';
import { rutaInicio, useSesion } from '../autenticacion/sesion-contexto';

export function NoEncontrado() {
  const { sesion } = useSesion();
  return (
    <main className="pagina-centrada">
      <h1>Esta página no existe</h1>
      <p className="texto-suave">Revisa la dirección o vuelve al inicio.</p>
      <Link className="boton boton--primario" to={sesion ? rutaInicio(sesion.rol) : '/login'}>
        <span>{sesion ? 'Volver al inicio' : 'Ir a iniciar sesión'}</span>
      </Link>
    </main>
  );
}
