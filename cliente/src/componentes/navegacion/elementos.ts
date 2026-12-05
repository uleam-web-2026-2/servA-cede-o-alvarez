import {
  Activity,
  Apple,
  ChartColumn,
  ChartLine,
  ClipboardList,
  FilePlus2,
  House,
  LayoutDashboard,
  Scale,
  Users,
  type LucideIcon,
} from 'lucide-react';
import type { Rol } from '../../api/tipos';

export interface ElementoNavegacion {
  ruta: string;
  texto: string;
  /** Texto corto para la barra inferior del celular. */
  corto: string;
  icono: LucideIcon;
  /** Solo coincide con la ruta exacta (las de inicio). */
  exacta?: boolean;
}

export const NAVEGACION: Record<Rol, ElementoNavegacion[]> = {
  cliente: [
    { ruta: '/app', texto: 'Inicio', corto: 'Inicio', icono: House, exacta: true },
    { ruta: '/app/planes', texto: 'Mis planes', corto: 'Planes', icono: ClipboardList },
    { ruta: '/app/solicitar', texto: 'Solicitar plan', corto: 'Solicitar', icono: FilePlus2 },
    { ruta: '/app/consumos', texto: 'Consumos', corto: 'Comidas', icono: Apple },
    { ruta: '/app/actividades', texto: 'Actividad física', corto: 'Actividad', icono: Activity },
    { ruta: '/app/peso', texto: 'Peso', corto: 'Peso', icono: Scale },
  ],
  nutricionista: [
    { ruta: '/admin', texto: 'Inicio', corto: 'Inicio', icono: LayoutDashboard, exacta: true },
    { ruta: '/admin/planes', texto: 'Planes', corto: 'Planes', icono: ClipboardList },
    { ruta: '/admin/usuarios', texto: 'Usuarios', corto: 'Usuarios', icono: Users },
    { ruta: '/admin/seguimiento', texto: 'Seguimiento', corto: 'Seguimiento', icono: ChartLine },
    { ruta: '/admin/reportes', texto: 'Reportes', corto: 'Reportes', icono: ChartColumn },
  ],
};
