import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { crearToken, listaVacia, renderizarApp, respuestaJson, simularApi } from './utilidades';

const ok = (datos: unknown, estado = 200) => respuestaJson({ ok: true, datos }, estado);
const falla = (estado: number, codigo: string) =>
  respuestaJson({ ok: false, error: { codigo, mensaje: 'gemini: respondió 400: API key not valid' } }, estado);

const ALIMENTOS = [
  { id: 1, nombre: 'Avena', porcion_base_g: 100, calorias_kcal: 389, proteinas_g: 16.9, carbohidratos_g: 66.3, grasas_g: 6.9 },
  { id: 2, nombre: 'Banano', porcion_base_g: 100, calorias_kcal: 89, proteinas_g: 1.1, carbohidratos_g: 22.8, grasas_g: 0.3 },
];
const SUGERENCIA = {
  consumos: [
    { alimento_id: 1, nombre: 'Avena', cantidad_g: 40 },
    { alimento_id: 2, nombre: 'Banano', cantidad_g: 120 },
  ],
};

function apiDelAsistente(alInterpretar: () => Response = () => ok(SUGERENCIA)) {
  const enviados: { ruta: string; cuerpo: unknown }[] = [];
  simularApi((ruta, init) => {
    const cuerpo = init?.body ? JSON.parse(String(init.body)) : undefined;
    if (init?.method === 'POST') enviados.push({ ruta, cuerpo });
    if (ruta === '/alimentos') return ok(ALIMENTOS);
    if (ruta === '/consumos/interpretar') return alInterpretar();
    if (ruta === '/consumos' && init?.method === 'POST') return ok({ id: 9, usuario_id: 1, ...cuerpo }, 201);
    return listaVacia();
  });
  return enviados;
}

async function interpretar(frase: string) {
  const persona = userEvent.setup();
  await persona.type(await screen.findByLabelText('¿Qué comiste?'), frase);
  await persona.click(screen.getByRole('button', { name: 'Interpretar frase' }));
  return persona;
}

describe('asistente de consumos con IA', () => {
  it('envía solo la frase y muestra la sugerencia para revisarla', async () => {
    const enviados = apiDelAsistente();
    renderizarApp('/app/consumos', { token: crearToken('cliente') });
    await interpretar('desayuné avena con un banano');

    expect(await screen.findByText('Avena · 40 g')).toBeInTheDocument();
    expect(screen.getByText('Banano · 120 g')).toBeInTheDocument();
    expect(enviados).toEqual([{ ruta: '/consumos/interpretar', cuerpo: { texto: 'desayuné avena con un banano' } }]);
  });

  it('registra los consumos sugeridos solo cuando la persona confirma', async () => {
    const enviados = apiDelAsistente();
    renderizarApp('/app/consumos', { token: crearToken('cliente') });
    const persona = await interpretar('desayuné avena con un banano');
    await persona.click(await screen.findByRole('button', { name: 'Registrar los 2 consumos' }));

    expect(await screen.findByText('2 consumos registrados')).toBeInTheDocument();
    const guardados = enviados.filter((e) => e.ruta === '/consumos');
    expect(guardados.map((e) => e.cuerpo)).toEqual([
      expect.objectContaining({ alimento_id: 1, cantidad_g: 40 }),
      expect.objectContaining({ alimento_id: 2, cantidad_g: 120 }),
    ]);
  });

  it('lleva una sugerencia al formulario para ajustarla a mano', async () => {
    apiDelAsistente();
    renderizarApp('/app/consumos', { token: crearToken('cliente') });
    const persona = await interpretar('un banano');
    await persona.click(await screen.findByRole('button', { name: 'Llevar Banano al formulario' }));

    await waitFor(() => expect(screen.getByLabelText('Alimento')).toHaveValue('2'));
    expect(screen.getByLabelText('Cantidad')).toHaveValue(120);
  });

  it.each([
    [503, 'ia_no_disponible', 'El asistente no está disponible en este momento. Puedes registrar el consumo a mano.'],
    [429, 'limite_ia', 'Usaste el asistente muchas veces en la última hora. Puedes seguir registrando tus consumos a mano.'],
    [422, 'frase_no_entendida', 'Tu frase no tiene un alimento del catálogo. Intenta de nuevo con algo como «desayuné dos huevos y un banano».'],
  ])('con %i muestra un mensaje para la persona, sin el detalle técnico', async (estado, codigo, mensaje) => {
    apiDelAsistente(() => falla(estado, codigo));
    renderizarApp('/app/consumos', { token: crearToken('cliente') });
    await interpretar('hola, ¿qué tal?');

    expect(await screen.findByText(mensaje)).toBeInTheDocument();
    expect(screen.queryByText(/API key/)).not.toBeInTheDocument();
    // El formulario manual sigue disponible.
    expect(screen.getByRole('button', { name: 'Registrar consumo' })).toBeEnabled();
  });
});
