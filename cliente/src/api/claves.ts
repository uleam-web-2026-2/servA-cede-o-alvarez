import type { EstadoPlan } from './tipos';

// Claves de TanStack Query en un solo lugar, para invalidar sin adivinar.
export const claves = {
  planes: (estado?: EstadoPlan) => ['planes', estado ?? 'todos'] as const,
  todosLosPlanes: ['planes'] as const,
  plan: (id: number) => ['plan', id] as const,
  planesAlimenticios: ['planes-alimenticios'] as const,
  comidas: (planId: number) => ['comidas', planId] as const,
  detalles: (comidaId: number) => ['detalles-comida', comidaId] as const,
  usuarios: ['usuarios'] as const,
  fichasClientes: ['fichas-clientes'] as const,
  objetivos: ['objetivos'] as const,
  alimentos: ['alimentos'] as const,
  consumos: ['consumos'] as const,
  actividades: ['actividades-fisicas'] as const,
  pesos: ['registros-peso'] as const,
};
