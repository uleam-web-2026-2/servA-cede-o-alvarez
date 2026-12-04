import { pedir } from './cliente-http';
import type {
  ActividadFisica,
  Alimento,
  Consumo,
  NuevaActividad,
  NuevoConsumo,
  NuevoPeso,
  Objetivo,
  RegistroPeso,
  Usuario,
} from './tipos';

export const listarUsuarios = (): Promise<Usuario[]> => pedir<Usuario[]>('/usuarios');
const conUsuario = (ruta: string, usuarioId?: number) => (usuarioId ? `${ruta}?usuario_id=${usuarioId}` : ruta);
export const listarObjetivos = (usuarioId?: number): Promise<Objetivo[]> => pedir<Objetivo[]>(conUsuario('/objetivos', usuarioId));
export const listarAlimentos = (): Promise<Alimento[]> => pedir<Alimento[]>('/alimentos');

export const listarConsumos = (usuarioId?: number): Promise<Consumo[]> => pedir<Consumo[]>(conUsuario('/consumos', usuarioId));
export const crearConsumo = (consumo: NuevoConsumo): Promise<Consumo> =>
  pedir<Consumo>('/consumos', { metodo: 'POST', cuerpo: consumo });

export const listarActividades = (usuarioId?: number): Promise<ActividadFisica[]> =>
  pedir<ActividadFisica[]>(conUsuario('/actividades-fisicas', usuarioId));
export const crearActividad = (actividad: NuevaActividad): Promise<ActividadFisica> =>
  pedir<ActividadFisica>('/actividades-fisicas', { metodo: 'POST', cuerpo: actividad });

export const listarPesos = (usuarioId?: number): Promise<RegistroPeso[]> => pedir<RegistroPeso[]>(conUsuario('/registros-peso', usuarioId));
export const crearPeso = (peso: NuevoPeso): Promise<RegistroPeso> =>
  pedir<RegistroPeso>('/registros-peso', { metodo: 'POST', cuerpo: peso });
