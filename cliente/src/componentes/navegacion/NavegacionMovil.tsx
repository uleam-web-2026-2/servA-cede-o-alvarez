import { NavLink } from 'react-router';
import type { Rol } from '../../api/tipos';
import { NAVEGACION } from './elementos';

/** Barra inferior en celulares: objetivos táctiles de al menos 44 px. */
export function NavegacionMovil({ rol }: { rol: Rol }) {
  return (
    <nav className="nav-movil" aria-label="Principal">
      <ul className="nav-movil__lista">
        {NAVEGACION[rol].map(({ ruta, texto, corto, icono: Icono, exacta }) => (
          <li key={ruta}>
            <NavLink to={ruta} end={exacta} className="nav-movil__enlace" aria-label={texto}>
              <Icono aria-hidden="true" size={22} />
              <span aria-hidden="true">{corto}</span>
            </NavLink>
          </li>
        ))}
      </ul>
    </nav>
  );
}
