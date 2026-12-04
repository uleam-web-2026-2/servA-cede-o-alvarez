import { useId, type ComponentPropsWithRef, type ReactNode } from 'react';

interface PropsSelect extends ComponentPropsWithRef<'select'> {
  etiqueta: string;
  error?: string;
  ayuda?: ReactNode;
  children: ReactNode;
}

export function Select({ etiqueta, error, ayuda, id, className, children, ...resto }: PropsSelect) {
  const generado = useId();
  const idCampo = id ?? generado;
  const idAyuda = ayuda ? `${idCampo}-ayuda` : undefined;
  const idError = error ? `${idCampo}-error` : undefined;
  return (
    <div className={['campo', error ? 'campo--error' : '', className].filter(Boolean).join(' ')}>
      <label htmlFor={idCampo} className="campo__etiqueta">
        {etiqueta}
      </label>
      <select
        id={idCampo}
        className="campo__entrada campo__entrada--select"
        aria-invalid={error ? true : undefined}
        aria-describedby={[idAyuda, idError].filter(Boolean).join(' ') || undefined}
        {...resto}
      >
        {children}
      </select>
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
