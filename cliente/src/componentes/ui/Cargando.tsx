import { LoaderCircle } from 'lucide-react';

export function Cargando({ texto = 'Cargando…' }: { texto?: string }) {
  return (
    <div className="cargando" role="status" aria-live="polite">
      <LoaderCircle aria-hidden="true" className="girar" size={20} />
      <span>{texto}</span>
    </div>
  );
}
