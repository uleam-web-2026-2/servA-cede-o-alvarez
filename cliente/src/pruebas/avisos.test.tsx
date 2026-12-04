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

describe('reintentos del WebSocket', () => {
  it('una conexión que abre y se corta enseguida no reintenta para siempre', async () => {
    simularApi(() => listaVacia());
    vi.useFakeTimers({ shouldAdvanceTime: true });
    try {
      renderizarApp('/app', { token: crearToken('cliente') });
      await waitFor(() => expect(SocketFalso.instancias.length).toBe(1));

      for (let vuelta = 0; vuelta < 10; vuelta += 1) {
        const socket = SocketFalso.ultimo();
        act(() => {
          socket.abrir();
          socket.onclose?.(new CloseEvent('close', { code: 1006 }));
        });
        await act(async () => {
          await vi.advanceTimersByTimeAsync(20_000);
        });
      }

      // Una conexión inicial y cinco reintentos, nunca más.
      expect(SocketFalso.instancias.length).toBe(6);
      expect(await screen.findByText('Avisos sin conexión')).toBeInTheDocument();
    } finally {
      vi.useRealTimers();
    }
  });
});
