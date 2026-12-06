import type { EstadoPlan } from './tipos';

// Claves de TanStack Query en un solo lugar, para invalidar sin adivinar.
export const claves = {
  planes: (estado?: EstadoPlan) => ['planes', estado ?? 'todos'] as const,
  todosLosPlanes: ['planes'] as const,
  plan: (id: number) => ['plan', id] as const,
  pago: (id: number) => ['pago', id] as const,
  planesAlimenticios: ['planes-alimenticios'] as const,
  comidas: (planId: number) => ['comidas', planId] as const,
  detalles: (comidaId: number) => ['detalles-comida', comidaId] as const,
  usuarios: ['usuarios'] as const,
  miPerfil: ['mi-perfil'] as const,
  salud: ['salud'] as const,
  reportePlanesPorEstado: ['reporte', 'planes-por-estado'] as const,
  reporteAlimentos: (limite: number) => ['reporte', 'alimentos', limite] as const,
  reporteEmbudo: ['reporte', 'embudo'] as const,
  reportePagos: ['reporte', 'pagos-por-medio'] as const,
  fichasClientes: ['fichas-clientes'] as const,
  objetivos: (usuarioId?: number) => ['objetivos', usuarioId ?? 'todos'] as const,
  alimentos: ['alimentos'] as const,
  consumos: (usuarioId?: number) => ['consumos', usuarioId ?? 'todos'] as const,
  actividades: (usuarioId?: number) => ['actividades-fisicas', usuarioId ?? 'todos'] as const,
  pesos: (usuarioId?: number) => ['registros-peso', usuarioId ?? 'todos'] as const,
};
