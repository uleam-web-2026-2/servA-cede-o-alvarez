import { useQuery } from '@tanstack/react-query';
import { claves } from '../../api/claves';
import { obtenerSalud } from '../../api/seguimiento';
import type { Rol } from '../../api/tipos';
import { NOMBRE_ROL } from '../../autenticacion/sesion-contexto';
import { MensajeError } from '../ui/MensajeError';
import { Skeleton } from '../ui/Skeleton';
import { Tarjeta } from '../ui/Tarjeta';
import { esSinPerfil, useMiPerfil } from './useMiPerfil';

const SIN_PERFIL: Record<Rol, string> = {
  cliente:
    'Tu cuenta todavía no tiene un perfil de cliente. Pídele a tu nutricionista que lo cree: sin perfil no podrás solicitar planes ni registrar tu seguimiento.',
  nutricionista:
    'Tu cuenta todavía no tiene un perfil de nutricionista. Puedes revisar los planes, pero pide que registren tu perfil para que tus datos aparezcan en la plataforma.',
};

/** Disponibilidad del servicio en una sola línea, sin detalles técnicos. */
function EstadoServicio() {
  const salud = useQuery({ queryKey: claves.salud, queryFn: obtenerSalud, staleTime: 60_000 });
  if (salud.isPending) return null;
  const disponible = salud.isSuccess && salud.data?.estado === 'ok';
  return (
    <p className={`estado-servicio estado-servicio--${disponible ? 'ok' : 'falla'}`} role="status">
      <span className="estado-servicio__punto" aria-hidden="true" />
      {disponible ? 'Servicio disponible' : 'El servicio no responde en este momento'}
    </p>
  );
}

export function TarjetaPerfil({ rol }: { rol: Rol }) {
  const perfil = useMiPerfil();

  return (
    <Tarjeta titulo="Tu cuenta">
      {perfil.isPending && <Skeleton lineas={2} texto="Cargando tu perfil…" />}
      {perfil.isError &&
        (esSinPerfil(perfil.error) ? (
          <p className="aviso aviso--advertencia" role="status">
            {SIN_PERFIL[rol]}
          </p>
        ) : (
          <MensajeError error={perfil.error} titulo="No pudimos cargar tu perfil" alReintentar={() => void perfil.refetch()} reintentando={perfil.isFetching} />
        ))}
      {perfil.isSuccess && (
        <dl className="datos-perfil">
          <div>
            <dt>Nombre</dt>
            <dd>{perfil.data.nombre}</dd>
          </div>
          <div>
            <dt>Correo</dt>
            <dd>{perfil.data.correo}</dd>
          </div>
          <div>
            <dt>Rol</dt>
            <dd>{NOMBRE_ROL[perfil.data.rol] ?? perfil.data.rol}</dd>
          </div>
        </dl>
      )}
      <EstadoServicio />
    </Tarjeta>
  );
}
