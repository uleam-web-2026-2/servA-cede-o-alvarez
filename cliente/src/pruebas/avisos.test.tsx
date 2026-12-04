import { act, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { SocketFalso } from './socket-falso';
import { crearToken, listaVacia, renderizarApp, simularApi } from './utilidades';

describe('13. avisos por WebSocket', () => {
  it('al llegar un aviso se actualizan las consultas de planes y se notifica', async () => {
    simularApi(() => listaVacia());
    const { cliente } = renderizarApp('/app', { token: crearToken('cliente') });
    const invalidar = vi.spyOn(cliente, 'invalidateQueries');

    await waitFor(() => expect(SocketFalso.instancias.length).toBeGreaterThan(0));
    const socket = SocketFalso.ultimo();
    expect(socket.url).toMatch(/\/ws\?token=/);

    act(() => {
      socket.abrir();
      socket.recibir({ tipo: 'estado_cambiado', id: 9, estado: 'activo' });
    });

    expect(invalidar).toHaveBeenCalledWith({ queryKey: ['planes-alimenticios'] });
    expect(invalidar).toHaveBeenCalledWith({ queryKey: ['planes'] });
    expect(await screen.findByText('Tu plan 9 pasó a «Activo»')).toBeInTheDocument();
    expect(screen.getByText('Avisos en vivo')).toBeInTheDocument();
  });

  it('cierra la conexión al cerrar sesión', async () => {
    simularApi(() => listaVacia());
    renderizarApp('/app', { token: crearToken('cliente') });
    await waitFor(() => expect(SocketFalso.instancias.length).toBeGreaterThan(0));
    const socket = SocketFalso.ultimo();

    act(() => {
      screen.getByRole('button', { name: 'Cerrar sesión' }).click();
    });

    expect(await screen.findByRole('heading', { name: 'Inicia sesión' })).toBeInTheDocument();
    expect(socket.cerrado).toBe(true);
  });
});
