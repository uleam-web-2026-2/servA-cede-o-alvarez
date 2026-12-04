import { describe, expect, it } from 'vitest';
import { esquemaActividad, esquemaConsumo, esquemaPeso, esquemaPlan } from '../validacion/esquemas';

const hace5Minutos = () => new Date(Date.now() - 5 * 60_000).toISOString();
const manana = () => new Date(Date.now() + 24 * 3600_000).toISOString();

function primerError(resultado: { success: boolean; error?: { issues: { message: string }[] } }): string | undefined {
  return resultado.success ? undefined : resultado.error?.issues[0]?.message;
}

describe('validación de formularios', () => {
  it('8. calorías del plan entre 1200 y 3000', () => {
    expect(esquemaPlan.safeParse({ Nombre: 'Plan semanal', CaloriasDiarias: 1600 }).success).toBe(true);
    expect(primerError(esquemaPlan.safeParse({ Nombre: 'Plan semanal', CaloriasDiarias: 1199 }))).toBe(
      'Las calorías diarias deben ser al menos 1200 kcal.',
    );
    expect(primerError(esquemaPlan.safeParse({ Nombre: 'Plan semanal', CaloriasDiarias: 3001 }))).toBe(
      'Las calorías diarias no pueden superar 3000 kcal.',
    );
    expect(esquemaPlan.safeParse({ Nombre: 'Plan semanal', CaloriasDiarias: Number.NaN }).success).toBe(false);
  });

  it('9. consumo: alimento elegido, cantidad positiva y fecha no futura', () => {
    expect(esquemaConsumo.safeParse({ alimento_id: 1, cantidad_g: 60, registrado: hace5Minutos() }).success).toBe(true);
    expect(primerError(esquemaConsumo.safeParse({ alimento_id: Number.NaN, cantidad_g: 60, registrado: hace5Minutos() }))).toBe(
      'Elige un alimento.',
    );
    expect(primerError(esquemaConsumo.safeParse({ alimento_id: 1, cantidad_g: 0, registrado: hace5Minutos() }))).toBe(
      'La cantidad debe ser mayor que 0 g.',
    );
    expect(primerError(esquemaConsumo.safeParse({ alimento_id: 1, cantidad_g: 60, registrado: manana() }))).toBe(
      'La fecha no puede estar en el futuro.',
    );
  });

  it('10. actividad: tipo, duración entre 1 y 1440 minutos y fecha no futura', () => {
    expect(esquemaActividad.safeParse({ tipo: 'Caminata', duracion_min: 35, fecha_hora: hace5Minutos() }).success).toBe(true);
    expect(primerError(esquemaActividad.safeParse({ tipo: 'Caminata', duracion_min: 0, fecha_hora: hace5Minutos() }))).toBe(
      'La duración debe ser de al menos 1 minuto.',
    );
    expect(primerError(esquemaActividad.safeParse({ tipo: 'Caminata', duracion_min: 1441, fecha_hora: hace5Minutos() }))).toBe(
      'La duración no puede superar 1440 minutos (un día).',
    );
    expect(primerError(esquemaActividad.safeParse({ tipo: ' ', duracion_min: 30, fecha_hora: hace5Minutos() }))).toBe(
      'Escribe qué actividad hiciste.',
    );
  });

  it('11. peso entre 20 y 500 kg', () => {
    expect(esquemaPeso.safeParse({ peso_kg: 72.4, registrado: hace5Minutos() }).success).toBe(true);
    expect(primerError(esquemaPeso.safeParse({ peso_kg: 19.9, registrado: hace5Minutos() }))).toBe('El peso debe ser de al menos 20 kg.');
    expect(primerError(esquemaPeso.safeParse({ peso_kg: 500.1, registrado: hace5Minutos() }))).toBe('El peso no puede superar 500 kg.');
  });
});
