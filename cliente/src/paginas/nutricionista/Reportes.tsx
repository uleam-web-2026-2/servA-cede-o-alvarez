import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { claves } from '../../api/claves';
import {
  CONSULTA_ALIMENTOS_MAS_CONSUMIDOS,
  CONSULTA_EMBUDO_POR_ORIGEN,
  CONSULTA_PAGOS_POR_MEDIO,
  CONSULTA_PLANES_POR_ESTADO,
  consultarReporte,
  type AlimentosMasConsumidos,
  type EmbudoPorOrigen,
  type PagosPorMedio,
  type PlanesPorEstado,
} from '../../api/reportes';
import type { EstadoPlan } from '../../api/tipos';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { Select } from '../../componentes/ui/Select';
import { TablaResponsiva, type Columna } from '../../componentes/ui/TablaResponsiva';
import { Tarjeta } from '../../componentes/ui/Tarjeta';
import { ETIQUETA_ESTADO, ETIQUETA_MEDIO, formatearCentavos, formatearNumero } from '../../utilidades/formato';
import { CabeceraPagina } from '../Cabecera';

type FilaAlimento = AlimentosMasConsumidos['alimentosMasConsumidos'][number];
type FilaOrigen = EmbudoPorOrigen['embudoPorOrigen'][number];
type FilaMedio = PagosPorMedio['pagosPorMedio'][number];

const porcentaje = new Intl.NumberFormat('es-EC', { style: 'percent', maximumFractionDigits: 0 });

const columnasAlimentos: Columna<FilaAlimento>[] = [
  { clave: 'alimento', titulo: 'Alimento', celda: (f) => f.alimento.nombre },
  { clave: 'veces', titulo: 'Veces registrado', numerica: true, celda: (f) => formatearNumero(f.veces) },
  { clave: 'gramos', titulo: 'Total', numerica: true, celda: (f) => `${formatearNumero(f.gramosTotales)} g` },
  { clave: 'clientes', titulo: 'Clientes', numerica: true, celda: (f) => formatearNumero(f.clientes) },
];

const columnasEmbudo: Columna<FilaOrigen>[] = [
  { clave: 'origen', titulo: 'Origen', celda: (f) => f.origen },
  { clave: 'registrados', titulo: 'Se registraron', numerica: true, celda: (f) => formatearNumero(f.registrados) },
  { clave: 'pagaron', titulo: 'Pagaron con cupón', numerica: true, celda: (f) => formatearNumero(f.pagaronConCupon) },
  { clave: 'conversion', titulo: 'Conversión', numerica: true, celda: (f) => porcentaje.format(f.conversion) },
];

const columnasMedios: Columna<FilaMedio>[] = [
  { clave: 'medio', titulo: 'Medio de pago', celda: (f) => ETIQUETA_MEDIO[f.medio] ?? f.medio },
  { clave: 'aprobados', titulo: 'Aprobados', numerica: true, celda: (f) => formatearNumero(f.aprobados) },
  { clave: 'porConfirmar', titulo: 'Por confirmar', numerica: true, celda: (f) => formatearNumero(f.porConfirmar) },
  { clave: 'vencidos', titulo: 'Vencidos', numerica: true, celda: (f) => formatearNumero(f.vencidos) },
  { clave: 'anulados', titulo: 'Anulados', numerica: true, celda: (f) => formatearNumero(f.anulados) },
  { clave: 'cobrado', titulo: 'Cobrado', numerica: true, celda: (f) => formatearCentavos(f.montoCobrado) },
];

function etiquetaEstado(estado: string): string {
  return ETIQUETA_ESTADO[estado as EstadoPlan] ?? estado;
}

/** Reportes del nutricionista, por GraphQL. */
export function Reportes() {
  const [limite, setLimite] = useState(5);
  const estados = useQuery({
    queryKey: claves.reportePlanesPorEstado,
    queryFn: () => consultarReporte<PlanesPorEstado>(CONSULTA_PLANES_POR_ESTADO),
  });
  const alimentos = useQuery({
    queryKey: claves.reporteAlimentos(limite),
    queryFn: () => consultarReporte<AlimentosMasConsumidos>(CONSULTA_ALIMENTOS_MAS_CONSUMIDOS, { limite }),
  });
  const embudo = useQuery({
    queryKey: claves.reporteEmbudo,
    queryFn: () => consultarReporte<EmbudoPorOrigen>(CONSULTA_EMBUDO_POR_ORIGEN),
  });
  const medios = useQuery({
    queryKey: claves.reportePagos,
    queryFn: () => consultarReporte<PagosPorMedio>(CONSULTA_PAGOS_POR_MEDIO),
  });

  return (
    <div className="pagina">
      <CabeceraPagina titulo="Reportes" descripcion="Cómo van los planes, qué comen tus clientes y de dónde llegan." />
      <div className="rejilla rejilla--2">
        <Tarjeta titulo="Planes por estado">
          <BloqueConsulta
            consulta={estados}
            textoCarga="Cargando los planes por estado…"
            tituloError="No pudimos cargar los planes por estado"
            esVacio={(datos) => datos.planesPorEstado.every((e) => e.cantidad === 0)}
            vacio={<EstadoVacio titulo="Todavía no hay planes" descripcion="Cuando los clientes soliciten planes, verás aquí cuántos hay en cada estado." />}
          >
            {(datos) => {
              const mayor = Math.max(...datos.planesPorEstado.map((e) => e.cantidad), 1);
              return (
                <ul className="barras" aria-label="Cantidad de planes en cada estado">
                  {datos.planesPorEstado.map((e) => (
                    <li key={e.estado} className="barras__fila">
                      <span className="barras__etiqueta">{etiquetaEstado(e.estado)}</span>
                      <span className="barras__pista" aria-hidden="true">
                        <span className={`barras__barra barras__barra--${e.estado}`} style={{ width: `${(e.cantidad / mayor) * 100}%` }} />
                      </span>
                      <span className="barras__valor">
                        {formatearNumero(e.cantidad)}
                        <span className="solo-lectores"> {e.cantidad === 1 ? 'plan' : 'planes'}</span>
                      </span>
                    </li>
                  ))}
                </ul>
              );
            }}
          </BloqueConsulta>
        </Tarjeta>

        <Tarjeta
          titulo="Alimentos más consumidos"
          acciones={
            <Select etiqueta="Mostrar" value={String(limite)} onChange={(evento) => setLimite(Number(evento.target.value))}>
              <option value="5">Los 5 primeros</option>
              <option value="10">Los 10 primeros</option>
            </Select>
          }
        >
          <BloqueConsulta
            consulta={alimentos}
            textoCarga="Cargando los alimentos más consumidos…"
            tituloError="No pudimos cargar los alimentos más consumidos"
            esVacio={(datos) => datos.alimentosMasConsumidos.length === 0}
            vacio={<EstadoVacio titulo="Todavía no hay consumos registrados" descripcion="Cuando tus clientes anoten lo que comen, verás aquí los alimentos más frecuentes." />}
          >
            {(datos) => (
              <TablaResponsiva
                descripcion="Alimentos más consumidos"
                columnas={columnasAlimentos}
                filas={datos.alimentosMasConsumidos}
                claveFila={(f) => f.alimento.id}
              />
            )}
          </BloqueConsulta>
        </Tarjeta>
      </div>

      <Tarjeta titulo="Llegadas desde redes sociales">
        <p className="texto-suave">Personas que llegaron con un enlace de campaña (?ref=), cuántas se registraron y cuántas pagaron usando el cupón.</p>
        <BloqueConsulta
          consulta={embudo}
          textoCarga="Cargando las llegadas por origen…"
          tituloError="No pudimos cargar las llegadas por origen"
          esVacio={(datos) => datos.embudoPorOrigen.length === 0}
          vacio={<EstadoVacio titulo="Todavía nadie se registró desde un enlace de campaña" />}
        >
          {(datos) => (
            <TablaResponsiva descripcion="Llegadas por origen" columnas={columnasEmbudo} filas={datos.embudoPorOrigen} claveFila={(f) => f.origen} />
          )}
        </BloqueConsulta>
      </Tarjeta>

      <Tarjeta titulo="Pagos por medio">
        <p className="texto-suave">Tarjeta, efectivo en el local y DeUna: cuántos pagos se aprobaron, cuántos esperan confirmación y cuánto se cobró.</p>
        <BloqueConsulta
          consulta={medios}
          textoCarga="Cargando los pagos por medio…"
          tituloError="No pudimos cargar los pagos por medio"
          esVacio={(datos) => datos.pagosPorMedio.every((m) => m.aprobados + m.porConfirmar + m.vencidos + m.anulados + m.rechazados === 0)}
          vacio={<EstadoVacio titulo="Todavía no hay pagos" descripcion="Cuando tus clientes paguen sus planes, verás aquí cada medio de pago." />}
        >
          {(datos) => <TablaResponsiva descripcion="Pagos por medio" columnas={columnasMedios} filas={datos.pagosPorMedio} claveFila={(f) => f.medio} />}
        </BloqueConsulta>
      </Tarjeta>
    </div>
  );
}
