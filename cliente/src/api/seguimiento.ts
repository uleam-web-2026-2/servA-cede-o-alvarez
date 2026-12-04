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
export const listarObjetivos = (): Promise<Objetivo[]> => pedir<Objetivo[]>('/objetivos');
export const listarAlimentos = (): Promise<Alimento[]> => pedir<Alimento[]>('/alimentos');

export const listarConsumos = (): Promise<Consumo[]> => pedir<Consumo[]>('/consumos');
export const crearConsumo = (consumo: NuevoConsumo): Promise<Consumo> =>
  pedir<Consumo>('/consumos', { metodo: 'POST', cuerpo: consumo });

export const listarActividades = (): Promise<ActividadFisica[]> =>
  pedir<ActividadFisica[]>('/actividades-fisicas');
export const crearActividad = (actividad: NuevaActividad): Promise<ActividadFisica> =>
  pedir<ActividadFisica>('/actividades-fisicas', { metodo: 'POST', cuerpo: actividad });

export const listarPesos = (): Promise<RegistroPeso[]> => pedir<RegistroPeso[]>('/registros-peso');
export const crearPeso = (peso: NuevoPeso): Promise<RegistroPeso> =>
  pedir<RegistroPeso>('/registros-peso', { metodo: 'POST', cuerpo: peso });
