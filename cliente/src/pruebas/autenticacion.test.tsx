import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { crearToken, listaVacia, renderizarApp, respuestaJson, simularApi } from './utilidades';

async function iniciarSesionComo(usuario: string) {
  const persona = userEvent.setup();
  await persona.type(screen.getByLabelText('Usuario'), usuario);
  await persona.type(screen.getByLabelText('Contraseña'), 'clave-de-ejemplo');
  await persona.click(screen.getByRole('button', { name: 'Iniciar sesión' }));
}

describe('inicio de sesión', () => {
  it('1. con credenciales correctas entra al panel del cliente', async () => {
    simularApi((ruta) =>
      ruta === '/login' ? respuestaJson({ token: crearToken('cliente') }) : listaVacia(),
    );
    renderizarApp('/login');
    await iniciarSesionComo('cliente_demo');
    expect(await screen.findByRole('heading', { level: 1, name: 'Hola, cliente_demo' })).toBeInTheDocument();
  });

  it('2. con credenciales incorrectas muestra un error claro y no entra', async () => {
    simularApi(() => respuestaJson({ error: 'usuario o contraseña incorrectos' }, 401));
    renderizarApp('/login');
    await iniciarSesionComo('cliente_demo');
    expect(await screen.findByText('Usuario o contraseña incorrectos.')).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Inicia sesión' })).toBeInTheDocument();
  });

  it('3. redirige según el rol: el nutricionista va a su panel', async () => {
    simularApi((ruta) =>
      ruta === '/login' ? respuestaJson({ token: crearToken('nutricionista') }) : listaVacia(),
    );
    renderizarApp('/login');
    await iniciarSesionComo('nutricionista_demo');
    expect(await screen.findByRole('heading', { level: 1, name: 'Panel del nutricionista' })).toBeInTheDocument();
  });
});

describe('protección de rutas', () => {
  it('4. sin sesión, una ruta protegida lleva al login', async () => {
    simularApi(() => listaVacia());
    renderizarApp('/app/consumos');
    expect(await screen.findByRole('heading', { name: 'Inicia sesión' })).toBeInTheDocument();
  });

  it('5. un 401 de la API cierra la sesión y vuelve al login explicando por qué', async () => {
    simularApi(() => respuestaJson({ error: 'el token está vencido: inicie sesión otra vez' }, 401));
    renderizarApp('/app', { token: crearToken('cliente') });
    expect(await screen.findByRole('heading', { name: 'Inicia sesión' })).toBeInTheDocument();
    expect(screen.getByText(/Tu sesión terminó/)).toBeInTheDocument();
    await waitFor(() => expect(sessionStorage.length).toBe(0));
  });

  it('6. un cliente no puede abrir pantallas del nutricionista', async () => {
    simularApi(() => listaVacia());
    renderizarApp('/admin/usuarios', { token: crearToken('cliente') });
    expect(await screen.findByRole('heading', { name: 'No tienes permiso para ver esta pantalla' })).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Usuarios' })).not.toBeInTheDocument();
  });

  it('7. un nutricionista no puede abrir pantallas del cliente', async () => {
    simularApi(() => listaVacia());
    renderizarApp('/app/peso', { token: crearToken('nutricionista') });
    expect(await screen.findByRole('heading', { name: 'No tienes permiso para ver esta pantalla' })).toBeInTheDocument();
  });
});
