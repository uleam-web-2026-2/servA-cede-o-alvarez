import type { ReactNode } from 'react';

interface PropsTarjeta {
  titulo?: string;
  /** Nivel del título dentro de la página, para mantener la jerarquía. */
  nivel?: 2 | 3;
  acciones?: ReactNode;
  children: ReactNode;
  className?: string;
}

export function Tarjeta({ titulo, nivel = 2, acciones, children, className }: PropsTarjeta) {
  const Titulo = nivel === 2 ? 'h2' : 'h3';
  return (
    <section className={['tarjeta', className].filter(Boolean).join(' ')}>
      {(titulo || acciones) && (
        <header className="tarjeta__cabecera">
          {titulo && <Titulo className="tarjeta__titulo">{titulo}</Titulo>}
          {acciones && <div className="tarjeta__acciones">{acciones}</div>}
        </header>
      )}
      {children}
    </section>
  );
}
