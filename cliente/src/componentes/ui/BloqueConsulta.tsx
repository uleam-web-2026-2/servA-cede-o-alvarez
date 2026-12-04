import type { UseQueryResult } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { MensajeError } from './MensajeError';
import { Skeleton } from './Skeleton';

interface PropsBloqueConsulta<T> {
  consulta: UseQueryResult<T, Error>;
  /** Qué mostrar cuando la respuesta llega vacía. */
  vacio: ReactNode;
  esVacio?: (datos: T) => boolean;
  textoCarga: string;
  tituloError?: string;
  children: (datos: T) => ReactNode;
}

const listaVacia = (datos: unknown) => Array.isArray(datos) && datos.length === 0;

/** Resuelve en un solo lugar los cuatro momentos de una consulta: carga, error, vacío y datos. */
export function BloqueConsulta<T>({ consulta, vacio, esVacio = listaVacia, textoCarga, tituloError, children }: PropsBloqueConsulta<T>) {
  if (consulta.isPending) return <Skeleton texto={textoCarga} />;
  if (consulta.isError) {
    return (
      <MensajeError
        error={consulta.error}
        titulo={tituloError}
        alReintentar={() => void consulta.refetch()}
        reintentando={consulta.isFetching}
      />
    );
  }
  if (esVacio(consulta.data)) return <>{vacio}</>;
  return <>{children(consulta.data)}</>;
}
