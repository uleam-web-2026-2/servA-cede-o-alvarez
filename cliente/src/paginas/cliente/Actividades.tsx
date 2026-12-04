import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { claves } from '../../api/claves';
import { mensajeDeError } from '../../api/cliente-http';
import { crearActividad, listarActividades } from '../../api/seguimiento';
import type { ActividadFisica } from '../../api/tipos';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { Boton } from '../../componentes/ui/Boton';
import { Campo } from '../../componentes/ui/Campo';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { TablaResponsiva, type Columna } from '../../componentes/ui/TablaResponsiva';
import { Tarjeta } from '../../componentes/ui/Tarjeta';
import { useToasts } from '../../componentes/ui/toast-contexto';
import { ahoraParaCampo, campoAIso, formatearFechaHora, ordenarPorFechaDesc } from '../../utilidades/formato';
import { comoNumero, esquemaActividad, type ValoresActividad } from '../../validacion/esquemas';
import { CabeceraPagina } from '../Cabecera';

const columnas: Columna<ActividadFisica>[] = [
  { clave: 'tipo', titulo: 'Actividad', celda: (a) => a.tipo },
  { clave: 'duracion', titulo: 'Duración', numerica: true, celda: (a) => `${a.duracion_min} min` },
  { clave: 'fecha', titulo: 'Cuándo', celda: (a) => formatearFechaHora(a.fecha_hora) },
];

export function Actividades() {
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const actividades = useQuery({ queryKey: claves.actividades(), queryFn: () => listarActividades() });

  const { register, handleSubmit, formState, reset } = useForm<ValoresActividad>({
    resolver: zodResolver(esquemaActividad),
    defaultValues: { tipo: '', fecha_hora: ahoraParaCampo() },
  });

  const guardar = useMutation({
    mutationFn: (valores: ValoresActividad) =>
      crearActividad({ tipo: valores.tipo, duracion_min: valores.duracion_min, fecha_hora: campoAIso(valores.fecha_hora) }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: claves.actividades() });
      reset({ tipo: '', fecha_hora: ahoraParaCampo() });
      mostrar({ tipo: 'exito', titulo: 'Actividad registrada' });
    },
  });

  return (
    <div className="pagina">
      <CabeceraPagina titulo="Actividad física" descripcion="Registra lo que te mueves cada día." />
      <div className="rejilla rejilla--formulario">
        <Tarjeta titulo="Registrar una actividad">
          <form className="formulario" noValidate onSubmit={handleSubmit((valores) => guardar.mutate(valores))}>
            <Campo
              etiqueta="Actividad"
              placeholder="Ej.: Caminata, natación, yoga"
              error={formState.errors.tipo?.message}
              {...register('tipo')}
            />
            <Campo
              etiqueta="Duración"
              type="number"
              inputMode="numeric"
              min={1}
              max={1440}
              unidad="min"
              ayuda="Entre 1 y 1440 minutos."
              error={formState.errors.duracion_min?.message}
              {...register('duracion_min', { setValueAs: comoNumero })}
            />
            <Campo
              etiqueta="Fecha y hora"
              type="datetime-local"
              max={ahoraParaCampo()}
              error={formState.errors.fecha_hora?.message}
              {...register('fecha_hora')}
            />
            {guardar.isError && (
              <p className="aviso aviso--error" role="alert">
                {mensajeDeError(guardar.error)}
              </p>
            )}
            <Boton type="submit" cargando={guardar.isPending} textoCargando="Guardando…">
              Registrar actividad
            </Boton>
          </form>
        </Tarjeta>

        <Tarjeta titulo="Historial">
          <BloqueConsulta
            consulta={actividades}
            textoCarga="Cargando tus actividades…"
            vacio={<EstadoVacio titulo="Aún no registras actividad" descripcion="Anota tu primera caminata o entrenamiento." />}
          >
            {(lista) => (
              <TablaResponsiva
                descripcion="Historial de actividad física"
                columnas={columnas}
                filas={ordenarPorFechaDesc(lista, (a) => a.fecha_hora)}
                claveFila={(a) => a.id}
              />
            )}
          </BloqueConsulta>
        </Tarjeta>
      </div>
    </div>
  );
}
