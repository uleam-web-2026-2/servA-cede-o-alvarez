import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { capturarOrigen, leerLlegada } from '../utilidades/origen';
import { crearToken, listaVacia, renderizarApp, respuestaJson, simularApi } from './utilidades';

const TITULOS_PRIVACIDAD = ['Qué datos pedimos', 'Para qué los usamos', 'Quién los ve', 'Analítica', 'Inteligencia artificial', 'Contacto'];

describe('llegada desde una red social', () => {
  it('guarda el origen de ?ref= en minúsculas y conserva la primera hora de llegada', () => {
    const primera = new Date('2026-12-06T14:00:00Z');
    expect(capturarOrigen('?ref=TikTok', primera)).toEqual({ origen: 'tiktok', llegoEn: primera.toISOString() });
    capturarOrigen('?ref=tiktok', new Date('2026-12-06T15:00:00Z'));
    expect(leerLlegada(new Date('2026-12-06T15:00:00Z'))?.llegoEn).toBe(primera.toISOString());
  });

  it('descarta un origen con caracteres raros', () => {
    expect(capturarOrigen('?ref=<script>')).toBeNull();
  });

  it('quien llega por el enlace ve el cupón con data-cupon', async () => {
    simularApi(() => listaVacia());
    capturarOrigen('?ref=instagram');
    const { container } = renderizarApp('/login');
    await screen.findByRole('heading', { name: 'Inicia sesión' });
    const cupon = container.querySelector('[data-cupon]');
    expect(cupon).toHaveAttribute('data-cupon', 'BIENVENIDA10');
    expect(cupon).toHaveTextContent('BIENVENIDA10');
  });

  it('sin ?ref= no se muestra ningún cupón', async () => {
    simularApi(() => listaVacia());
    const { container } = renderizarApp('/login');
    await screen.findByRole('heading', { name: 'Inicia sesión' });
    expect(container.querySelector('[data-cupon]')).toBeNull();
  });
});

describe('registro', () => {
  async function llenarRegistro() {
    const persona = userEvent.setup();
    await persona.type(await screen.findByLabelText('Nombre'), 'María López');
    await persona.type(screen.getByLabelText('Correo'), 'maria.lopez@correo.ec');
    await persona.type(screen.getByLabelText('Usuario'), 'maria.lopez');
    await persona.type(screen.getByLabelText('Contraseña'), 'una-clave-larga');
    await persona.click(screen.getByRole('button', { name: 'Crear cuenta' }));
  }

  it('envía el origen y la hora de llegada, sin aceptar contacto por defecto, y entra al panel', async () => {
    const enviados: unknown[] = [];
    simularApi((ruta, init) => {
      if (ruta === '/registro') {
        enviados.push(JSON.parse(String(init?.body)));
        return respuestaJson({ ok: true, datos: { token: crearToken('cliente', 'maria.lopez') } }, 201);
      }
      return listaVacia();
    });
    const llegada = capturarOrigen('?ref=tiktok');
    renderizarApp('/registro');

    await llenarRegistro();

    expect(await screen.findByRole('heading', { level: 1, name: 'Hola, maria.lopez' })).toBeInTheDocument();
    expect(enviados).toEqual([
      {
        nombre: 'María López',
        correo: 'maria.lopez@correo.ec',
        usuario: 'maria.lopez',
        clave: 'una-clave-larga',
        acepta_contacto: false,
        origen: 'tiktok',
        llego_en: llegada?.llegoEn,
      },
    ]);
  });

  it('explica si el usuario ya existe, sin detalles técnicos', async () => {
    simularApi((ruta) =>
      ruta === '/registro'
        ? respuestaJson({ ok: false, error: { codigo: 'usuario_existe', mensaje: 'ese nombre de usuario ya está en uso' } }, 409)
        : listaVacia(),
    );
    renderizarApp('/registro');
    await llenarRegistro();
    expect(await screen.findByText('Ese nombre de usuario ya está en uso. Elige otro.')).toBeInTheDocument();
  });

  it('valida los datos antes de enviarlos', async () => {
    const llamadas = simularApi(() => listaVacia());
    renderizarApp('/registro');
    const persona = userEvent.setup();
    await persona.click(await screen.findByRole('button', { name: 'Crear cuenta' }));
    expect(await screen.findByText('Escribe tu nombre.')).toBeInTheDocument();
    expect(screen.getByText('La contraseña debe tener al menos 8 caracteres.')).toBeInTheDocument();
    expect(llamadas).not.toHaveBeenCalledWith(expect.stringContaining('/registro'), expect.anything());
  });

  it('enlaza el aviso de privacidad, que tiene los seis títulos', async () => {
    simularApi(() => listaVacia());
    renderizarApp('/registro');
    await userEvent.setup().click(await screen.findByRole('link', { name: 'aviso de privacidad' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'Aviso de privacidad' })).toBeInTheDocument();
    const titulos = screen.getAllByRole('heading', { level: 2 }).map((titulo) => titulo.textContent);
    expect(titulos).toEqual(TITULOS_PRIVACIDAD);
  });

  it('el login enlaza al registro', async () => {
    simularApi(() => listaVacia());
    renderizarApp('/login');
    const enlace = await screen.findByRole('link', { name: 'Créala aquí' });
    expect(enlace).toHaveAttribute('href', '/registro');
  });
});

describe('cupón al pagar', () => {
  it('quien llegó por el enlace tiene el cupón ya escrito en el pago', async () => {
    simularApi((ruta) => {
      if (ruta === '/planes-alimenticios') {
        return respuestaJson({
          ok: true,
          datos: [{ id: 17, cliente_id: 1, nombre: 'Plan semanal', calorias_diarias: 1600, estado: 'activo', creado: '2026-12-04T10:00:00Z' }],
        });
      }
      if (ruta === '/planes/17/pago') return respuestaJson({ ok: false, error: { codigo: 'no_encontrado', mensaje: 'x' } }, 404);
      return listaVacia();
    });
    capturarOrigen('?ref=facebook');
    renderizarApp('/app/planes/17', { token: crearToken('cliente') });
    // La pantalla consulta primero el estado del pago; esperar el campo evita
    // inspeccionar el skeleton antes de que aparezca el formulario.
    const cupon = await screen.findByLabelText('Cupón (opcional)');
    const seccion = cupon.closest('section');
    expect(seccion).not.toBeNull();
    expect(within(seccion as HTMLElement).getByLabelText('Cupón (opcional)')).toHaveValue('BIENVENIDA10');
  });
});
