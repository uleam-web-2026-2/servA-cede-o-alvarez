import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { useNavigate } from 'react-router';
import { claves } from '../../api/claves';
import { mensajeDeError } from '../../api/cliente-http';
import { crearPlan } from '../../api/planes';
import { Boton } from '../../componentes/ui/Boton';
import { Campo } from '../../componentes/ui/Campo';
import { Tarjeta } from '../../componentes/ui/Tarjeta';
import { useToasts } from '../../componentes/ui/toast-contexto';
import { comoNumero, esquemaPlan, type ValoresPlan } from '../../validacion/esquemas';
import { CabeceraPagina } from '../Cabecera';

// Objetivos frecuentes: llenan el nombre y unas calorías de partida, que el
// nutricionista ajusta al revisar. Así pedir un plan toma un solo clic.
const OBJETIVOS = [
  { nombre: 'Bajar de peso', calorias: 1600 },
  { nombre: 'Mantener mi peso', calorias: 2000 },
  { nombre: 'Ganar músculo', calorias: 2500 },
] as const;

export function SolicitarPlan() {
  const navegar = useNavigate();
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const { register, handleSubmit, formState, setValue, watch } = useForm<ValoresPlan>({
    resolver: zodResolver(esquemaPlan),
    mode: 'onTouched',
    defaultValues: { Nombre: '' },
  });

  // Solo nombre y calorías: el dueño y el estado inicial los pone la API.
  const solicitar = useMutation({
    mutationFn: (valores: ValoresPlan) => crearPlan({ Nombre: valores.Nombre, CaloriasDiarias: valores.CaloriasDiarias }),
    onSuccess: (plan) => {
      void queryClient.invalidateQueries({ queryKey: claves.planesAlimenticios });
      void queryClient.invalidateQueries({ queryKey: claves.todosLosPlanes });
      mostrar({ tipo: 'exito', titulo: 'Solicitud enviada', detalle: 'Te avisaremos aquí cuando un nutricionista la revise.' });
      navegar(`/app/planes/${plan.ID}`);
    },
  });

  return (
    <div className="pagina pagina--estrecha">
      <CabeceraPagina
        titulo="Solicitar un plan"
        descripcion="Cuéntanos qué buscas. Un nutricionista revisará tu solicitud y armará el plan."
      />
      <Tarjeta>
        <form className="formulario" noValidate onSubmit={handleSubmit((valores) => solicitar.mutate(valores))}>
          <fieldset className="objetivos">
            <legend className="campo__etiqueta">¿Qué quieres lograr?</legend>
            <div className="objetivos__opciones">
              {OBJETIVOS.map((objetivo) => (
                <button
                  key={objetivo.nombre}
                  type="button"
                  className="objetivos__opcion"
                  aria-pressed={watch('Nombre') === objetivo.nombre}
                  onClick={() => {
                    setValue('Nombre', objetivo.nombre, { shouldValidate: true });
                    setValue('CaloriasDiarias', objetivo.calorias, { shouldValidate: true });
                  }}
                >
                  {objetivo.nombre}
                </button>
              ))}
            </div>
            <p className="texto-suave">Elige uno y completamos el resto por ti; puedes cambiarlo abajo.</p>
          </fieldset>
          <Campo
            etiqueta="Nombre del plan"
            placeholder="Ej.: Plan semanal bajo en calorías"
            error={formState.errors.Nombre?.message}
            {...register('Nombre')}
          />
          <Campo
            etiqueta="Calorías diarias"
            type="number"
            inputMode="numeric"
            min={1200}
            max={3000}
            step={50}
            unidad="kcal"
            ayuda="Entre 1200 y 3000 kcal al día."
            error={formState.errors.CaloriasDiarias?.message}
            {...register('CaloriasDiarias', { setValueAs: comoNumero })}
          />
          <p className="texto-suave">El estado inicial siempre es «Solicitado» y el plan queda a tu nombre.</p>
          {solicitar.isError && (
            <p className="aviso aviso--error" role="alert">
              {mensajeDeError(solicitar.error)}
            </p>
          )}
          <Boton type="submit" cargando={solicitar.isPending} textoCargando="Enviando solicitud…">
            Enviar solicitud
          </Boton>
        </form>
      </Tarjeta>
    </div>
  );
}
