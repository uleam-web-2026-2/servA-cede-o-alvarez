// Tipos de la API tal como los devuelve hoy (ver docs/openapi.yaml).
// El flujo histórico de /planes responde en PascalCase; el modelo completo,
// en snake_case. No se renombran para que el contrato se lea igual aquí.

export type Rol = 'cliente' | 'nutricionista';

export const ESTADOS_PLAN = ['solicitado', 'en_revision', 'activo', 'pagada', 'finalizado', 'cancelado'] as const;
export type EstadoPlan = (typeof ESTADOS_PLAN)[number];

/** Las etapas del recorrido normal de un plan. «Cancelado» lo corta: no es una etapa más. */
export const RECORRIDO_PLAN: readonly EstadoPlan[] = ['solicitado', 'en_revision', 'activo', 'pagada', 'finalizado'];

/** Tarjeta (la resuelve la pasarela), efectivo en el local o DeUna (los confirma el nutricionista). */
export type MedioPago = 'tarjeta' | 'efectivo' | 'deuna';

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

/**
 * El nutricionista registra un plan para otra persona: indica el perfil del
 * cliente (UsuarioClienteID). Nunca se envía la cuenta autenticada como dueño.
 */
export interface NuevoPlanParaCliente extends CambiosPlan {
  UsuarioClienteID: number;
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

export const MOMENTOS_COMIDA = ['desayuno', 'media_manana', 'almuerzo', 'media_tarde', 'cena'] as const;
export type MomentoComida = (typeof MOMENTOS_COMIDA)[number];

export interface Comida {
  id: number;
  plan_id: number;
  dia_plan: number;
  momento: MomentoComida;
  nombre: string;
}

/** Cuerpo de POST /planes-alimenticios/{id}/comidas y PUT /comidas/{id}. */
export interface NuevaComida {
  dia_plan: number;
  momento: MomentoComida;
  nombre: string;
}

export interface DetalleComida {
  id: number;
  comida_id: number;
  alimento_id: number;
  cantidad_g: number;
}

/** Cuerpo de POST /comidas/{id}/detalles y PUT /detalles-comida/{id}. */
export interface NuevoDetalleComida {
  alimento_id: number;
  cantidad_g: number;
}

export interface Pago {
  id: number;
  plan_id: number;
  monto: number;
  cupon: string;
  estado: 'pendiente' | 'aprobado' | 'rechazado' | 'vencido' | 'anulado';
  monto_cobrado: number;
  motivo: string;
  creado: string;
  /** Sin medio, el pago es con tarjeta (pagos anteriores al cambio). */
  medio?: MedioPago;
  /** Hasta cuándo se puede confirmar un pago en efectivo o con DeUna. */
  vence_en?: string;
  /** Solo DeUna: la referencia que la persona escribe al transferir. */
  referencia?: string;
  comprobante?: string;
}

export interface NuevoPago {
  medio?: MedioPago;
  tarjeta?: string;
  cupon?: string;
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

/** Cuerpo de POST /objetivos y PUT /objetivos/{id}. Las fechas van en RFC 3339. */
export interface NuevoObjetivo {
  usuario_id: number;
  peso_meta_kg: number;
  calorias_diarias_meta: number;
  fecha_inicio: string;
  fecha_objetivo?: string;
}

/** Respuesta de GET /salud. */
export interface EstadoSalud {
  estado: string;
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

/** Respuesta de POST /consumos/interpretar: la IA sugiere, la persona confirma. */
export interface SugerenciaConsumos {
  consumos: { alimento_id: number; nombre: string; cantidad_g: number }[];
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
  tipo: 'estado_cambiado' | 'plan_nuevo' | 'pago_aprobado' | 'pago_rechazado' | string;
  id: number;
  estado?: EstadoPlan;
}
