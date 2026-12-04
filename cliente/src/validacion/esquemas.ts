import { z } from 'zod';
import { MOMENTOS_COMIDA } from '../api/tipos';

// Las mismas reglas que valida la API, para avisar antes de enviar.

const fechaPasada = (campo: string) =>
  z
    .string()
    .min(1, `Indica ${campo}.`)
    .refine((valor) => !Number.isNaN(new Date(valor).getTime()), 'La fecha no es válida.')
    .refine((valor) => new Date(valor).getTime() <= Date.now() + 60_000, 'La fecha no puede estar en el futuro.');

// En Zod 4, «error» cubre tanto el campo vacío (NaN) como un valor que no es número.
const numero = (mensaje: string) => z.number({ error: mensaje });

export const esquemaPlan = z.object({
  Nombre: z
    .string()
    .trim()
    .min(3, 'Escribe un nombre de al menos 3 letras.')
    .max(120, 'El nombre puede tener hasta 120 caracteres.'),
  CaloriasDiarias: numero('Escribe las calorías diarias en números.')
    .int('Usa un número entero de calorías.')
    .min(1200, 'Las calorías diarias deben ser al menos 1200 kcal.')
    .max(3000, 'Las calorías diarias no pueden superar 3000 kcal.'),
});
export type ValoresPlan = z.infer<typeof esquemaPlan>;

/** El nutricionista elige el perfil del cliente: el plan queda a su nombre. */
export const esquemaPlanParaCliente = esquemaPlan.extend({
  UsuarioClienteID: numero('Elige el cliente que recibirá el plan.').int().positive('Elige el cliente que recibirá el plan.'),
});
export type ValoresPlanParaCliente = z.infer<typeof esquemaPlanParaCliente>;

const diaCalendario = /^\d{4}-\d{2}-\d{2}$/;

export const esquemaObjetivo = z
  .object({
    peso_meta_kg: numero('Escribe el peso meta en kilogramos.')
      .min(20, 'El peso meta debe ser de al menos 20 kg.')
      .max(500, 'El peso meta no puede superar 500 kg.'),
    calorias_diarias_meta: numero('Escribe las calorías diarias en números.')
      .int('Usa un número entero de calorías.')
      .min(1200, 'Las calorías diarias deben ser al menos 1200 kcal.')
      .max(3000, 'Las calorías diarias no pueden superar 3000 kcal.'),
    fecha_inicio: z.string().regex(diaCalendario, 'Indica la fecha de inicio.'),
    fecha_objetivo: z.union([z.literal(''), z.string().regex(diaCalendario, 'La fecha no es válida.')]),
  })
  .refine((valores) => valores.fecha_objetivo === '' || valores.fecha_objetivo >= valores.fecha_inicio, {
    path: ['fecha_objetivo'],
    message: 'La fecha objetivo no puede ser anterior a la fecha de inicio.',
  });
export type ValoresObjetivo = z.infer<typeof esquemaObjetivo>;

export const esquemaComida = z.object({
  dia_plan: numero('Escribe el número del día.')
    .int('Usa un número de día entero.')
    .min(1, 'El día del plan empieza en 1.')
    .max(366, 'El día del plan no puede pasar de 366.'),
  momento: z.enum(MOMENTOS_COMIDA, { error: 'Elige el momento del día.' }),
  nombre: z
    .string()
    .trim()
    .min(1, 'Escribe el nombre de la comida.')
    .max(120, 'El nombre puede tener hasta 120 caracteres.'),
});
export type ValoresComida = z.infer<typeof esquemaComida>;

export const esquemaDetalle = z.object({
  alimento_id: numero('Elige un alimento.').int().positive('Elige un alimento.'),
  cantidad_g: numero('Escribe la cantidad en gramos.')
    .positive('La cantidad debe ser mayor que 0 g.')
    .max(5000, 'Revisa la cantidad: no puede superar 5000 g.'),
});
export type ValoresDetalle = z.infer<typeof esquemaDetalle>;

export const esquemaConsumo = z.object({
  alimento_id: numero('Elige un alimento.').int().positive('Elige un alimento.'),
  cantidad_g: numero('Escribe la cantidad en gramos.')
    .positive('La cantidad debe ser mayor que 0 g.')
    .max(5000, 'Revisa la cantidad: no puede superar 5000 g.'),
  registrado: fechaPasada('la fecha y la hora'),
});
export type ValoresConsumo = z.infer<typeof esquemaConsumo>;

export const esquemaActividad = z.object({
  tipo: z
    .string()
    .trim()
    .min(2, 'Escribe qué actividad hiciste.')
    .max(60, 'Usa hasta 60 caracteres.'),
  duracion_min: numero('Escribe la duración en minutos.')
    .int('Usa minutos enteros.')
    .min(1, 'La duración debe ser de al menos 1 minuto.')
    .max(1440, 'La duración no puede superar 1440 minutos (un día).'),
  fecha_hora: fechaPasada('la fecha y la hora'),
});
export type ValoresActividad = z.infer<typeof esquemaActividad>;

export const esquemaPeso = z.object({
  peso_kg: numero('Escribe tu peso en kilogramos.')
    .min(20, 'El peso debe ser de al menos 20 kg.')
    .max(500, 'El peso no puede superar 500 kg.'),
  registrado: fechaPasada('la fecha y la hora'),
});
export type ValoresPeso = z.infer<typeof esquemaPeso>;

export const esquemaPago = z.object({
  tarjeta: z.string().trim().min(1, 'Escribe una tarjeta de prueba.').max(32, 'La tarjeta no es válida.'),
  cupon: z.string().trim().max(40, 'El cupón no es válido.'),
});
export type ValoresPago = z.infer<typeof esquemaPago>;

/** Para inputs numéricos con React Hook Form: vacío pasa a NaN y Zod muestra el mensaje. */
export const comoNumero = (valor: unknown): number => {
  if (valor === '' || valor === null || valor === undefined) return Number.NaN;
  return Number(valor);
};
