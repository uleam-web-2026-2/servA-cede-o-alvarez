import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router';
import { claves } from '../../api/claves';
import { listarFichasClientes } from '../../api/planes';
import { listarUsuarios } from '../../api/seguimiento';
import type { FichaCliente, Usuario } from '../../api/tipos';
import { NOMBRE_ROL } from '../../autenticacion/sesion-contexto';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { TablaResponsiva, type Columna } from '../../componentes/ui/TablaResponsiva';
import { Tarjeta } from '../../componentes/ui/Tarjeta';
import { formatearNumero } from '../../utilidades/formato';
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

const columnasFichas: Columna<FichaCliente>[] = [
  { clave: 'nombre', titulo: 'Nombre', celda: (f) => f.Nombre },
  { clave: 'correo', titulo: 'Correo', celda: (f) => f.Correo },
  {
    clave: 'objetivo',
    titulo: 'Objetivo calórico',
    numerica: true,
    celda: (f) => (f.ObjetivoCalorico > 0 ? `${formatearNumero(f.ObjetivoCalorico)} kcal` : 'Sin definir'),
  },
  { clave: 'planes', titulo: 'Planes', numerica: true, celda: (f) => String(f.Planes?.length ?? 0) },
];

export function Usuarios() {
  const usuarios = useQuery({ queryKey: claves.usuarios, queryFn: listarUsuarios });
  const fichas = useQuery({ queryKey: claves.fichasClientes, queryFn: listarFichasClientes });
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
      <Tarjeta titulo="Fichas nutricionales de clientes">
        <p className="texto-suave">Las fichas registradas por el equipo, con su objetivo calórico y cuántos planes tiene cada una.</p>
        <BloqueConsulta
          consulta={fichas}
          textoCarga="Cargando las fichas de clientes…"
          tituloError="No pudimos cargar las fichas de clientes"
          vacio={<EstadoVacio titulo="Todavía no hay fichas de clientes" />}
        >
          {(lista) => (
            <TablaResponsiva descripcion="Fichas nutricionales de clientes" columnas={columnasFichas} filas={lista} claveFila={(f) => f.ID} />
          )}
        </BloqueConsulta>
      </Tarjeta>
    </div>
  );
}
