import { pedir } from './cliente-http';
import type {
  ActividadFisica,
  Alimento,
  Consumo,
  EstadoSalud,
  NuevaActividad,
  NuevoConsumo,
  NuevoObjetivo,
  NuevoPeso,
  Objetivo,
  RegistroPeso,
  SugerenciaConsumos,
  Usuario,
} from './tipos';

export const listarUsuarios = (): Promise<Usuario[]> => pedir<Usuario[]>('/usuarios');

/** Perfil de negocio de la cuenta autenticada. Responde 404 si la cuenta aún no tiene perfil. */
export const obtenerMiPerfil = (): Promise<Usuario> => pedir<Usuario>('/mi-perfil');
/** Comprobación de disponibilidad; no necesita sesión. */
export const obtenerSalud = (): Promise<EstadoSalud> => pedir<EstadoSalud>('/salud', { publica: true });

const conUsuario = (ruta: string, usuarioId?: number) => (usuarioId ? `${ruta}?usuario_id=${usuarioId}` : ruta);
export const listarObjetivos = (usuarioId?: number): Promise<Objetivo[]> => pedir<Objetivo[]>(conUsuario('/objetivos', usuarioId));
export const crearObjetivo = (objetivo: NuevoObjetivo): Promise<Objetivo> =>
  pedir<Objetivo>('/objetivos', { metodo: 'POST', cuerpo: objetivo });
export const actualizarObjetivo = (id: number, objetivo: NuevoObjetivo): Promise<Objetivo> =>
  pedir<Objetivo>(`/objetivos/${id}`, { metodo: 'PUT', cuerpo: objetivo });

export const listarAlimentos = (): Promise<Alimento[]> => pedir<Alimento[]>('/alimentos');

export const listarConsumos = (usuarioId?: number): Promise<Consumo[]> => pedir<Consumo[]>(conUsuario('/consumos', usuarioId));
export const crearConsumo = (consumo: NuevoConsumo): Promise<Consumo> =>
  pedir<Consumo>('/consumos', { metodo: 'POST', cuerpo: consumo });

/** El asistente con IA: convierte una frase en consumos sugeridos. No guarda nada. */
export const interpretarConsumo = (texto: string): Promise<SugerenciaConsumos> =>
  pedir<SugerenciaConsumos>('/consumos/interpretar', { metodo: 'POST', cuerpo: { texto } });

export const listarActividades = (usuarioId?: number): Promise<ActividadFisica[]> =>
  pedir<ActividadFisica[]>(conUsuario('/actividades-fisicas', usuarioId));
export const crearActividad = (actividad: NuevaActividad): Promise<ActividadFisica> =>
  pedir<ActividadFisica>('/actividades-fisicas', { metodo: 'POST', cuerpo: actividad });

export const listarPesos = (usuarioId?: number): Promise<RegistroPeso[]> => pedir<RegistroPeso[]>(conUsuario('/registros-peso', usuarioId));
export const crearPeso = (peso: NuevoPeso): Promise<RegistroPeso> =>
  pedir<RegistroPeso>('/registros-peso', { metodo: 'POST', cuerpo: peso });
