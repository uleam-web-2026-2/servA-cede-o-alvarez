import { Outlet } from 'react-router';
import { useSesionActiva } from '../../autenticacion/sesion-contexto';
import { ProveedorAvisos } from '../../websocket/ProveedorAvisos';
import { ErrorBoundary } from '../ui/ErrorBoundary';
import { BarraLateral } from './BarraLateral';
import { Encabezado } from './Encabezado';
import { NavegacionMovil } from './NavegacionMovil';

/** Estructura de las pantallas con sesión: barra lateral en escritorio, barra inferior en celular. */
export function DisposicionApp() {
  const sesion = useSesionActiva();
  return (
    <ProveedorAvisos>
      <a href="#contenido" className="saltar">
        Ir al contenido
      </a>
      <div className="disposicion">
        <BarraLateral rol={sesion.rol} />
        <div className="disposicion__principal">
          <Encabezado />
          <main id="contenido" className="contenido" tabIndex={-1}>
            <ErrorBoundary>
              <Outlet />
            </ErrorBoundary>
          </main>
        </div>
      </div>
      <NavegacionMovil rol={sesion.rol} />
    </ProveedorAvisos>
  );
}
