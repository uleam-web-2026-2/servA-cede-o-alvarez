import { pedir } from './cliente-http';
import type {
  CambiosPlan,
  Comida,
  DetalleComida,
  EstadoPlan,
  FichaCliente,
  NuevaComida,
  NuevoDetalleComida,
  NuevoPago,
  Pago,
  NuevoPlan,
  NuevoPlanParaCliente,
  Plan,
  PlanAlimenticio,
} from './tipos';

export function listarPlanes(estado?: EstadoPlan): Promise<Plan[]> {
  const consulta = estado ? `?estado=${encodeURIComponent(estado)}` : '';
  return pedir<Plan[]>(`/planes${consulta}`);
}

export function verPlan(id: number): Promise<Plan> {
  return pedir<Plan>(`/planes/${id}`);
}

/** El cliente envía NuevoPlan; el nutricionista, NuevoPlanParaCliente con el perfil del cliente. */
export function crearPlan(plan: NuevoPlan | NuevoPlanParaCliente): Promise<Plan> {
  return pedir<Plan>('/planes', { metodo: 'POST', cuerpo: plan });
}

export function actualizarPlan(id: number, cambios: CambiosPlan): Promise<Plan> {
  return pedir<Plan>(`/planes/${id}`, { metodo: 'PUT', cuerpo: cambios });
}

export function cambiarEstadoPlan(id: number, estado: EstadoPlan): Promise<Plan> {
  return pedir<Plan>(`/planes/${id}`, { metodo: 'PATCH', cuerpo: { Estado: estado } });
}

export function borrarPlan(id: number): Promise<{ mensaje: string }> {
  return pedir<{ mensaje: string }>(`/planes/${id}`, { metodo: 'DELETE' });
}

/** Fichas históricas de clientes con sus planes. Solo para el nutricionista. */
export function listarFichasClientes(): Promise<FichaCliente[]> {
  return pedir<FichaCliente[]>('/clientes');
}

/** Para el cliente devuelve solo sus planes; para el nutricionista, todos los vinculados a un perfil. */
export function listarPlanesAlimenticios(): Promise<PlanAlimenticio[]> {
  return pedir<PlanAlimenticio[]>('/planes-alimenticios');
}

export function listarComidas(planId: number): Promise<Comida[]> {
  return pedir<Comida[]>(`/planes-alimenticios/${planId}/comidas`);
}

export function listarDetallesComida(comidaId: number): Promise<DetalleComida[]> {
  return pedir<DetalleComida[]>(`/comidas/${comidaId}/detalles`);
}

export function crearComida(planId: number, comida: NuevaComida): Promise<Comida> {
  return pedir<Comida>(`/planes-alimenticios/${planId}/comidas`, { metodo: 'POST', cuerpo: comida });
}

export function actualizarComida(id: number, comida: NuevaComida): Promise<Comida> {
  return pedir<Comida>(`/comidas/${id}`, { metodo: 'PUT', cuerpo: comida });
}

export function borrarComida(id: number): Promise<{ mensaje: string }> {
  return pedir<{ mensaje: string }>(`/comidas/${id}`, { metodo: 'DELETE' });
}

export function crearDetalleComida(comidaId: number, detalle: NuevoDetalleComida): Promise<DetalleComida> {
  return pedir<DetalleComida>(`/comidas/${comidaId}/detalles`, { metodo: 'POST', cuerpo: detalle });
}

export function actualizarDetalleComida(id: number, detalle: NuevoDetalleComida): Promise<DetalleComida> {
  return pedir<DetalleComida>(`/detalles-comida/${id}`, { metodo: 'PUT', cuerpo: detalle });
}

export function borrarDetalleComida(id: number): Promise<{ mensaje: string }> {
  return pedir<{ mensaje: string }>(`/detalles-comida/${id}`, { metodo: 'DELETE' });
}

export function pagarPlan(id: number, pago: NuevoPago): Promise<Pago> {
  return pedir<Pago>(`/planes/${id}/pago`, { metodo: 'POST', cuerpo: pago });
}

export function verPagoPlan(id: number): Promise<Pago> {
  return pedir<Pago>(`/planes/${id}/pago`);
}

/** El nutricionista confirma el pago: en efectivo sin comprobante; con DeUna, con el número de comprobante. */
export function confirmarPagoPlan(id: number, comprobante?: string): Promise<Pago> {
  return pedir<Pago>(`/planes/${id}/pago/confirmar`, { metodo: 'POST', cuerpo: comprobante ? { comprobante } : {} });
}
