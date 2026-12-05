import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { CONSULTA_ALIMENTOS_MAS_CONSUMIDOS, CONSULTA_EMBUDO_POR_ORIGEN, CONSULTA_PLANES_POR_ESTADO } from '../api/reportes';
import { crearToken, listaVacia, renderizarApp, respuestaJson, simularApi } from './utilidades';

const DATOS: Record<string, unknown> = {
  PlanesPorEstado: {
    planesPorEstado: [
      { estado: 'solicitado', cantidad: 3 },
      { estado: 'en_revision', cantidad: 1 },
      { estado: 'activo', cantidad: 2 },
      { estado: 'pagada', cantidad: 1 },
      { estado: 'finalizado', cantidad: 0 },
    ],
  },
  AlimentosMasConsumidos: {
    alimentosMasConsumidos: [{ alimento: { id: '2', nombre: 'Banano' }, veces: 5, gramosTotales: 600, clientes: 2 }],
  },
  EmbudoPorOrigen: { embudoPorOrigen: [{ origen: 'tiktok', registrados: 4, pagaronConCupon: 1, conversion: 0.25 }] },
};

function apiDeReportes(conErrores = false) {
  const consultas: { query: string; variables?: Record<string, unknown> }[] = [];
  simularApi((ruta, init) => {
    if (ruta !== '/graphql') return listaVacia();
    const cuerpo = JSON.parse(String(init?.body)) as { query: string; variables?: Record<string, unknown> };
    consultas.push(cuerpo);
    if (conErrores) return respuestaJson({ errors: [{ message: 'max depth exceeded' }] });
    const operacion = /query (\w+)/.exec(cuerpo.query)?.[1] ?? '';
    return respuestaJson({ data: DATOS[operacion] });
  });
  return consultas;
}

describe('reportes por GraphQL', () => {
  it('el nutricionista ve los tres reportes y se envían las consultas de la hoja', async () => {
    const consultas = apiDeReportes();
    renderizarApp('/admin/reportes', { token: crearToken('nutricionista') });

    const estados = await screen.findByRole('list', { name: 'Cantidad de planes en cada estado' });
    expect(within(estados).getByText('Solicitado')).toBeInTheDocument();
    expect(within(estados).getAllByRole('listitem')).toHaveLength(5);
    expect(await screen.findByText('Banano')).toBeInTheDocument();
    expect(await screen.findByText('tiktok')).toBeInTheDocument();
    expect(screen.getByText(/25\s?%/)).toBeInTheDocument();

    const textos = consultas.map((c) => c.query);
    expect(textos).toEqual(expect.arrayContaining([CONSULTA_PLANES_POR_ESTADO, CONSULTA_ALIMENTOS_MAS_CONSUMIDOS, CONSULTA_EMBUDO_POR_ORIGEN]));
    expect(consultas.find((c) => c.query === CONSULTA_ALIMENTOS_MAS_CONSUMIDOS)?.variables).toEqual({ limite: 5 });
  });

  it('cambiar cuántos alimentos mostrar vuelve a consultar con el nuevo límite', async () => {
    const consultas = apiDeReportes();
    renderizarApp('/admin/reportes', { token: crearToken('nutricionista') });
    await screen.findByText('Banano');
    await userEvent.setup().selectOptions(screen.getByLabelText('Mostrar'), '10');
    await screen.findByText('Banano');
    expect(consultas.some((c) => c.query === CONSULTA_ALIMENTOS_MAS_CONSUMIDOS && c.variables?.limite === 10)).toBe(true);
  });

  it('si GraphQL responde con errors, lo explica sin el detalle técnico', async () => {
    apiDeReportes(true);
    renderizarApp('/admin/reportes', { token: crearToken('nutricionista') });
    expect(await screen.findByText('No pudimos cargar los planes por estado')).toBeInTheDocument();
    expect(screen.queryByText(/max depth/)).not.toBeInTheDocument();
  });

  it('un cliente no entra a los reportes ni los pide', async () => {
    const consultas = apiDeReportes();
    renderizarApp('/admin/reportes', { token: crearToken('cliente') });
    expect(await screen.findByRole('heading', { name: 'No tienes permiso para ver esta pantalla' })).toBeInTheDocument();
    expect(consultas).toEqual([]);
  });

  it('el nutricionista tiene el enlace a los reportes en la navegación', async () => {
    apiDeReportes();
    renderizarApp('/admin', { token: crearToken('nutricionista') });
    const enlaces = await screen.findAllByRole('link', { name: /Reportes/ });
    expect(enlaces[0]).toHaveAttribute('href', '/admin/reportes');
  });
});
