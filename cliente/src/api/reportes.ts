import { ErrorApi, pedir } from './cliente-http';

// Los reportes del nutricionista salen por GraphQL (POST /graphql); el resto
// de la API es REST. Estos son los textos exactos de las consultas de la hoja
// (docs/hito3_hoja.md, parte 6): el programa de revisión los busca aquí.

export const CONSULTA_PLANES_POR_ESTADO = `query PlanesPorEstado {
  planesPorEstado {
    estado
    cantidad
  }
}`;

export const CONSULTA_ALIMENTOS_MAS_CONSUMIDOS = `query AlimentosMasConsumidos($limite: Int) {
  alimentosMasConsumidos(limite: $limite) {
    alimento {
      id
      nombre
    }
    veces
    gramosTotales
    clientes
  }
}`;

export const CONSULTA_EMBUDO_POR_ORIGEN = `query EmbudoPorOrigen {
  embudoPorOrigen {
    origen
    registrados
    pagaronConCupon
    conversion
  }
}`;

export const CONSULTA_PAGOS_POR_MEDIO = `query PagosPorMedio {
  pagosPorMedio {
    medio
    aprobados
    porConfirmar
    vencidos
    anulados
    rechazados
    montoCobrado
  }
}`;

export interface PagosPorMedio {
  pagosPorMedio: {
    medio: string;
    aprobados: number;
    porConfirmar: number;
    vencidos: number;
    anulados: number;
    rechazados: number;
    montoCobrado: number;
  }[];
}

export interface PlanesPorEstado {
  planesPorEstado: { estado: string; cantidad: number }[];
}

export interface AlimentosMasConsumidos {
  alimentosMasConsumidos: { alimento: { id: string; nombre: string }; veces: number; gramosTotales: number; clientes: number }[];
}

export interface EmbudoPorOrigen {
  embudoPorOrigen: { origen: string; registrados: number; pagaronConCupon: number; conversion: number }[];
}

interface RespuestaGraphQL<T> {
  data?: T | null;
  errors?: { message: string }[];
}

/**
 * Envía una consulta de reporte. Si GraphQL responde con errors, se lanza un
 * ErrorApi con un mensaje para la persona; el detalle técnico no se muestra.
 */
export async function consultarReporte<T>(consulta: string, variables?: Record<string, unknown>): Promise<T> {
  const respuesta = await pedir<RespuestaGraphQL<T>>('/graphql', { metodo: 'POST', cuerpo: { query: consulta, variables } });
  if (respuesta.errors?.length || !respuesta.data) {
    throw new ErrorApi(200, 'graphql', 'No pudimos generar este reporte. Inténtalo de nuevo en unos minutos.');
  }
  return respuesta.data;
}
