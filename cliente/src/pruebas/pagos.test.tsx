import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Pago } from '../api/tipos';
import { SocketFalso } from './socket-falso';
import { crearToken, listaVacia, renderizarApp, respuestaJson, simularApi } from './utilidades';

const ok = (datos: unknown, estado = 200) => respuestaJson({ ok: true, datos }, estado);
const falla = (estado: number, codigo: string) => respuestaJson({ ok: false, error: { codigo, mensaje: 'detalle técnico' } }, estado);

const plan = (estado: string) => ({
  id: 17,
  cliente_id: 1,
  nombre: 'Plan semanal',
  calorias_diarias: 1600,
  estado,
  creado: '2026-12-04T10:00:00Z',
});
const pago = (estado: Pago['estado'], cambios: Partial<Pago> = {}): Pago => ({
  id: 8,
  plan_id: 17,
  monto: 3000,
  cupon: 'BIENVENIDA10',
  estado,
  monto_cobrado: estado === 'aprobado' ? 2700 : 0,
  motivo: '',
  creado: '2026-12-04T22:08:32Z',
  ...cambios,
});

interface Escenario {
  estadoPlan?: string;
  /** Respuestas sucesivas de GET /planes/17/pago; la última se repite. */
  consultas?: (() => Response)[];
  alPagar?: () => Response;
}

function apiDePago({ estadoPlan = 'activo', consultas = [() => falla(404, 'no_encontrado')], alPagar }: Escenario) {
  const enviados: unknown[] = [];
  let consulta = 0;
  simularApi((ruta, init) => {
    if (ruta === '/planes-alimenticios') return ok([plan(estadoPlan)]);
    if (ruta === '/planes/17/pago' && init?.method === 'POST') {
      enviados.push(JSON.parse(String(init.body)));
      return alPagar ? alPagar() : ok(pago('pendiente'), 202);
    }
    if (ruta === '/planes/17/pago') {
      const respuesta = consultas[Math.min(consulta, consultas.length - 1)];
      consulta += 1;
      return respuesta();
    }
    return listaVacia();
  });
  return enviados;
}

const cliente = () => ({ token: crearToken('cliente') });

describe('pago de prueba del plan', () => {
  it('solo acepta las tarjetas de prueba y no envía una que no lo sea', async () => {
    const enviados = apiDePago({});
    renderizarApp('/app/planes/17', cliente());
    const persona = userEvent.setup();

    await persona.type(await screen.findByLabelText('Tarjeta de prueba'), '5500 0000 0000 0004');
    await persona.click(screen.getByRole('button', { name: 'Pagar de prueba' }));

    expect(await screen.findByText(/Usa una de las dos tarjetas de prueba/)).toBeInTheDocument();
    expect(enviados).toEqual([]);
  });

  it('envía la tarjeta y el cupón y muestra el pago pendiente en texto', async () => {
    const enviados = apiDePago({});
    renderizarApp('/app/planes/17', cliente());
    const persona = userEvent.setup();

    await persona.type(await screen.findByLabelText('Tarjeta de prueba'), '4242 4242 4242 4242');
    await persona.type(screen.getByLabelText('Cupón (opcional)'), 'BIENVENIDA10');
    await persona.click(screen.getByRole('button', { name: 'Pagar de prueba' }));

    expect(await screen.findByText(/Tu pago está pendiente/)).toBeInTheDocument();
    expect(screen.getByText(/30,00/)).toBeInTheDocument();
    expect(enviados).toEqual([{ tarjeta: '4242 4242 4242 4242', cupon: 'BIENVENIDA10' }]);
  });

  it('al llegar el aviso pago_aprobado deja de estar pendiente y muestra el monto con descuento', async () => {
    let aprobado = false;
    apiDePago({ consultas: [() => ok(aprobado ? pago('aprobado') : pago('pendiente'))] });
    renderizarApp('/app/planes/17', cliente());
    expect(await screen.findByText(/Tu pago está pendiente/)).toBeInTheDocument();

    await waitFor(() => expect(SocketFalso.instancias.length).toBeGreaterThan(0));
    aprobado = true;
    act(() => {
      SocketFalso.ultimo().abrir();
      SocketFalso.ultimo().recibir({ tipo: 'pago_aprobado', id: 17, estado: 'pagada' });
    });

    expect(await screen.findByText('El pago fue aprobado y tu plan quedó habilitado.')).toBeInTheDocument();
    expect(screen.getByText(/27,00/)).toBeInTheDocument();
    expect(screen.queryByText(/Tu pago está pendiente/)).not.toBeInTheDocument();
  });

  it('si el aviso no llega, el pendiente se vuelve a consultar solo', async () => {
    apiDePago({ consultas: [() => ok(pago('pendiente')), () => ok(pago('aprobado'))] });
    renderizarApp('/app/planes/17', cliente());
    expect(await screen.findByText(/Tu pago está pendiente/)).toBeInTheDocument();
    expect(await screen.findByText('El pago fue aprobado y tu plan quedó habilitado.', {}, { timeout: 8000 })).toBeInTheDocument();
  }, 12_000);

  it('un pago rechazado lo explica y deja intentar otra vez', async () => {
    apiDePago({ consultas: [() => ok(pago('rechazado', { motivo: 'la tarjeta fue rechazada' }))] });
    renderizarApp('/app/planes/17', cliente());
    expect(await screen.findByText(/El pago fue rechazado: la tarjeta fue rechazada/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Pagar de prueba' })).toBeInTheDocument();
  });

  it('muestra la regla de la API cuando rechaza la tarjeta o ya hay un pago', async () => {
    apiDePago({ alPagar: () => falla(409, 'pago_en_curso') });
    renderizarApp('/app/planes/17', cliente());
    const persona = userEvent.setup();
    await persona.type(await screen.findByLabelText('Tarjeta de prueba'), '4000 0000 0000 0002');
    await persona.click(screen.getByRole('button', { name: 'Pagar de prueba' }));
    expect(await screen.findByText('Este plan ya tiene un pago pendiente o aprobado.')).toBeInTheDocument();
    expect(screen.queryByText(/detalle técnico/)).not.toBeInTheDocument();
  });

  it('un plan pagado muestra el pago aprobado y no el formulario', async () => {
    apiDePago({ estadoPlan: 'pagada', consultas: [() => ok(pago('aprobado'))] });
    renderizarApp('/app/planes/17', cliente());
    expect(await screen.findByText('El pago fue aprobado y tu plan quedó habilitado.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Pagar de prueba' })).not.toBeInTheDocument();
  });
});
