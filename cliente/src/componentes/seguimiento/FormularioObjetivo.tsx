import { zodResolver } from '@hookform/resolvers/zod';
import { useForm } from 'react-hook-form';
import { comoNumero, esquemaObjetivo, type ValoresObjetivo } from '../../validacion/esquemas';
import { Boton } from '../ui/Boton';
import { Campo } from '../ui/Campo';

interface PropsFormularioObjetivo {
  inicial: ValoresObjetivo | Partial<ValoresObjetivo>;
  textoEnviar: string;
  textoEnviando: string;
  procesando: boolean;
  error?: string;
  alEnviar: (valores: ValoresObjetivo) => void;
  alCancelar?: () => void;
}

/** Peso meta, calorías y fechas, con los mismos límites que aplica la API. */
export function FormularioObjetivo({ inicial, textoEnviar, textoEnviando, procesando, error, alEnviar, alCancelar }: PropsFormularioObjetivo) {
  const { register, handleSubmit, formState } = useForm<ValoresObjetivo>({
    resolver: zodResolver(esquemaObjetivo),
    defaultValues: inicial,
  });

  return (
    <form className="formulario formulario--compacto" noValidate onSubmit={handleSubmit(alEnviar)}>
      <div className="formulario__fila">
        <Campo
          etiqueta="Peso meta"
          type="number"
          inputMode="decimal"
          min={20}
          max={500}
          step="0.1"
          unidad="kg"
          ayuda="Entre 20 y 500 kg."
          error={formState.errors.peso_meta_kg?.message}
          {...register('peso_meta_kg', { setValueAs: comoNumero })}
        />
        <Campo
          etiqueta="Calorías diarias"
          type="number"
          inputMode="numeric"
          min={1200}
          max={3000}
          step={50}
          unidad="kcal"
          ayuda="Entre 1200 y 3000 kcal al día."
          error={formState.errors.calorias_diarias_meta?.message}
          {...register('calorias_diarias_meta', { setValueAs: comoNumero })}
        />
      </div>
      <div className="formulario__fila">
        <Campo etiqueta="Fecha de inicio" type="date" error={formState.errors.fecha_inicio?.message} {...register('fecha_inicio')} />
        <Campo
          etiqueta="Fecha objetivo (opcional)"
          type="date"
          ayuda="No puede ser anterior a la fecha de inicio."
          error={formState.errors.fecha_objetivo?.message}
          {...register('fecha_objetivo')}
        />
      </div>
      {error && (
        <p className="aviso aviso--error" role="alert">
          {error}
        </p>
      )}
      <div className="formulario__acciones">
        <Boton type="submit" cargando={procesando} textoCargando={textoEnviando}>
          {textoEnviar}
        </Boton>
        {alCancelar && (
          <Boton variante="secundario" onClick={alCancelar} disabled={procesando}>
            Cancelar
          </Boton>
        )}
      </div>
    </form>
  );
}
