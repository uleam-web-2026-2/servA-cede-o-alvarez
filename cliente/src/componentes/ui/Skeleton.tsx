/** Bloques de espera con la forma aproximada del contenido. */
export function Skeleton({ lineas = 3, texto = 'Cargando…' }: { lineas?: number; texto?: string }) {
  return (
    <div className="skeleton" role="status" aria-live="polite">
      <span className="solo-lectores">{texto}</span>
      {Array.from({ length: lineas }, (_, indice) => (
        <span key={indice} className="skeleton__linea" aria-hidden="true" />
      ))}
    </div>
  );
}
