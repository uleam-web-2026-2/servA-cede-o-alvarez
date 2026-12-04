import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { crearToken, listaVacia, renderizarApp, respuestaJson, simularApi } from './utilidades';

describe('12. estados de una pantalla', () => {
  it('muestra el estado vacío cuando no hay planes', async () => {
    simularApi(() => listaVacia());
    renderizarApp('/app/planes', { token: crearToken('cliente') });
    expect(await screen.findByText('Todavía no tienes planes')).toBeInTheDocument();
  });

  it('muestra un error comprensible y permite reintentar', async () => {
    let llamadas = 0;
    simularApi((ruta) => {
      if (ruta !== '/planes-alimenticios') return listaVacia();
      llamadas += 1;
      return llamadas === 1
        ? respuestaJson({ ok: false, error: { codigo: 'error_base', mensaje: 'no se pudo listar' } }, 500)
        : listaVacia();
    });
    renderizarApp('/app/planes', { token: crearToken('cliente') });

    expect(await screen.findByText('No pudimos cargar tus planes')).toBeInTheDocument();
    expect(screen.getByText(/El servidor tuvo un problema/)).toBeInTheDocument();
    expect(screen.queryByText(/undefined|\[object Object\]|Error 500/)).not.toBeInTheDocument();

    await userEvent.setup().click(screen.getByRole('button', { name: 'Reintentar' }));
    expect(await screen.findByText('Todavía no tienes planes')).toBeInTheDocument();
  });
});

describe('catálogo de alimentos', () => {
  it('si falla, lo dice y permite reintentar en vez de mostrar «Alimento sin nombre»', async () => {
    simularApi((ruta) => {
      if (ruta === '/alimentos') {
        return respuestaJson({ ok: false, error: { codigo: 'error_base', mensaje: 'no se pudo listar' } }, 500);
      }
      if (ruta === '/consumos') {
        return respuestaJson({ ok: true, datos: [{ id: 1, usuario_id: 1, alimento_id: 1, cantidad_g: 60, registrado: '2026-12-01T13:15:00Z' }] });
      }
      return listaVacia();
    });
    renderizarApp('/app/consumos', { token: crearToken('cliente') });

    expect(await screen.findByText('No pudimos cargar el catálogo de alimentos')).toBeInTheDocument();
    expect(screen.getAllByRole('button', { name: 'Reintentar' }).length).toBeGreaterThan(0);
  });
});
