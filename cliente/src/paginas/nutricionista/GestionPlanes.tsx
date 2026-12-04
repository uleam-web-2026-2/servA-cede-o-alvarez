import { useQuery } from '@tanstack/react-query';
import { Plus } from 'lucide-react';
import { useState } from 'react';
import { Link, useSearchParams } from 'react-router';
import { claves } from '../../api/claves';
import { listarPlanes } from '../../api/planes';
import { ESTADOS_PLAN, type EstadoPlan as Estado, type Plan } from '../../api/tipos';
import { FormularioPlanParaCliente } from '../../componentes/planes/FormularioPlanParaCliente';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { Boton } from '../../componentes/ui/Boton';
import { EstadoPlan } from '../../componentes/ui/EstadoPlan';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { Select } from '../../componentes/ui/Select';
import { TablaResponsiva, type Columna } from '../../componentes/ui/TablaResponsiva';
import { Tarjeta } from '../../componentes/ui/Tarjeta';
import { ETIQUETA_ESTADO, formatearFecha, formatearNumero, ordenarPorFechaDesc } from '../../utilidades/formato';
import { CabeceraPagina } from '../Cabecera';

const columnas: Columna<Plan>[] = [
  {
    clave: 'nombre',
    titulo: 'Plan',
    celda: (plan) => (
      <Link className="enlace" to={`/admin/planes/${plan.ID}`}>
        {plan.Nombre}
      </Link>
    ),
  },
  { clave: 'cliente', titulo: 'Cliente', celda: (plan) => plan.Dueno || plan.Cliente?.Nombre || 'Sin cuenta vinculada' },
  { clave: 'calorias', titulo: 'Calorías al día', numerica: true, celda: (plan) => `${formatearNumero(plan.CaloriasDiarias)} kcal` },
  { clave: 'estado', titulo: 'Estado', celda: (plan) => <EstadoPlan estado={plan.Estado} /> },
  { clave: 'fecha', titulo: 'Creado', celda: (plan) => formatearFecha(plan.Creado) },
];

function esEstado(valor: string | null): valor is Estado {
  return ESTADOS_PLAN.some((estado) => estado === valor);
}

export function GestionPlanes() {
  const [parametros, setParametros] = useSearchParams();
  const filtro = parametros.get('estado');
  const estado = esEstado(filtro) ? filtro : undefined;
  const planes = useQuery({ queryKey: claves.planes(estado), queryFn: () => listarPlanes(estado) });
  const [registrando, setRegistrando] = useState(false);

  return (
    <div className="pagina">
      <CabeceraPagina
        titulo="Planes"
        descripcion="Revisa las solicitudes, registra planes para tus clientes y avanza su estado."
        acciones={
          !registrando && (
            <Boton icono={<Plus aria-hidden="true" size={18} />} onClick={() => setRegistrando(true)}>
              Registrar plan para un cliente
            </Boton>
          )
        }
      />
      {registrando && (
        <Tarjeta titulo="Registrar plan para un cliente" className="pagina--estrecha">
          <FormularioPlanParaCliente alCancelar={() => setRegistrando(false)} />
        </Tarjeta>
      )}
      <div className="filtros">
        <Select
          etiqueta="Mostrar"
          value={estado ?? ''}
          onChange={(evento) => {
            const valor = evento.target.value;
            setParametros(valor ? { estado: valor } : {}, { replace: true });
          }}
        >
          <option value="">Todos los estados</option>
          {ESTADOS_PLAN.map((opcion) => (
            <option key={opcion} value={opcion}>
              {ETIQUETA_ESTADO[opcion]}
            </option>
          ))}
        </Select>
      </div>
      <BloqueConsulta
        consulta={planes}
        textoCarga="Cargando los planes…"
        tituloError="No pudimos cargar los planes"
        vacio={
          <EstadoVacio
            titulo={estado ? `No hay planes en «${ETIQUETA_ESTADO[estado]}»` : 'Todavía no hay planes'}
            descripcion={estado ? 'Elige otro estado en el filtro.' : 'Las solicitudes de los clientes aparecerán aquí.'}
          />
        }
      >
        {(lista) => (
          <TablaResponsiva
            descripcion="Planes de los clientes"
            columnas={columnas}
            filas={ordenarPorFechaDesc(lista, (plan) => plan.Creado)}
            claveFila={(plan) => plan.ID}
          />
        )}
      </BloqueConsulta>
    </div>
  );
}
