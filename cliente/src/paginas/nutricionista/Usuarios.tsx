import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router';
import { claves } from '../../api/claves';
import { listarUsuarios } from '../../api/seguimiento';
import type { Usuario } from '../../api/tipos';
import { NOMBRE_ROL } from '../../autenticacion/sesion-contexto';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { TablaResponsiva, type Columna } from '../../componentes/ui/TablaResponsiva';
import { CabeceraPagina } from '../Cabecera';

const columnas: Columna<Usuario>[] = [
  { clave: 'nombre', titulo: 'Nombre', celda: (u) => u.nombre },
  { clave: 'correo', titulo: 'Correo', celda: (u) => u.correo },
  { clave: 'rol', titulo: 'Rol', celda: (u) => NOMBRE_ROL[u.rol] ?? u.rol },
  {
    clave: 'accion',
    titulo: 'Seguimiento',
    celda: (u) =>
      u.rol === 'cliente' ? (
        <Link className="enlace" to={`/admin/seguimiento?usuario=${u.id}`}>
          Ver seguimiento de {u.nombre}
        </Link>
      ) : (
        <span className="texto-suave">No aplica</span>
      ),
  },
];

export function Usuarios() {
  const usuarios = useQuery({ queryKey: claves.usuarios, queryFn: listarUsuarios });
  return (
    <div className="pagina">
      <CabeceraPagina titulo="Usuarios" descripcion="Clientes y nutricionistas con perfil en la plataforma." />
      <BloqueConsulta
        consulta={usuarios}
        textoCarga="Cargando los usuarios…"
        vacio={<EstadoVacio titulo="Todavía no hay usuarios con perfil" />}
      >
        {(lista) => <TablaResponsiva descripcion="Usuarios" columnas={columnas} filas={lista} claveFila={(u) => u.id} />}
      </BloqueConsulta>
    </div>
  );
}
