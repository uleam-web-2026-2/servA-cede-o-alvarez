import { useId, type ComponentPropsWithRef, type ReactNode } from 'react';

interface PropsCampo extends ComponentPropsWithRef<'input'> {
  etiqueta: string;
  error?: string;
  ayuda?: ReactNode;
  /** Unidad visible junto al campo (kcal, g, kg, min). */
  unidad?: string;
}

/** Campo con etiqueta visible; el error se anuncia y no depende solo del color. */
export function Campo({ etiqueta, error, ayuda, unidad, id, className, ...resto }: PropsCampo) {
  const generado = useId();
  const idCampo = id ?? generado;
  const idAyuda = ayuda ? `${idCampo}-ayuda` : undefined;
  const idError = error ? `${idCampo}-error` : undefined;
  return (
    <div className={['campo', error ? 'campo--error' : '', className].filter(Boolean).join(' ')}>
      <label htmlFor={idCampo} className="campo__etiqueta">
        {etiqueta}
      </label>
      <div className="campo__control">
        <input
          id={idCampo}
          className="campo__entrada"
          aria-invalid={error ? true : undefined}
          aria-describedby={[idAyuda, idError].filter(Boolean).join(' ') || undefined}
          {...resto}
        />
        {unidad && (
          <span className="campo__unidad" aria-hidden="true">
            {unidad}
          </span>
        )}
      </div>
      {ayuda && (
        <p id={idAyuda} className="campo__ayuda">
          {ayuda}
        </p>
      )}
      {error && (
        <p id={idError} className="campo__error" role="alert">
          <span aria-hidden="true">⚠ </span>
          {error}
        </p>
      )}
    </div>
  );
}
