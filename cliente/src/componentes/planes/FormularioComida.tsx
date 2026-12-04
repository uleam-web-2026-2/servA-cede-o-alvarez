import { zodResolver } from '@hookform/resolvers/zod';
import { useForm } from 'react-hook-form';
import { MOMENTOS_COMIDA } from '../../api/tipos';
import { ETIQUETA_MOMENTO } from '../../utilidades/formato';
import { comoNumero, esquemaComida, type ValoresComida } from '../../validacion/esquemas';
import { Boton } from '../ui/Boton';
import { Campo } from '../ui/Campo';
import { Select } from '../ui/Select';

interface PropsFormularioComida {
  inicial?: Partial<ValoresComida>;
  textoEnviar: string;
  textoEnviando: string;
  procesando: boolean;
  error?: string;
  alEnviar: (valores: ValoresComida) => void;
  alCancelar?: () => void;
}

/** Día, momento y nombre de una comida, validados con las mismas reglas de la API. */
export function FormularioComida({ inicial, textoEnviar, textoEnviando, procesando, error, alEnviar, alCancelar }: PropsFormularioComida) {
  const { register, handleSubmit, formState } = useForm<ValoresComida>({
    resolver: zodResolver(esquemaComida),
    defaultValues: { dia_plan: 1, ...inicial },
  });

  return (
    <form className="formulario formulario--compacto" noValidate onSubmit={handleSubmit(alEnviar)}>
      <div className="formulario__fila">
        <Campo
          etiqueta="Día del plan"
          type="number"
          inputMode="numeric"
          min={1}
          max={366}
          step={1}
          error={formState.errors.dia_plan?.message}
          {...register('dia_plan', { setValueAs: comoNumero })}
        />
        <Select etiqueta="Momento" error={formState.errors.momento?.message} {...register('momento')}>
          <option value="">Elige el momento</option>
          {MOMENTOS_COMIDA.map((momento) => (
            <option key={momento} value={momento}>
              {ETIQUETA_MOMENTO[momento]}
            </option>
          ))}
        </Select>
      </div>
      <Campo
        etiqueta="Nombre de la comida"
        placeholder="Por ejemplo: pechuga de pollo con arroz"
        error={formState.errors.nombre?.message}
        {...register('nombre')}
      />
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
