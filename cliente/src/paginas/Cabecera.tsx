import type { ReactNode } from 'react';

interface PropsCabecera {
  titulo: string;
  descripcion?: string;
  acciones?: ReactNode;
}

/** Título de cada pantalla: un h1 por página. */
export function CabeceraPagina({ titulo, descripcion, acciones }: PropsCabecera) {
  return (
    <div className="cabecera-pagina">
      <div>
        <h1 className="cabecera-pagina__titulo">{titulo}</h1>
        {descripcion && <p className="cabecera-pagina__descripcion">{descripcion}</p>}
      </div>
      {acciones && <div className="cabecera-pagina__acciones">{acciones}</div>}
    </div>
  );
}
