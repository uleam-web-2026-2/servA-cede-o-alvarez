import { CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import type { RegistroPeso } from '../../api/tipos';
import { formatearFecha, formatearNumero } from '../../utilidades/formato';

/** Evolución del peso con los registros reales, del más antiguo al más reciente. */
export function GraficaPeso({ registros }: { registros: RegistroPeso[] }) {
  const puntos = [...registros]
    .sort((a, b) => new Date(a.registrado).getTime() - new Date(b.registrado).getTime())
    .map((registro) => ({ fecha: formatearFecha(registro.registrado), peso: registro.peso_kg }));

  const primero = puntos[0];
  const ultimo = puntos[puntos.length - 1];

  return (
    <figure className="grafica">
      <div className="grafica__lienzo" aria-hidden="true">
        <ResponsiveContainer width="100%" height={240}>
          <LineChart data={puntos} margin={{ top: 8, right: 16, bottom: 0, left: -8 }}>
            <CartesianGrid stroke="#E2E8F0" vertical={false} />
            <XAxis dataKey="fecha" tick={{ fill: '#475569', fontSize: 12 }} tickLine={false} axisLine={{ stroke: '#E2E8F0' }} />
            <YAxis
              domain={['dataMin - 1', 'dataMax + 1']}
              tick={{ fill: '#475569', fontSize: 12 }}
              tickLine={false}
              axisLine={false}
              unit=" kg"
              width={64}
            />
            <Tooltip formatter={(valor) => [`${formatearNumero(Number(valor))} kg`, 'Peso']} />
            <Line type="monotone" dataKey="peso" stroke="#0F766E" strokeWidth={2.5} dot={{ r: 4, fill: '#0F766E' }} />
          </LineChart>
        </ResponsiveContainer>
      </div>
      {primero && ultimo && (
        <figcaption className="grafica__leyenda">
          {puntos.length} registros entre el {primero.fecha} ({formatearNumero(primero.peso)} kg) y el {ultimo.fecha} (
          {formatearNumero(ultimo.peso)} kg).
        </figcaption>
      )}
    </figure>
  );
}
