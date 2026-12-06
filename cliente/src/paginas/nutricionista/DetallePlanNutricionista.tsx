import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { ArrowLeft, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { Link, useNavigate, useParams } from 'react-router';
import { claves } from '../../api/claves';
import { mensajeDeError } from '../../api/cliente-http';
import { actualizarPlan, borrarPlan, cambiarEstadoPlan, verPlan } from '../../api/planes';
import type { EstadoPlan as Estado, Plan } from '../../api/tipos';
import { GestionComidasDelPlan } from '../../componentes/planes/GestionComidasDelPlan';
import { RecorridoEstado } from '../../componentes/planes/RecorridoEstado';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { Boton } from '../../componentes/ui/Boton';
import { Campo } from '../../componentes/ui/Campo';
import { EstadoPlan } from '../../componentes/ui/EstadoPlan';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { ModalConfirmacion } from '../../componentes/ui/ModalConfirmacion';
import { Tarjeta } from '../../componentes/ui/Tarjeta';
import { useToasts } from '../../componentes/ui/toast-contexto';
import { ETIQUETA_ESTADO, formatearFecha, siguienteEstado } from '../../utilidades/formato';
import { comoNumero, esquemaPlan, type ValoresPlan } from '../../validacion/esquemas';
import { CabeceraPagina } from '../Cabecera';

function useRefrescarPlanes() {
  const queryClient = useQueryClient();
  return (plan?: Plan) => {
    if (plan) queryClient.setQueryData(claves.plan(plan.ID), plan);
    void queryClient.invalidateQueries({ queryKey: claves.todosLosPlanes });
    void queryClient.invalidateQueries({ queryKey: claves.planesAlimenticios });
  };
}

function EditarPlan({ plan }: { plan: Plan }) {
  const refrescar = useRefrescarPlanes();
  const { mostrar } = useToasts();
  const { register, handleSubmit, formState } = useForm<ValoresPlan>({
    resolver: zodResolver(esquemaPlan),
    defaultValues: { Nombre: plan.Nombre, CaloriasDiarias: plan.CaloriasDiarias },
  });
  const guardar = useMutation({
    mutationFn: (valores: ValoresPlan) => actualizarPlan(plan.ID, valores),
    onSuccess: (actualizado) => {
      refrescar(actualizado);
      mostrar({ tipo: 'exito', titulo: 'Cambios guardados' });
    },
  });

  return (
    <form className="formulario" noValidate onSubmit={handleSubmit((valores) => guardar.mutate(valores))}>
      <Campo etiqueta="Nombre del plan" error={formState.errors.Nombre?.message} {...register('Nombre')} />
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
      {guardar.isError && (
        <p className="aviso aviso--error" role="alert">
          {mensajeDeError(guardar.error)}
        </p>
      )}
      <Boton type="submit" variante="secundario" cargando={guardar.isPending} textoCargando="Guardando…">
        Guardar cambios
      </Boton>
    </form>
  );
}

function AvanzarEstado({ plan }: { plan: Plan }) {
  const refrescar = useRefrescarPlanes();
  const { mostrar } = useToasts();
  const siguiente = siguienteEstado(plan.Estado);
  const avanzar = useMutation({
    mutationFn: (estado: Estado) => cambiarEstadoPlan(plan.ID, estado),
    onSuccess: (actualizado) => {
      refrescar(actualizado);
      mostrar({ tipo: 'exito', titulo: `El plan pasó a «${ETIQUETA_ESTADO[actualizado.Estado]}»` });
    },
  });

  return (
    <div className="avanzar-estado">
      <RecorridoEstado estado={plan.Estado} />
      {plan.Estado === 'activo' ? (
        <p className="texto-suave">
          Esperando la confirmación del pago del cliente. Cuando se apruebe, el plan pasará automáticamente a «Pagada».
        </p>
      ) : siguiente ? (
        <Boton onClick={() => avanzar.mutate(siguiente)} cargando={avanzar.isPending} textoCargando="Cambiando estado…">
          Pasar a «{ETIQUETA_ESTADO[siguiente]}»
        </Boton>
      ) : (
        <p className="texto-suave">El plan está finalizado: es la última etapa y queda como historial.</p>
      )}
      {avanzar.isError && (
        <p className="aviso aviso--error" role="alert">
          {mensajeDeError(avanzar.error)}
        </p>
      )}
    </div>
  );
}

export function DetallePlanNutricionista() {
  const { id } = useParams();
  const planId = Number(id);
  const navegar = useNavigate();
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const [confirmando, setConfirmando] = useState(false);
  const idValido = Number.isInteger(planId) && planId > 0;
  const plan = useQuery({ queryKey: claves.plan(planId), queryFn: () => verPlan(planId), enabled: idValido });

  const borrar = useMutation({
    mutationFn: () => borrarPlan(planId),
    onSuccess: () => {
      setConfirmando(false);
      queryClient.removeQueries({ queryKey: claves.plan(planId) });
      void queryClient.invalidateQueries({ queryKey: claves.todosLosPlanes });
      void queryClient.invalidateQueries({ queryKey: claves.planesAlimenticios });
      mostrar({ tipo: 'exito', titulo: 'Plan eliminado' });
      navegar('/admin/planes', { replace: true });
    },
  });

  return (
    <div className="pagina">
      <Link className="enlace enlace--con-icono" to="/admin/planes">
        <ArrowLeft aria-hidden="true" size={16} />
        Volver a los planes
      </Link>
      {!idValido && <EstadoVacio titulo="Este enlace no lleva a ningún plan" descripcion="Vuelve a la lista y elige un plan." />}
      {idValido && (
      <BloqueConsulta consulta={plan} textoCarga="Cargando el plan…" tituloError="No pudimos cargar este plan" vacio={null} esVacio={() => false}>
        {(datos) => (
          <>
            <CabeceraPagina
              titulo={datos.Nombre}
              descripcion={`Cliente: ${datos.Dueno || datos.Cliente?.Nombre || 'sin cuenta vinculada'} · creado el ${formatearFecha(datos.Creado)}`}
              acciones={<EstadoPlan estado={datos.Estado} />}
            />
            <div className="rejilla rejilla--2">
              <Tarjeta titulo="Estado del plan">
                <AvanzarEstado plan={datos} />
              </Tarjeta>
              <Tarjeta titulo="Datos del plan">
                <EditarPlan key={`${datos.ID}-${datos.Nombre}-${datos.CaloriasDiarias}`} plan={datos} />
              </Tarjeta>
            </div>
            <Tarjeta titulo="Menú del plan">
              <p className="texto-suave">Arma las comidas de cada día y los alimentos con su cantidad. El cliente las verá en su plan.</p>
              <GestionComidasDelPlan planId={datos.ID} />
            </Tarjeta>
            <Tarjeta titulo="Eliminar el plan">
              <p className="texto-suave">Se borra el plan y deja de estar en el historial del cliente. No se puede deshacer.</p>
              {borrar.isError && (
                <p className="aviso aviso--error" role="alert">
                  {mensajeDeError(borrar.error)}
                </p>
              )}
              <Boton variante="peligro" icono={<Trash2 aria-hidden="true" size={18} />} onClick={() => setConfirmando(true)}>
                Eliminar plan
              </Boton>
            </Tarjeta>
            <ModalConfirmacion
              abierto={confirmando}
              titulo="¿Eliminar este plan?"
              descripcion={`Se eliminará «${datos.Nombre}». Esta acción no se puede deshacer.`}
              textoConfirmar="Eliminar plan"
              peligro
              procesando={borrar.isPending}
              alConfirmar={() => borrar.mutate()}
              alCancelar={() => setConfirmando(false)}
            />
          </>
        )}
      </BloqueConsulta>
      )}
    </div>
  );
}
