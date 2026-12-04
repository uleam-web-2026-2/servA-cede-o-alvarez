// Tipos de la API tal como los devuelve hoy (ver docs/openapi.yaml).
// El flujo histórico de /planes responde en PascalCase; el modelo completo,
// en snake_case. No se renombran para que el contrato se lea igual aquí.

export type Rol = 'cliente' | 'nutricionista';

export const ESTADOS_PLAN = ['solicitado', 'en_revision', 'activo', 'finalizado'] as const;
export type EstadoPlan = (typeof ESTADOS_PLAN)[number];

/** Respuesta de /planes y /planes/{id}. */
export interface Plan {
  ID: number;
  /** Ficha histórica de «clientes»; no viene cuando el plan lo solicitó el propio cliente. */
  ClienteID?: number;
  UsuarioClienteID?: number;
  NutricionistaID?: number;
  Cliente?: {
    ID: number;
    Nombre: string;
    Correo: string;
    ObjetivoCalorico: number;
  };
  Nombre: string;
  CaloriasDiarias: number;
  Estado: EstadoPlan;
  Creado: string;
  Dueno: string;
}

export interface CambiosPlan {
  Nombre: string;
  CaloriasDiarias: number;
}

/** Un cliente solicita solo con nombre y calorías: el dueño sale del token. */
export interface NuevoPlan extends CambiosPlan {
  ClienteID?: number;
}

/** Ficha histórica de GET /clientes (solo nutricionista). */
export interface FichaCliente {
  ID: number;
  Nombre: string;
  Correo: string;
  ObjetivoCalorico: number;
  Planes?: Plan[];
}

/** Respuesta de /planes-alimenticios: las mismas filas, vista del modelo completo. */
export interface PlanAlimenticio {
  id: number;
  cliente_id: number;
  nutricionista_id?: number;
  nombre: string;
  calorias_diarias: number;
  estado: EstadoPlan;
  creado: string;
}

export interface Comida {
  id: number;
  plan_id: number;
  dia_plan: number;
  momento: 'desayuno' | 'media_manana' | 'almuerzo' | 'media_tarde' | 'cena';
  nombre: string;
}

export interface DetalleComida {
  id: number;
  comida_id: number;
  alimento_id: number;
  cantidad_g: number;
}

export interface Usuario {
  id: number;
  nombre: string;
  correo: string;
  rol: Rol;
}

export interface Objetivo {
  id: number;
  usuario_id: number;
  peso_meta_kg: number;
  calorias_diarias_meta: number;
  fecha_inicio: string;
  fecha_objetivo?: string;
}

export interface Alimento {
  id: number;
  nombre: string;
  porcion_base_g: number;
  calorias_kcal: number;
  proteinas_g: number;
  carbohidratos_g: number;
  grasas_g: number;
}

export interface Consumo {
  id: number;
  usuario_id: number;
  alimento_id: number;
  cantidad_g: number;
  registrado: string;
}

export interface NuevoConsumo {
  alimento_id: number;
  cantidad_g: number;
  registrado: string;
}

export interface ActividadFisica {
  id: number;
  usuario_id: number;
  tipo: string;
  duracion_min: number;
  fecha_hora: string;
}

export interface NuevaActividad {
  tipo: string;
  duracion_min: number;
  fecha_hora: string;
}

export interface RegistroPeso {
  id: number;
  usuario_id: number;
  peso_kg: number;
  registrado: string;
}

export interface NuevoPeso {
  peso_kg: number;
  registrado: string;
}

/** Aviso que llega por el WebSocket. */
export interface Aviso {
  tipo: 'estado_cambiado' | 'plan_nuevo' | string;
  id: number;
  estado?: EstadoPlan;
}
