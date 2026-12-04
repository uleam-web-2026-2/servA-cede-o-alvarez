import { pedir } from './cliente-http';
import type { Rol } from './tipos';

export interface DatosToken {
  sub: string;
  nombre: string;
  rol: Rol;
  vence: Date;
}

export async function iniciarSesion(usuario: string, clave: string): Promise<string> {
  const respuesta = await pedir<{ token: string }>('/login', {
    metodo: 'POST',
    cuerpo: { usuario, clave },
    publica: true,
  });
  return respuesta.token;
}

export interface DatosRegistro {
  usuario: string;
  clave: string;
  nombre: string;
  correo: string;
  acepta_contacto: boolean;
  /** Código de ?ref= y cuándo llegó la persona, si entró por un enlace de campaña. */
  origen?: string;
  llego_en?: string;
}

/** Crea una cuenta de cliente y devuelve su token para entrar enseguida. */
export async function registrarCliente(datos: DatosRegistro): Promise<string> {
  const respuesta = await pedir<{ token: string }>('/registro', { metodo: 'POST', cuerpo: datos, publica: true });
  return respuesta.token;
}

function esRol(valor: unknown): valor is Rol {
  return valor === 'cliente' || valor === 'nutricionista';
}

function decodificarBase64Url(segmento: string): string {
  const base64 = segmento.replace(/-/g, '+').replace(/_/g, '/');
  const conRelleno = base64.padEnd(Math.ceil(base64.length / 4) * 4, '=');
  const binario = atob(conRelleno);
  const bytes = Uint8Array.from(binario, (caracter) => caracter.charCodeAt(0));
  return new TextDecoder().decode(bytes);
}

/**
 * Lee el contenido del JWT solo para mostrar nombre, rol y vencimiento.
 * No verifica la firma: la autorización la decide siempre el servidor.
 */
export function leerToken(token: string): DatosToken | null {
  try {
    const partes = token.split('.');
    if (partes.length !== 3 || !partes[1]) return null;
    const contenido = JSON.parse(decodificarBase64Url(partes[1])) as Record<string, unknown>;
    const { sub, nombre, rol, exp } = contenido;
    if (typeof nombre !== 'string' || !esRol(rol) || typeof exp !== 'number') return null;
    return { sub: typeof sub === 'string' ? sub : '', nombre, rol, vence: new Date(exp * 1000) };
  } catch {
    return null;
  }
}
