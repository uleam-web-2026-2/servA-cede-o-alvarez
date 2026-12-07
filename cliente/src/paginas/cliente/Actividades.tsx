import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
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

// Ideas de actividad según cómo se mueve hoy la persona. Son puntos de partida:
// al elegir una, se copia al formulario para registrarla.
type Nivel = 'sedentario' | 'activo' | 'limitacion';
const NIVELES: { clave: Nivel; etiqueta: string; ideas: { tipo: string; minutos: number }[] }[] = [
  {
    clave: 'sedentario',
    etiqueta: 'Me muevo poco',
    ideas: [
      { tipo: 'Caminata suave', minutos: 20 },
      { tipo: 'Estiramientos', minutos: 10 },
      { tipo: 'Subir escaleras', minutos: 10 },
    ],
  },
  {
    clave: 'activo',
    etiqueta: 'Hago ejercicio',
    ideas: [
      { tipo: 'Trote', minutos: 30 },
      { tipo: 'Bicicleta', minutos: 40 },
      { tipo: 'Fuerza con el propio peso', minutos: 30 },
    ],
  },
  {
    clave: 'limitacion',
    etiqueta: 'Tengo alguna limitación física',
    ideas: [
      { tipo: 'Natación o ejercicios en agua', minutos: 20 },
      { tipo: 'Bicicleta estática suave', minutos: 15 },
      { tipo: 'Movilidad sentado', minutos: 10 },
    ],
  },
];

const columnas: Columna<ActividadFisica>[] = [
  { clave: 'tipo', titulo: 'Actividad', celda: (a) => a.tipo },
  { clave: 'duracion', titulo: 'Duración', numerica: true, celda: (a) => `${a.duracion_min} min` },
  { clave: 'fecha', titulo: 'Cuándo', celda: (a) => formatearFechaHora(a.fecha_hora) },
];

export function Actividades() {
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const actividades = useQuery({ queryKey: claves.actividades(), queryFn: () => listarActividades() });

  const [nivel, setNivel] = useState<Nivel>('sedentario');
  const { register, handleSubmit, formState, reset, setValue } = useForm<ValoresActividad>({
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

        <Tarjeta titulo="Ideas para moverte">
          <div className="formulario">
            <fieldset className="objetivos">
              <legend className="campo__etiqueta">¿Cómo te mueves hoy?</legend>
              <div className="objetivos__opciones">
                {NIVELES.map((n) => (
                  <button
                    key={n.clave}
                    type="button"
                    className="objetivos__opcion"
                    aria-pressed={nivel === n.clave}
                    onClick={() => setNivel(n.clave)}
                  >
                    {n.etiqueta}
                  </button>
                ))}
              </div>
            </fieldset>
            <ul className="ideas-actividad">
              {NIVELES.find((n) => n.clave === nivel)?.ideas.map((idea) => (
                <li key={idea.tipo}>
                  <span>
                    {idea.tipo} · {idea.minutos} min
                  </span>
                  <Boton
                    type="button"
                    variante="fantasma"
                    onClick={() => {
                      setValue('tipo', idea.tipo, { shouldValidate: true });
                      setValue('duracion_min', idea.minutos, { shouldValidate: true });
                    }}
                  >
                    Usar
                  </Boton>
                </li>
              ))}
            </ul>
            <p className="texto-suave">Si tienes una lesión o una enfermedad, consulta antes con tu médico.</p>
          </div>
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
