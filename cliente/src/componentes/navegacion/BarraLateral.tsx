import { NavLink } from 'react-router';
import type { Rol } from '../../api/tipos';
import { NAVEGACION } from './elementos';
import { Marca } from './Marca';

/** Navegación principal en escritorio. */
export function BarraLateral({ rol }: { rol: Rol }) {
  return (
    <aside className="barra-lateral">
      <div className="barra-lateral__marca">
        <Marca />
      </div>
      <nav aria-label="Principal">
        <ul className="barra-lateral__lista">
          {NAVEGACION[rol].map(({ ruta, texto, icono: Icono, exacta }) => (
            <li key={ruta}>
              <NavLink to={ruta} end={exacta} className="barra-lateral__enlace">
                <Icono aria-hidden="true" size={20} />
                <span>{texto}</span>
              </NavLink>
            </li>
          ))}
        </ul>
      </nav>
    </aside>
  );
}
