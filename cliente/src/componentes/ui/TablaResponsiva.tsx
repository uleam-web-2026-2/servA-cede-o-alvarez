import type { ReactNode } from 'react';

export interface Columna<T> {
  clave: string;
  titulo: string;
  celda: (fila: T) => ReactNode;
  /** Alinea a la derecha (números). */
  numerica?: boolean;
}

interface PropsTabla<T> {
  descripcion: string;
  columnas: Columna<T>[];
  filas: T[];
  claveFila: (fila: T) => string | number;
}

/** Tabla en escritorio; en celulares cada fila se apila como tarjeta con sus etiquetas. */
export function TablaResponsiva<T>({ descripcion, columnas, filas, claveFila }: PropsTabla<T>) {
  return (
    <div className="tabla__contenedor">
      <table className="tabla">
        <caption className="solo-lectores">{descripcion}</caption>
        <thead>
          <tr>
            {columnas.map((columna) => (
              <th key={columna.clave} scope="col" className={columna.numerica ? 'numerica' : undefined}>
                {columna.titulo}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {filas.map((fila) => (
            <tr key={claveFila(fila)}>
              {columnas.map((columna) => (
                <td key={columna.clave} data-etiqueta={columna.titulo} className={columna.numerica ? 'numerica' : undefined}>
                  {columna.celda(fila)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
