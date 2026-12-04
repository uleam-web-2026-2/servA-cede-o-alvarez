// Embudo de la red social: la persona llega con ?ref=tiktok, recibe el cupón y,
// si se registra, el origen y la hora de llegada viajan con el registro.
// Se guarda en localStorage (solo en este navegador) para no perderlo si la
// persona tarda en registrarse o recarga, y para proponer el cupón al pagar.

const CLAVE = 'nutribalance.llegada';
const PATRON_ORIGEN = /^[a-z0-9_-]{1,30}$/;
/** Las mismas reglas que la API: una llegada de hace más de 30 días ya no cuenta. */
const VIGENCIA_MS = 30 * 24 * 60 * 60 * 1000;

/** Cupón de bienvenida; pagos lo tiene registrado en su tabla cupones (10 % de descuento). */
export const CUPON_BIENVENIDA = import.meta.env.VITE_CUPON_BIENVENIDA ?? 'BIENVENIDA10';

export interface Llegada {
  origen: string;
  llegoEn: string;
}

function esLlegada(valor: unknown): valor is Llegada {
  if (typeof valor !== 'object' || valor === null) return false;
  const { origen, llegoEn } = valor as Record<string, unknown>;
  return typeof origen === 'string' && PATRON_ORIGEN.test(origen) && typeof llegoEn === 'string' && !Number.isNaN(Date.parse(llegoEn));
}

/** Lee ?ref= de la dirección y guarda la llegada. Se llama una vez al arrancar. */
export function capturarOrigen(busqueda: string, ahora: Date = new Date()): Llegada | null {
  const origen = new URLSearchParams(busqueda).get('ref')?.trim().toLowerCase() ?? '';
  if (!PATRON_ORIGEN.test(origen)) return leerLlegada(ahora);
  const anterior = leerLlegada(ahora);
  // Si ya llegó antes por el mismo enlace, se conserva la primera hora.
  const llegada = anterior?.origen === origen ? anterior : { origen, llegoEn: ahora.toISOString() };
  try {
    localStorage.setItem(CLAVE, JSON.stringify(llegada));
  } catch {
    // Sin almacenamiento (modo privado estricto): el cupón se muestra igual en esta visita.
  }
  return llegada;
}

export function leerLlegada(ahora: Date = new Date()): Llegada | null {
  try {
    const guardada: unknown = JSON.parse(localStorage.getItem(CLAVE) ?? 'null');
    if (!esLlegada(guardada)) return null;
    if (ahora.getTime() - Date.parse(guardada.llegoEn) > VIGENCIA_MS) return null;
    return guardada;
  } catch {
    return null;
  }
}
