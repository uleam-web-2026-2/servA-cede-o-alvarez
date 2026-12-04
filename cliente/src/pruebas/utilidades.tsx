import { QueryClient } from '@tanstack/react-query';
import { render } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { vi } from 'vitest';
import type { Rol } from '../api/tipos';
import { RutasApp } from '../App';
import { CLAVE_TOKEN } from '../autenticacion/sesion-contexto';
import { Proveedores } from '../Proveedores';

function base64Url(texto: string): string {
  const bytes = new TextEncoder().encode(texto);
  let binario = '';
  bytes.forEach((byte) => {
    binario += String.fromCharCode(byte);
  });
  return btoa(binario).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

/** Un JWT con la forma del de la API. La firma es falsa: el cliente no la verifica. */
export function crearToken(rol: Rol, nombre = rol === 'cliente' ? 'cliente_demo' : 'nutricionista_demo', segundos = 3600): string {
  const ahora = Math.floor(Date.now() / 1000);
  const cabecera = base64Url(JSON.stringify({ alg: 'HS256', typ: 'JWT' }));
  const contenido = base64Url(JSON.stringify({ sub: '1', nombre, rol, iat: ahora, exp: ahora + segundos }));
  return `${cabecera}.${contenido}.firma-de-prueba`;
}

export function respuestaJson(cuerpo: unknown, estado = 200): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } });
}

/** Lista vacía con la envoltura { ok, datos } de la API. */
export const listaVacia = () => respuestaJson({ ok: true, datos: [] });

type Manejador = (ruta: string, init?: RequestInit) => Response | Promise<Response>;

/** Sustituye fetch: recibe la ruta sin la dirección base de la API. */
export function simularApi(manejador: Manejador) {
  const simulado = vi.fn(async (entrada: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(entrada));
    return manejador(`${url.pathname}${url.search}`, init);
  });
  vi.stubGlobal('fetch', simulado);
  return simulado;
}

export function renderizarApp(ruta: string, opciones: { token?: string } = {}) {
  if (opciones.token) sessionStorage.setItem(CLAVE_TOKEN, opciones.token);
  const cliente = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const resultado = render(
    <Proveedores cliente={cliente}>
      <MemoryRouter initialEntries={[ruta]}>
        <RutasApp />
      </MemoryRouter>
    </Proveedores>,
  );
  return { ...resultado, cliente };
}
