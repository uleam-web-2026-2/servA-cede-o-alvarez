import { ShieldAlert } from 'lucide-react';
import { Link } from 'react-router';
import { rutaInicio, useSesion } from '../autenticacion/sesion-contexto';

export function PermisoInsuficiente() {
  const { sesion } = useSesion();
  return (
    <section className="pagina-centrada" aria-labelledby="titulo-permiso">
      <ShieldAlert aria-hidden="true" size={36} className="pagina-centrada__icono" />
      <h1 id="titulo-permiso">No tienes permiso para ver esta pantalla</h1>
      <p className="texto-suave">Esta sección es de otro tipo de cuenta. Vuelve a tu inicio para seguir.</p>
      {sesion && (
        <Link className="boton boton--primario" to={rutaInicio(sesion.rol)}>
          <span>Volver a mi inicio</span>
        </Link>
      )}
    </section>
  );
}
