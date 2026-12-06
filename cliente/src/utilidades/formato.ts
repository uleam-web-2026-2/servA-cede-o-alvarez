import type { EstadoPlan } from '../api/tipos';

const fechaCorta = new Intl.DateTimeFormat('es-EC', { day: 'numeric', month: 'short', year: 'numeric' });
const fechaHora = new Intl.DateTimeFormat('es-EC', {
  day: 'numeric',
  month: 'short',
  hour: '2-digit',
  minute: '2-digit',
});
// Las fechas sin hora de la API (fecha_inicio, fecha_objetivo) llegan como
// medianoche UTC: se muestran en UTC para que no retrocedan un día en Ecuador.
const diaCalendario = new Intl.DateTimeFormat('es-EC', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });
const hora = new Intl.DateTimeFormat('es-EC', { hour: '2-digit', minute: '2-digit' });
const numero = new Intl.NumberFormat('es-EC', { maximumFractionDigits: 1 });
// Ecuador usa dólares; la API guarda los montos en centavos.
const dinero = new Intl.NumberFormat('es-EC', { style: 'currency', currency: 'USD' });

function fechaValida(texto: string): Date | null {
  const fecha = new Date(texto);
  return Number.isNaN(fecha.getTime()) ? null : fecha;
}

export function formatearFecha(texto: string): string {
  const fecha = fechaValida(texto);
  return fecha ? fechaCorta.format(fecha) : 'Sin fecha';
}

/** Para fechas de calendario (sin hora) de la API. */
export function formatearDia(texto: string): string {
  const fecha = fechaValida(texto);
  return fecha ? diaCalendario.format(fecha) : 'Sin fecha';
}

/** Valor de un <input type="date"> (AAAA-MM-DD) a RFC 3339, como espera la API. */
export function diaAIso(dia: string): string {
  return `${dia}T00:00:00Z`;
}

/** Fecha de la API al formato de un <input type="date">. */
export function isoADia(texto: string | undefined): string {
  return texto ? texto.slice(0, 10) : '';
}

/** Hoy en el calendario del dispositivo, como AAAA-MM-DD. */
export function hoyParaCampo(): string {
  const ahora = new Date();
  const desfase = ahora.getTimezoneOffset() * 60_000;
  return new Date(ahora.getTime() - desfase).toISOString().slice(0, 10);
}

export function formatearFechaHora(texto: string): string {
  const fecha = fechaValida(texto);
  return fecha ? fechaHora.format(fecha) : 'Sin fecha';
}

export function formatearHora(fecha: Date): string {
  return hora.format(fecha);
}

export function formatearNumero(valor: number): string {
  return numero.format(valor);
}

/** Monto en centavos, como lo guarda la API, mostrado en dólares. */
export function formatearCentavos(centavos: number): string {
  return dinero.format(centavos / 100);
}

export const ETIQUETA_ESTADO: Record<EstadoPlan, string> = {
  solicitado: 'Solicitado',
  en_revision: 'En revisión',
  activo: 'Activo',
  pagada: 'Pagada',
  finalizado: 'Finalizado',
  cancelado: 'Cancelado',
};

export const ETIQUETA_MEDIO: Record<string, string> = {
  tarjeta: 'Tarjeta',
  efectivo: 'Efectivo en el local',
  deuna: 'DeUna',
};

export const DESCRIPCION_ESTADO: Record<EstadoPlan, string> = {
  solicitado: 'Tu solicitud llegó. Un nutricionista la revisará pronto.',
  en_revision: 'Un nutricionista está preparando tu plan.',
  activo: 'Tu plan está listo. Completa el pago de prueba para habilitarlo.',
  pagada: 'El pago fue aprobado y el plan está habilitado.',
  finalizado: 'El plan terminó y queda en tu historial.',
  cancelado: 'El plan se canceló antes de pagarse y queda en tu historial.',
};

const SIGUIENTE: Record<EstadoPlan, EstadoPlan | null> = {
  solicitado: 'en_revision',
  en_revision: 'activo',
  activo: 'pagada',
  pagada: 'finalizado',
  finalizado: null,
  cancelado: null,
};

/** La única transición válida desde un estado (la misma máquina de estados de la API). */
export function siguienteEstado(estado: EstadoPlan): EstadoPlan | null {
  return SIGUIENTE[estado];
}

export const ETIQUETA_MOMENTO: Record<string, string> = {
  desayuno: 'Desayuno',
  media_manana: 'Media mañana',
  almuerzo: 'Almuerzo',
  media_tarde: 'Media tarde',
  cena: 'Cena',
};

/** Valor para un <input type="datetime-local"> con la hora actual del dispositivo. */
export function ahoraParaCampo(): string {
  const ahora = new Date();
  const desfase = ahora.getTimezoneOffset() * 60_000;
  return new Date(ahora.getTime() - desfase).toISOString().slice(0, 16);
}

/** Convierte el valor de un datetime-local (hora local) a RFC 3339, como espera la API. */
export function campoAIso(valor: string): string {
  return new Date(valor).toISOString();
}

export function masReciente<T>(lista: T[], fecha: (elemento: T) => string): T | undefined {
  return lista.reduce<T | undefined>((mejor, actual) => {
    if (!mejor) return actual;
    return new Date(fecha(actual)).getTime() > new Date(fecha(mejor)).getTime() ? actual : mejor;
  }, undefined);
}

export function ordenarPorFechaDesc<T>(lista: T[], fecha: (elemento: T) => string): T[] {
  return [...lista].sort((a, b) => new Date(fecha(b)).getTime() - new Date(fecha(a)).getTime());
}
