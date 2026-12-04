import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { Comida, DetalleComida, Objetivo } from '../api/tipos';
import { crearToken, listaVacia, renderizarApp, respuestaJson, simularApi } from './utilidades';

// Todas las llamadas a la API pasan por fetch simulado: Vitest no toca el servidor.

const ok = (datos: unknown, estado = 200) => respuestaJson({ ok: true, datos }, estado);
const falla = (estado: number, codigo: string, mensaje = 'detalle técnico del servidor') =>
  respuestaJson({ ok: false, error: { codigo, mensaje } }, estado);

const USUARIOS = [
  { id: 2, nombre: 'Cliente Demo', correo: 'cliente.demo@example.com', rol: 'cliente' },
  { id: 3, nombre: 'Nutricionista Demo', correo: 'nutricionista.demo@example.com', rol: 'nutricionista' },
];
const ALIMENTOS = [
  { id: 3, nombre: 'Arroz integral', porcion_base_g: 100, calorias_kcal: 111, proteinas_g: 2.6, carbohidratos_g: 23, grasas_g: 0.9 },
  { id: 4, nombre: 'Pechuga de pollo', porcion_base_g: 100, calorias_kcal: 165, proteinas_g: 31, carbohidratos_g: 0, grasas_g: 3.6 },
];
const PLAN = {
  ID: 5,
  UsuarioClienteID: 2,
  Nombre: 'Plan semanal',
  CaloriasDiarias: 1600,
  Estado: 'en_revision',
  Creado: '2026-12-03T10:00:00Z',
  Dueno: 'cliente_demo',
};
const AVENA: Comida = { id: 7, plan_id: 5, dia_plan: 1, momento: 'desayuno', nombre: 'Avena con fruta' };

interface Llamada {
  metodo: string;
  ruta: string;
  cuerpo: unknown;
}

/** API de mentira con estado: guarda lo que recibe y responde como la real. */
function apiDelPlan(inicial: { comidas?: Comida[]; detalles?: DetalleComida[]; alimentos?: () => Response } = {}) {
  let comidas = [...(inicial.comidas ?? [])];
  let detalles = [...(inicial.detalles ?? [])];
  const llamadas: Llamada[] = [];

  simularApi((ruta, init) => {
    const metodo = init?.method ?? 'GET';
    const cuerpo = init?.body ? JSON.parse(String(init.body)) : undefined;
    llamadas.push({ metodo, ruta, cuerpo });

    if (ruta === '/planes/5') return ok(PLAN);
    if (ruta === '/alimentos') return inicial.alimentos ? inicial.alimentos() : ok(ALIMENTOS);
    if (ruta === '/planes-alimenticios/5/comidas') {
      if (metodo === 'POST') {
        const nueva = { id: 20 + comidas.length, plan_id: 5, ...cuerpo };
        comidas.push(nueva);
        return ok(nueva, 201);
      }
      return ok(comidas);
    }
    const comida = ruta.match(/^\/comidas\/(\d+)$/);
    if (comida) {
      const id = Number(comida[1]);
      if (metodo === 'PUT') {
        comidas = comidas.map((c) => (c.id === id ? { ...c, ...cuerpo } : c));
        return ok(comidas.find((c) => c.id === id));
      }
      if (metodo === 'DELETE') {
        comidas = comidas.filter((c) => c.id !== id);
        return ok({ mensaje: 'comida eliminada' });
      }
    }
    if (ruta === '/comidas/7/detalles') {
      if (metodo === 'POST') {
        const nuevo = { id: 30 + detalles.length, comida_id: 7, ...cuerpo };
        detalles.push(nuevo);
        return ok(nuevo, 201);
      }
      return ok(detalles);
    }
    const detalle = ruta.match(/^\/detalles-comida\/(\d+)$/);
    if (detalle && metodo === 'DELETE') {
      detalles = detalles.filter((d) => d.id !== Number(detalle[1]));
      return ok({ mensaje: 'detalle eliminado' });
    }
    return listaVacia();
  });
  return llamadas;
}

const nutricionista = () => ({ token: crearToken('nutricionista') });

describe('objetivos del cliente (seguimiento del nutricionista)', () => {
  function apiDeSeguimiento(respuestaCrear?: () => Response) {
    let objetivos: Objetivo[] = [];
    const llamadas: Llamada[] = [];
    simularApi((ruta, init) => {
      const metodo = init?.method ?? 'GET';
      const cuerpo = init?.body ? JSON.parse(String(init.body)) : undefined;
      llamadas.push({ metodo, ruta, cuerpo });
      if (ruta === '/usuarios') return ok(USUARIOS);
      if (ruta === '/objetivos' && metodo === 'POST') {
        if (respuestaCrear) return respuestaCrear();
        const nuevo = { id: 1, ...cuerpo };
        objetivos = [nuevo];
        return ok(nuevo, 201);
      }
      if (ruta === '/objetivos?usuario_id=2') return ok(objetivos);
      return listaVacia();
    });
    return llamadas;
  }

  async function llenarObjetivo() {
    const persona = userEvent.setup();
    await persona.click(await screen.findByRole('button', { name: 'Nuevo objetivo' }));
    await persona.type(screen.getByLabelText('Peso meta'), '70');
    await persona.type(screen.getByLabelText('Calorías diarias'), '1800');
    fireEvent.change(screen.getByLabelText('Fecha de inicio'), { target: { value: '2026-12-04' } });
    fireEvent.change(screen.getByLabelText('Fecha objetivo (opcional)'), { target: { value: '2027-02-01' } });
    await persona.click(screen.getByRole('button', { name: 'Crear objetivo' }));
  }

  it('1. el nutricionista crea un objetivo para el cliente elegido', async () => {
    const llamadas = apiDeSeguimiento();
    renderizarApp('/admin/seguimiento?usuario=2', nutricionista());
    expect(await screen.findByText('Este cliente no tiene objetivos registrados.')).toBeInTheDocument();

    await llenarObjetivo();

    expect(await screen.findByText('Objetivo creado para Cliente Demo')).toBeInTheDocument();
    expect(llamadas.find((l) => l.metodo === 'POST')?.cuerpo).toEqual({
      usuario_id: 2,
      peso_meta_kg: 70,
      calorias_diarias_meta: 1800,
      fecha_inicio: '2026-12-04T00:00:00Z',
      fecha_objetivo: '2027-02-01T00:00:00Z',
    });
    expect(await screen.findByText(/meta 70 kg/)).toBeInTheDocument();
  });

  it('valida antes de enviar: la fecha objetivo no puede ser anterior al inicio', async () => {
    const llamadas = apiDeSeguimiento();
    renderizarApp('/admin/seguimiento?usuario=2', nutricionista());
    const persona = userEvent.setup();
    await persona.click(await screen.findByRole('button', { name: 'Nuevo objetivo' }));
    await persona.type(screen.getByLabelText('Peso meta'), '70');
    await persona.type(screen.getByLabelText('Calorías diarias'), '900');
    await persona.click(screen.getByRole('button', { name: 'Crear objetivo' }));
    expect(await screen.findByText('Las calorías diarias deben ser al menos 1200 kcal.')).toBeInTheDocument();

    const calorias = screen.getByLabelText('Calorías diarias');
    await persona.clear(calorias);
    await persona.type(calorias, '1800');
    fireEvent.change(screen.getByLabelText('Fecha de inicio'), { target: { value: '2026-12-04' } });
    fireEvent.change(screen.getByLabelText('Fecha objetivo (opcional)'), { target: { value: '2026-11-01' } });
    await persona.click(screen.getByRole('button', { name: 'Crear objetivo' }));
    expect(await screen.findByText('La fecha objetivo no puede ser anterior a la fecha de inicio.')).toBeInTheDocument();
    expect(llamadas.some((l) => l.metodo === 'POST')).toBe(false);
  });

  it('2. un cliente no puede entrar a crear objetivos y, si la API responde 403, se explica', async () => {
    const llamadas = apiDeSeguimiento();
    renderizarApp('/admin/seguimiento?usuario=2', { token: crearToken('cliente') });
    expect(await screen.findByRole('heading', { name: 'No tienes permiso para ver esta pantalla' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Nuevo objetivo' })).not.toBeInTheDocument();
    expect(llamadas.some((l) => l.ruta.startsWith('/objetivos'))).toBe(false);
  });

  it('2b. si la API rechaza con 403, muestra permiso insuficiente sin detalles técnicos', async () => {
    apiDeSeguimiento(() => falla(403, 'prohibido', 'no tiene permiso para consultar este recurso'));
    renderizarApp('/admin/seguimiento?usuario=2', nutricionista());
    await llenarObjetivo();
    expect(await screen.findByText('No tienes permiso para hacer esta acción.')).toBeInTheDocument();
    expect(screen.queryByText(/no tiene permiso para consultar/)).not.toBeInTheDocument();
  });

  it('9. pide cada lista ya filtrada con ?usuario_id del cliente elegido', async () => {
    const llamadas = apiDeSeguimiento();
    renderizarApp('/admin/seguimiento?usuario=2', nutricionista());
    await screen.findByRole('heading', { level: 1, name: 'Seguimiento de Cliente Demo' });

    await waitFor(() => {
      const rutas = llamadas.map((l) => l.ruta);
      expect(rutas).toEqual(
        expect.arrayContaining([
          '/objetivos?usuario_id=2',
          '/consumos?usuario_id=2',
          '/actividades-fisicas?usuario_id=2',
          '/registros-peso?usuario_id=2',
        ]),
      );
    });
    const sinFiltro = llamadas.filter((l) => ['/objetivos', '/consumos', '/actividades-fisicas', '/registros-peso'].includes(l.ruta));
    expect(sinFiltro).toEqual([]);
  });
});

describe('menú del plan (editor de comidas del nutricionista)', () => {
  it('3. crea una comida con día, momento y nombre', async () => {
    const llamadas = apiDelPlan();
    renderizarApp('/admin/planes/5', nutricionista());
    const persona = userEvent.setup();

    await persona.click(await screen.findByRole('button', { name: 'Agregar comida' }));
    await persona.selectOptions(screen.getByLabelText('Momento'), 'almuerzo');
    await persona.type(screen.getByLabelText('Nombre de la comida'), 'Pechuga de pollo con arroz');
    await persona.click(screen.getByRole('button', { name: 'Agregar comida' }));

    expect(await screen.findByText('Pechuga de pollo con arroz')).toBeInTheDocument();
    expect(llamadas.find((l) => l.metodo === 'POST')).toEqual({
      metodo: 'POST',
      ruta: '/planes-alimenticios/5/comidas',
      cuerpo: { dia_plan: 1, momento: 'almuerzo', nombre: 'Pechuga de pollo con arroz' },
    });
    expect(screen.getByText('Comida agregada al día 1')).toBeInTheDocument();
  });

  it('valida la comida antes de enviarla', async () => {
    const llamadas = apiDelPlan();
    renderizarApp('/admin/planes/5', nutricionista());
    const persona = userEvent.setup();
    await persona.click(await screen.findByRole('button', { name: 'Agregar comida' }));
    await persona.click(screen.getByRole('button', { name: 'Agregar comida' }));
    expect(await screen.findByText('Elige el momento del día.')).toBeInTheDocument();
    expect(screen.getByText('Escribe el nombre de la comida.')).toBeInTheDocument();
    expect(llamadas.some((l) => l.metodo === 'POST')).toBe(false);
  });

  it('4. edita una comida existente', async () => {
    const llamadas = apiDelPlan({ comidas: [AVENA] });
    renderizarApp('/admin/planes/5', nutricionista());
    const persona = userEvent.setup();

    await persona.click(await screen.findByRole('button', { name: 'Editar Avena con fruta' }));
    const nombre = screen.getByLabelText('Nombre de la comida');
    await persona.clear(nombre);
    await persona.type(nombre, 'Avena con manzana');
    await persona.click(screen.getByRole('button', { name: 'Guardar comida' }));

    expect(await screen.findByText('Avena con manzana')).toBeInTheDocument();
    expect(llamadas.find((l) => l.metodo === 'PUT')).toEqual({
      metodo: 'PUT',
      ruta: '/comidas/7',
      cuerpo: { dia_plan: 1, momento: 'desayuno', nombre: 'Avena con manzana' },
    });
  });

  it('5. elimina una comida solo después de confirmar', async () => {
    const llamadas = apiDelPlan({ comidas: [AVENA] });
    renderizarApp('/admin/planes/5', nutricionista());
    const persona = userEvent.setup();

    await persona.click(await screen.findByRole('button', { name: 'Eliminar Avena con fruta' }));
    const dialogo = screen.getByRole('dialog', { name: '¿Eliminar esta comida?' });
    expect(llamadas.some((l) => l.metodo === 'DELETE')).toBe(false);
    await persona.click(within(dialogo).getByRole('button', { name: 'Eliminar comida' }));

    expect(await screen.findByText('Este plan todavía no tiene comidas')).toBeInTheDocument();
    expect(llamadas.find((l) => l.metodo === 'DELETE')?.ruta).toBe('/comidas/7');
  });

  it('6. agrega un alimento real del catálogo a la comida', async () => {
    const llamadas = apiDelPlan({ comidas: [AVENA] });
    renderizarApp('/admin/planes/5', nutricionista());
    const persona = userEvent.setup();

    await persona.click(await screen.findByRole('button', { name: 'Ver alimentos' }));
    await screen.findByText('Esta comida todavía no tiene alimentos.');
    await persona.selectOptions(screen.getByLabelText('Alimento'), '3');
    await persona.type(screen.getByLabelText('Cantidad'), '150');
    await persona.click(screen.getByRole('button', { name: 'Agregar alimento' }));

    const lista = await screen.findByRole('list', { name: 'Alimentos de Avena con fruta' });
    expect(within(lista).getByText('Arroz integral')).toBeInTheDocument();
    expect(within(lista).getByText('150 g')).toBeInTheDocument();
    expect(llamadas.find((l) => l.metodo === 'POST')).toEqual({
      metodo: 'POST',
      ruta: '/comidas/7/detalles',
      cuerpo: { alimento_id: 3, cantidad_g: 150 },
    });
    // El alimento que ya está en la comida no se ofrece otra vez.
    expect(within(screen.getByLabelText('Alimento')).queryByRole('option', { name: /Arroz integral/ })).not.toBeInTheDocument();
  });

  it('7. quita un alimento de la comida después de confirmar', async () => {
    const llamadas = apiDelPlan({ comidas: [AVENA], detalles: [{ id: 11, comida_id: 7, alimento_id: 3, cantidad_g: 150 }] });
    renderizarApp('/admin/planes/5', nutricionista());
    const persona = userEvent.setup();

    await persona.click(await screen.findByRole('button', { name: 'Ver alimentos' }));
    await persona.click(await screen.findByRole('button', { name: 'Quitar Arroz integral' }));
    await persona.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Quitar alimento' }));

    expect(await screen.findByText('Esta comida todavía no tiene alimentos.')).toBeInTheDocument();
    expect(llamadas.find((l) => l.metodo === 'DELETE')?.ruta).toBe('/detalles-comida/11');
  });

  it('8. si falla el catálogo, lo dice, no inventa nombres y permite reintentar', async () => {
    let intentos = 0;
    apiDelPlan({
      comidas: [AVENA],
      detalles: [{ id: 11, comida_id: 7, alimento_id: 3, cantidad_g: 150 }],
      alimentos: () => {
        intentos += 1;
        return intentos === 1 ? falla(500, 'error_base') : ok(ALIMENTOS);
      },
    });
    renderizarApp('/admin/planes/5', nutricionista());
    const persona = userEvent.setup();

    await persona.click(await screen.findByRole('button', { name: 'Ver alimentos' }));
    expect(await screen.findByText('No pudimos cargar el catálogo de alimentos')).toBeInTheDocument();
    expect(screen.queryByText(/Alimento sin nombre/)).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Agregar alimento' })).not.toBeInTheDocument();

    await persona.click(screen.getByRole('button', { name: 'Reintentar' }));
    expect(await screen.findByText('Arroz integral')).toBeInTheDocument();
  });

  it('muestra la regla de negocio cuando la API responde 422', async () => {
    simularApi((ruta, init) => {
      if (ruta === '/planes/5') return ok(PLAN);
      if (ruta === '/alimentos') return ok(ALIMENTOS);
      if (ruta === '/planes-alimenticios/5/comidas') return ok([AVENA]);
      if (ruta === '/comidas/7/detalles' && init?.method === 'POST') return falla(422, 'alimento_repetido');
      return listaVacia();
    });
    renderizarApp('/admin/planes/5', nutricionista());
    const persona = userEvent.setup();
    await persona.click(await screen.findByRole('button', { name: 'Ver alimentos' }));
    await persona.selectOptions(await screen.findByLabelText('Alimento'), '4');
    await persona.type(screen.getByLabelText('Cantidad'), '120');
    await persona.click(screen.getByRole('button', { name: 'Agregar alimento' }));
    expect(await screen.findByText(/Ese alimento ya está en esta comida/)).toBeInTheDocument();
  });
});

describe('planes registrados por el nutricionista', () => {
  it('10. el plan se envía con UsuarioClienteID del cliente elegido y nunca con la cuenta propia', async () => {
    const llamadas: Llamada[] = [];
    simularApi((ruta, init) => {
      const metodo = init?.method ?? 'GET';
      const cuerpo = init?.body ? JSON.parse(String(init.body)) : undefined;
      llamadas.push({ metodo, ruta, cuerpo });
      if (ruta === '/usuarios') return ok(USUARIOS);
      if (ruta === '/planes' && metodo === 'POST') {
        return ok({ ID: 9, UsuarioClienteID: 2, Dueno: 'cliente_demo', Estado: 'solicitado', Creado: '2026-12-04T12:00:00Z', ...cuerpo }, 201);
      }
      if (ruta === '/planes/9') {
        return ok({ ID: 9, UsuarioClienteID: 2, Dueno: 'cliente_demo', Estado: 'solicitado', Creado: '2026-12-04T12:00:00Z', Nombre: 'Plan personalizado', CaloriasDiarias: 1800 });
      }
      return listaVacia();
    });
    const { cliente } = renderizarApp('/admin/planes', nutricionista());
    const invalidar = vi.spyOn(cliente, 'invalidateQueries');
    const persona = userEvent.setup();

    await persona.click(await screen.findByRole('button', { name: 'Registrar plan para un cliente' }));
    await persona.selectOptions(await screen.findByLabelText('Cliente'), '2');
    expect(screen.getByText('El plan quedará asignado a Cliente Demo, no a tu cuenta. Le llegará en «Mis planes».')).toBeInTheDocument();
    await persona.type(screen.getByLabelText('Nombre del plan'), 'Plan personalizado');
    await persona.type(screen.getByLabelText('Calorías diarias'), '1800');
    await persona.click(screen.getByRole('button', { name: 'Registrar plan' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'Plan personalizado' })).toBeInTheDocument();
    expect(llamadas.find((l) => l.metodo === 'POST')?.cuerpo).toEqual({
      UsuarioClienteID: 2,
      Nombre: 'Plan personalizado',
      CaloriasDiarias: 1800,
    });
    expect(invalidar).toHaveBeenCalledWith({ queryKey: ['planes'] });
  });

  it('el cliente no ve la acción de registrar planes para otros', async () => {
    simularApi(() => listaVacia());
    renderizarApp('/app/planes', { token: crearToken('cliente') });
    await screen.findByText('Todavía no tienes planes');
    expect(screen.queryByRole('button', { name: 'Registrar plan para un cliente' })).not.toBeInTheDocument();
  });
});

describe('11. estados de carga, vacío y error del menú', () => {
  it('muestra la carga y después el estado vacío', async () => {
    let soltar: (r: Response) => void = () => {};
    simularApi((ruta) => {
      if (ruta === '/planes/5') return ok(PLAN);
      if (ruta === '/planes-alimenticios/5/comidas') return new Promise<Response>((resolver) => (soltar = resolver));
      return listaVacia();
    });
    renderizarApp('/admin/planes/5', nutricionista());

    expect(await screen.findByText('Cargando las comidas del plan…')).toBeInTheDocument();
    soltar(ok([]));
    expect(await screen.findByText('Este plan todavía no tiene comidas')).toBeInTheDocument();
  });

  it('muestra un error comprensible con reintento', async () => {
    simularApi((ruta) => {
      if (ruta === '/planes/5') return ok(PLAN);
      if (ruta === '/planes-alimenticios/5/comidas') return falla(500, 'error_base');
      return listaVacia();
    });
    renderizarApp('/admin/planes/5', nutricionista());
    expect(await screen.findByText('No pudimos cargar las comidas del plan')).toBeInTheDocument();
    expect(screen.getByText(/El servidor tuvo un problema/)).toBeInTheDocument();
    expect(screen.queryByText(/detalle técnico del servidor/)).not.toBeInTheDocument();
  });
});

describe('12. invalidación de consultas después de guardar', () => {
  it('crear una comida y un alimento refresca sus listas', async () => {
    apiDelPlan({ comidas: [AVENA] });
    const { cliente } = renderizarApp('/admin/planes/5', nutricionista());
    const invalidar = vi.spyOn(cliente, 'invalidateQueries');
    const persona = userEvent.setup();

    await persona.click(await screen.findByRole('button', { name: 'Agregar comida' }));
    await persona.selectOptions(screen.getByLabelText('Momento'), 'cena');
    await persona.type(screen.getByLabelText('Nombre de la comida'), 'Sopa de verduras');
    await persona.click(screen.getByRole('button', { name: 'Agregar comida' }));
    await waitFor(() => expect(invalidar).toHaveBeenCalledWith({ queryKey: ['comidas', 5] }));

    await screen.findByText('Sopa de verduras');
    const avena = screen.getByRole('article', { name: 'Desayuno: Avena con fruta' });
    await persona.click(within(avena).getByRole('button', { name: 'Ver alimentos' }));
    await persona.selectOptions(await screen.findByLabelText('Alimento'), '4');
    await persona.type(screen.getByLabelText('Cantidad'), '120');
    await persona.click(screen.getByRole('button', { name: 'Agregar alimento' }));
    await waitFor(() => expect(invalidar).toHaveBeenCalledWith({ queryKey: ['detalles-comida', 7] }));
  });

  it('crear un objetivo refresca solo los objetivos de ese cliente', async () => {
    simularApi((ruta, init) => {
      if (ruta === '/usuarios') return ok(USUARIOS);
      if (ruta === '/objetivos' && init?.method === 'POST') return ok({ id: 1, usuario_id: 2 }, 201);
      return listaVacia();
    });
    const { cliente } = renderizarApp('/admin/seguimiento?usuario=2', nutricionista());
    const invalidar = vi.spyOn(cliente, 'invalidateQueries');
    const persona = userEvent.setup();
    await persona.click(await screen.findByRole('button', { name: 'Nuevo objetivo' }));
    await persona.type(screen.getByLabelText('Peso meta'), '68');
    await persona.type(screen.getByLabelText('Calorías diarias'), '1700');
    await persona.click(screen.getByRole('button', { name: 'Crear objetivo' }));
    await waitFor(() => expect(invalidar).toHaveBeenCalledWith({ queryKey: ['objetivos', 2] }));
  });
});

describe('perfil de la cuenta', () => {
  it('muestra nombre, correo y rol reales de /mi-perfil', async () => {
    simularApi((ruta) =>
      ruta === '/mi-perfil' ? ok({ id: 2, nombre: 'Cliente Demo', correo: 'cliente.demo@example.com', rol: 'cliente' }) : listaVacia(),
    );
    renderizarApp('/app', { token: crearToken('cliente') });
    expect(await screen.findByText('cliente.demo@example.com')).toBeInTheDocument();
    expect(await screen.findByRole('heading', { level: 1, name: 'Hola, Cliente Demo' })).toBeInTheDocument();
  });

  it('explica qué hacer si la cuenta todavía no tiene perfil', async () => {
    simularApi((ruta) => (ruta === '/mi-perfil' ? falla(404, 'no_encontrado', 'el recurso no existe') : listaVacia()));
    renderizarApp('/app', { token: crearToken('cliente') });
    expect(await screen.findByText(/Tu cuenta todavía no tiene un perfil de cliente/)).toBeInTheDocument();
  });
});
