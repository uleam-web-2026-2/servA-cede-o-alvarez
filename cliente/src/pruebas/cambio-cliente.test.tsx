import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Pago } from '../api/tipos';
import { crearToken, listaVacia, renderizarApp, respuestaJson, simularApi } from './utilidades';

// Cambio del cliente: pagar en efectivo o con DeUna, confirmar con el rol del
// negocio y cancelar un plan.

const ok = (datos: unknown, estado = 200) => respuestaJson({ ok: true, datos }, estado);
const falla = (estado: number, codigo: string) => respuestaJson({ ok: false, error: { codigo, mensaje: 'detalle técnico' } }, estado);

const planCliente = (estado: string) => ({
  id: 17,
  cliente_id: 1,
  nombre: 'Plan semanal',
  calorias_diarias: 1600,
  estado,
  creado: '2026-12-04T10:00:00Z',
});

const planNutricionista = {
  ID: 17,
  Nombre: 'Plan semanal',
  CaloriasDiarias: 1600,
  Estado: 'activo',
  Creado: '2026-12-04T10:00:00Z',
  Dueno: 'cliente_demo',
};

const pagoDeUna = (estado: Pago['estado'], cambios: Partial<Pago> = {}): Pago => ({
  id: 9,
  plan_id: 17,
  monto: 3000,
  cupon: '',
  estado,
  monto_cobrado: estado === 'aprobado' ? 3000 : 0,
  motivo: '',
  creado: '2026-12-06T22:00:00Z',
  medio: 'deuna',
  vence_en: '2026-12-07T22:00:00Z',
  referencia: 'NB-17-3F9A0C71D2',
  ...cambios,
});

describe('cambio del cliente: efectivo, DeUna y cancelación', () => {
  it('el cliente elige DeUna y se envía solo el medio, sin tarjeta', async () => {
    const enviados: unknown[] = [];
    simularApi((ruta, init) => {
      if (ruta === '/planes-alimenticios') return ok([planCliente('activo')]);
      if (ruta === '/planes/17/pago' && init?.method === 'POST') {
        enviados.push(JSON.parse(String(init.body)));
        return ok(pagoDeUna('pendiente'), 202);
      }
      if (ruta === '/planes/17/pago') return falla(404, 'no_encontrado');
      return listaVacia();
    });
    renderizarApp('/app/planes/17', { token: crearToken('cliente') });
    const persona = userEvent.setup();

    await persona.click(await screen.findByRole('radio', { name: 'DeUna' }));
    expect(screen.queryByLabelText('Tarjeta de prueba')).not.toBeInTheDocument();
    await persona.click(screen.getByRole('button', { name: 'Pagar con DeUna' }));

    expect(await screen.findByText('NB-17-3F9A0C71D2')).toBeInTheDocument();
    expect(enviados).toEqual([{ medio: 'deuna' }]);
  });

  it('un pago en efectivo pendiente explica que se paga en el local', async () => {
    simularApi((ruta) => {
      if (ruta === '/planes-alimenticios') return ok([planCliente('activo')]);
      if (ruta === '/planes/17/pago') return ok(pagoDeUna('pendiente', { medio: 'efectivo', referencia: '' }));
      return listaVacia();
    });
    renderizarApp('/app/planes/17', { token: crearToken('cliente') });
    expect(await screen.findByText(/en efectivo en el local/)).toBeInTheDocument();
  });

  it('un pago vencido deja pagar otra vez', async () => {
    simularApi((ruta) => {
      if (ruta === '/planes-alimenticios') return ok([planCliente('activo')]);
      if (ruta === '/planes/17/pago') return ok(pagoDeUna('vencido'));
      return listaVacia();
    });
    renderizarApp('/app/planes/17', { token: crearToken('cliente') });
    expect(await screen.findByText(/Tu pago anterior venció sin confirmarse/)).toBeInTheDocument();
    expect(screen.getByRole('radio', { name: 'DeUna' })).toBeInTheDocument();
  });

  it('el nutricionista confirma la transferencia DeUna con el número de comprobante', async () => {
    const confirmaciones: unknown[] = [];
    simularApi((ruta, init) => {
      if (ruta === '/planes/17') return ok(planNutricionista);
      if (ruta === '/planes/17/pago/confirmar') {
        confirmaciones.push(JSON.parse(String(init?.body)));
        return ok(pagoDeUna('aprobado', { comprobante: '0012345678' }));
      }
      if (ruta === '/planes/17/pago') return ok(pagoDeUna('pendiente'));
      return listaVacia();
    });
    renderizarApp('/admin/planes/17', { token: crearToken('nutricionista') });
    const persona = userEvent.setup();

    expect(await screen.findByText(/Referencia: NB-17-3F9A0C71D2/)).toBeInTheDocument();
    await persona.type(screen.getByLabelText('Número de comprobante'), '0012345678');
    await persona.click(screen.getByRole('button', { name: 'Confirmar transferencia DeUna' }));

    expect(await screen.findByText('Pago confirmado')).toBeInTheDocument();
    expect(confirmaciones).toEqual([{ comprobante: '0012345678' }]);
  });

  it('confirmar un pago anulado muestra el motivo sin el detalle técnico', async () => {
    simularApi((ruta) => {
      if (ruta === '/planes/17') return ok(planNutricionista);
      if (ruta === '/planes/17/pago/confirmar') return falla(409, 'pago_anulado');
      if (ruta === '/planes/17/pago') return ok(pagoDeUna('pendiente', { medio: 'efectivo', referencia: '' }));
      return listaVacia();
    });
    renderizarApp('/admin/planes/17', { token: crearToken('nutricionista') });
    await userEvent.setup().click(await screen.findByRole('button', { name: 'Confirmar pago en efectivo' }));
    expect(await screen.findByText(/el plan se canceló mientras estaba por confirmar/)).toBeInTheDocument();
    expect(screen.queryByText(/detalle técnico/)).not.toBeInTheDocument();
  });

  it('un plan cancelado lo dice en texto y no ofrece pagar', async () => {
    simularApi((ruta) => {
      if (ruta === '/planes-alimenticios') return ok([planCliente('cancelado')]);
      return listaVacia();
    });
    renderizarApp('/app/planes/17', { token: crearToken('cliente') });
    expect(await screen.findByText(/Plan cancelado/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Pagar de prueba' })).not.toBeInTheDocument();
  });
});
