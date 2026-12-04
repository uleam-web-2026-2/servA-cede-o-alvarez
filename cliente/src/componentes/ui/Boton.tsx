import { LoaderCircle } from 'lucide-react';
import type { ComponentPropsWithRef, ReactNode } from 'react';

type Variante = 'primario' | 'secundario' | 'peligro' | 'fantasma';

interface PropsBoton extends ComponentPropsWithRef<'button'> {
  variante?: Variante;
  cargando?: boolean;
  /** Texto que se anuncia mientras carga (por ejemplo, «Guardando…»). */
  textoCargando?: string;
  icono?: ReactNode;
}

export function Boton({
  variante = 'primario',
  cargando = false,
  textoCargando,
  icono,
  disabled,
  children,
  className,
  type = 'button',
  ...resto
}: PropsBoton) {
  return (
    <button
      type={type}
      className={['boton', `boton--${variante}`, className].filter(Boolean).join(' ')}
      disabled={disabled || cargando}
      aria-busy={cargando || undefined}
      {...resto}
    >
      {cargando ? <LoaderCircle aria-hidden="true" className="girar" size={18} /> : icono}
      <span>{cargando && textoCargando ? textoCargando : children}</span>
    </button>
  );
}
