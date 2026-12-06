// Cliente HTTP único de la aplicación. Agrega el token, entiende las dos formas
// de respuesta de la API ({ ok, datos } y { error }) y convierte cualquier
// fallo en un ErrorApi con un mensaje que una persona pueda entender.

export const URL_API = (import.meta.env.VITE_API_URL ?? 'http://localhost:8080').replace(/\/$/, '');

export class ErrorApi extends Error {
  readonly estado: number;
  readonly codigo: string;

  constructor(estado: number, codigo: string, mensaje: string) {
    super(mensaje);
    this.name = 'ErrorApi';
    this.estado = estado;
    this.codigo = codigo;
  }
}

type Metodo = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

interface OpcionesPeticion {
  metodo?: Metodo;
  cuerpo?: unknown;
  /** Peticiones sin sesión (el inicio de sesión): no envían token ni cierran la sesión ante un 401. */
  publica?: boolean;
}

let tokenActual: string | null = null;
let alPerderSesion: (() => void) | null = null;

/** El proveedor de sesión registra aquí el token vigente. Nunca se imprime ni se guarda en errores. */
export function usarToken(token: string | null): void {
  tokenActual = token;
}

/** Lo que se hace cuando la API responde 401 a una petición con sesión. */
export function alRecibirNoAutorizado(accion: (() => void) | null): void {
  alPerderSesion = accion;
}

const MENSAJE_GENERICO = 'Algo salió mal. Inténtalo de nuevo.';

const MENSAJES_POR_ESTADO: Record<number, string> = {
  0: 'No pudimos conectar con el servidor. Revisa tu conexión e inténtalo de nuevo.',
  400: 'Los datos enviados no tienen el formato esperado.',
  401: 'Tu sesión terminó. Inicia sesión de nuevo para continuar.',
  403: 'No tienes permiso para hacer esta acción.',
  404: 'No encontramos lo que buscas. Puede que se haya eliminado.',
  422: 'Revisa los datos: hay un valor que no cumple las reglas.',
  429: 'Hiciste demasiados intentos seguidos. Espera un minuto y vuelve a intentarlo.',
  500: 'El servidor tuvo un problema y no pudo completar la acción. Inténtalo en unos minutos.',
};

// Códigos estables de la API cuya explicación conviene escribir para el usuario.
const MENSAJES_POR_CODIGO: Record<string, string> = {
  transicion_no_permitida:
    'Ese cambio de estado no está permitido. Un plan avanza de solicitado a en revisión, luego a activo, debe tener el pago aprobado y después pasa a finalizado.',
  estado_no_permitido: 'Ese estado no existe para un plan.',
  estado_invalido: 'Ese estado no existe para un plan.',
  cliente_no_existe: 'No encontramos la ficha de cliente para este plan.',
  sin_perfil: 'Tu cuenta todavía no tiene un perfil de cliente. Pídele a tu nutricionista que lo cree.',
  no_encontrado: 'No encontramos ese registro. Puede que se haya eliminado.',
  frase_no_entendida: 'Tu frase no tiene un alimento del catálogo. Intenta de nuevo con algo como «desayuné dos huevos y un banano».',
  ia_no_disponible: 'El asistente no está disponible en este momento. Puedes registrar el consumo a mano.',
  limite_ia: 'Usaste el asistente muchas veces en la última hora. Puedes seguir registrando tus consumos a mano.',
  usuario_existe: 'Ese nombre de usuario ya está en uso. Elige otro.',
  correo_existe: 'Ese correo ya tiene una cuenta. Inicia sesión con ella.',
  tarjeta_no_permitida: 'Usa una de las dos tarjetas de prueba: 4242 4242 4242 4242 o 4000 0000 0000 0002.',
  pago_en_curso: 'Este plan ya tiene un pago pendiente o aprobado.',
  pago_no_permitido: 'Este plan todavía no se puede pagar: tiene que estar activo.',
  plan_con_pagos: 'Este plan tiene pagos registrados y no se puede eliminar.',
  pago_anulado: 'Ese pago ya no vale: el plan se canceló mientras estaba por confirmar.',
  pago_vencido: 'Ese pago venció sin confirmarse. El plan se puede pagar otra vez.',
  pago_ya_confirmado: 'Ese pago ya estaba confirmado.',
  pago_con_tarjeta: 'Un pago con tarjeta se confirma solo, cuando lo procesa la pasarela.',
  comprobante_requerido: 'Escribe el número de comprobante de la transferencia DeUna (de 4 a 40 letras o números).',
  medio_no_permitido: 'Elige un medio de pago: tarjeta, efectivo en el local o DeUna.',
  alimento_repetido: 'Ese alimento ya está en esta comida. Edita su cantidad en lugar de agregarlo otra vez.',
  usuario_id_invalido: 'El cliente elegido no es válido. Elige otro de la lista.',
  id_invalido: 'El enlace no es válido: el número del registro no existe.',
  json_invalido: MENSAJES_POR_ESTADO[400],
  sin_sesion: MENSAJES_POR_ESTADO[401],
  prohibido: MENSAJES_POR_ESTADO[403],
};

// Para estos estados el texto de la API es técnico; se usa siempre el nuestro.
const ESTADOS_CON_MENSAJE_PROPIO = new Set([0, 401, 403, 429]);

function esObjeto(valor: unknown): valor is Record<string, unknown> {
  return typeof valor === 'object' && valor !== null;
}

function capitalizar(texto: string): string {
  const limpio = texto.trim();
  if (!limpio) return limpio;
  const conMayuscula = limpio.charAt(0).toUpperCase() + limpio.slice(1);
  return /[.!?]$/.test(conMayuscula) ? conMayuscula : `${conMayuscula}.`;
}

async function leerCuerpo(respuesta: Response): Promise<unknown> {
  const texto = await respuesta.text();
  if (!texto) return null;
  try {
    return JSON.parse(texto) as unknown;
  } catch {
    return texto;
  }
}

export function interpretarError(estado: number, cuerpo: unknown): ErrorApi {
  let codigo = `http_${estado}`;
  let mensajeServidor: string | undefined;

  if (esObjeto(cuerpo)) {
    const error = cuerpo.error;
    if (esObjeto(error)) {
      if (typeof error.codigo === 'string') codigo = error.codigo;
      if (typeof error.mensaje === 'string') mensajeServidor = error.mensaje;
    } else if (typeof error === 'string') {
      mensajeServidor = error;
    }
  }

  const mensaje =
    MENSAJES_POR_CODIGO[codigo] ??
    (ESTADOS_CON_MENSAJE_PROPIO.has(estado) ? MENSAJES_POR_ESTADO[estado] : undefined) ??
    (estado >= 500 ? MENSAJES_POR_ESTADO[500] : undefined) ??
    (mensajeServidor ? capitalizar(mensajeServidor) : undefined) ??
    MENSAJES_POR_ESTADO[estado] ??
    MENSAJE_GENERICO;

  return new ErrorApi(estado, codigo, mensaje);
}

export async function pedir<T>(ruta: string, opciones: OpcionesPeticion = {}): Promise<T> {
  const { metodo = 'GET', cuerpo, publica = false } = opciones;
  const cabeceras: Record<string, string> = { Accept: 'application/json' };
  if (cuerpo !== undefined) cabeceras['Content-Type'] = 'application/json';
  if (!publica && tokenActual) cabeceras.Authorization = `Bearer ${tokenActual}`;

  let respuesta: Response;
  try {
    respuesta = await fetch(`${URL_API}${ruta}`, {
      method: metodo,
      headers: cabeceras,
      body: cuerpo === undefined ? undefined : JSON.stringify(cuerpo),
    });
  } catch {
    throw new ErrorApi(0, 'sin_conexion', MENSAJES_POR_ESTADO[0]);
  }

  const datos = await leerCuerpo(respuesta);

  if (!respuesta.ok) {
    const error = interpretarError(respuesta.status, datos);
    if (respuesta.status === 401 && !publica) alPerderSesion?.();
    throw error;
  }

  if (esObjeto(datos) && datos.ok === true) return datos.datos as T;
  return datos as T;
}

/** Texto para mostrar a partir de cualquier error capturado. */
export function mensajeDeError(error: unknown): string {
  if (error instanceof ErrorApi) return error.message;
  return MENSAJE_GENERICO;
}

/** Código técnico para diagnóstico, cuando lo hay. */
export function codigoDeError(error: unknown): string | null {
  return error instanceof ErrorApi ? error.codigo : null;
}
