import { zodResolver } from '@hookform/resolvers/zod';
import { useForm } from 'react-hook-form';
import type { Alimento } from '../../api/tipos';
import { formatearNumero } from '../../utilidades/formato';
import { comoNumero, esquemaDetalle, type ValoresDetalle } from '../../validacion/esquemas';
import { Boton } from '../ui/Boton';
import { Campo } from '../ui/Campo';
import { Select } from '../ui/Select';

interface PropsFormularioDetalle {
  /** Solo alimentos reales del catálogo que todavía se pueden elegir en esta comida. */
  alimentos: Alimento[];
  inicial?: Partial<ValoresDetalle>;
  textoEnviar: string;
  textoEnviando: string;
  procesando: boolean;
  error?: string;
  alEnviar: (valores: ValoresDetalle) => void;
  alCancelar?: () => void;
}

export function FormularioDetalle({ alimentos, inicial, textoEnviar, textoEnviando, procesando, error, alEnviar, alCancelar }: PropsFormularioDetalle) {
  const { register, handleSubmit, formState } = useForm<ValoresDetalle>({
    resolver: zodResolver(esquemaDetalle),
    defaultValues: inicial,
  });

  return (
    <form className="formulario formulario--compacto" noValidate onSubmit={handleSubmit(alEnviar)}>
      <div className="formulario__fila">
        <Select
          etiqueta="Alimento"
          error={formState.errors.alimento_id?.message}
          {...register('alimento_id', { setValueAs: comoNumero })}
        >
          <option value="">Elige un alimento</option>
          {alimentos.map((alimento) => (
            <option key={alimento.id} value={alimento.id}>
              {alimento.nombre} ({formatearNumero(alimento.calorias_kcal)} kcal por {formatearNumero(alimento.porcion_base_g)} g)
            </option>
          ))}
        </Select>
        <Campo
          etiqueta="Cantidad"
          type="number"
          inputMode="decimal"
          min={1}
          max={5000}
          step="any"
          unidad="g"
          error={formState.errors.cantidad_g?.message}
          {...register('cantidad_g', { setValueAs: comoNumero })}
        />
      </div>
      {error && (
        <p className="aviso aviso--error" role="alert">
          {error}
        </p>
      )}
      <div className="formulario__acciones">
        <Boton type="submit" variante="secundario" cargando={procesando} textoCargando={textoEnviando}>
          {textoEnviar}
        </Boton>
        {alCancelar && (
          <Boton variante="fantasma" onClick={alCancelar} disabled={procesando}>
            Cancelar
          </Boton>
        )}
      </div>
    </form>
  );
}
