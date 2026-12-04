import { LogOut } from 'lucide-react';
import { NOMBRE_ROL, useSesion, useSesionActiva } from '../../autenticacion/sesion-contexto';
import { useAvisos } from '../../websocket/useAvisos';
import type { EstadoConexion } from '../../websocket/avisos-contexto';
import { useMiPerfil } from '../cuenta/useMiPerfil';
import { Marca } from './Marca';

const TEXTO_CONEXION: Record<EstadoConexion, string> = {
  conectando: 'Conectando avisos…',
  conectado: 'Avisos en vivo',
  reintentando: 'Reconectando avisos…',
  desconectado: 'Avisos sin conexión',
};

export function Encabezado() {
  const sesion = useSesionActiva();
  const { cerrar } = useSesion();
  const { estado } = useAvisos();
  // El nombre real del perfil, si lo hay; si no, el de la cuenta. No decide permisos.
  const perfil = useMiPerfil();

  return (
    <header className="encabezado">
      <div className="encabezado__marca-movil">
        <Marca />
      </div>
      <p className={`conexion conexion--${estado}`} role="status">
        <span className="conexion__punto" aria-hidden="true" />
        {TEXTO_CONEXION[estado]}
      </p>
      <div className="encabezado__usuario">
        <p className="encabezado__nombre">
          {perfil.data?.nombre ?? sesion.nombre}
          <span className="encabezado__rol">{NOMBRE_ROL[sesion.rol]}</span>
        </p>
        <button type="button" className="boton boton--fantasma" onClick={() => cerrar()}>
          <LogOut aria-hidden="true" size={18} />
          <span>Cerrar sesión</span>
        </button>
      </div>
    </header>
  );
}
