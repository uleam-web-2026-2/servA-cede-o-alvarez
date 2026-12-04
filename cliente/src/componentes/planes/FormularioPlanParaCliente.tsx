import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useForm, useWatch } from 'react-hook-form';
import { useNavigate } from 'react-router';
import { claves } from '../../api/claves';
import { mensajeDeError } from '../../api/cliente-http';
import { crearPlan } from '../../api/planes';
import { listarUsuarios } from '../../api/seguimiento';
import { comoNumero, esquemaPlanParaCliente, type ValoresPlanParaCliente } from '../../validacion/esquemas';
import { Boton } from '../ui/Boton';
import { Campo } from '../ui/Campo';
import { EstadoVacio } from '../ui/EstadoVacio';
import { MensajeError } from '../ui/MensajeError';
import { Select } from '../ui/Select';
import { Skeleton } from '../ui/Skeleton';
import { useToasts } from '../ui/toast-contexto';

/**
 * El nutricionista registra un plan para un cliente. Se envía UsuarioClienteID
 * con el perfil elegido; la API toma ese perfil como dueño, nunca la cuenta que
 * inició sesión.
 */
export function FormularioPlanParaCliente({ alCancelar }: { alCancelar: () => void }) {
  const queryClient = useQueryClient();
  const navegar = useNavigate();
  const { mostrar } = useToasts();
  const usuarios = useQuery({ queryKey: claves.usuarios, queryFn: listarUsuarios });
  const { register, handleSubmit, formState, control } = useForm<ValoresPlanParaCliente>({
    resolver: zodResolver(esquemaPlanParaCliente),
  });
  const elegido = useWatch({ control, name: 'UsuarioClienteID' });
  const clientes = (usuarios.data ?? []).filter((u) => u.rol === 'cliente');
  const cliente = clientes.find((u) => u.id === Number(elegido));

  const crear = useMutation({
    mutationFn: (valores: ValoresPlanParaCliente) =>
      crearPlan({ UsuarioClienteID: valores.UsuarioClienteID, Nombre: valores.Nombre, CaloriasDiarias: valores.CaloriasDiarias }),
    onSuccess: (plan) => {
      void queryClient.invalidateQueries({ queryKey: claves.todosLosPlanes });
      void queryClient.invalidateQueries({ queryKey: claves.planesAlimenticios });
      const nombre = clientes.find((u) => u.id === plan.UsuarioClienteID)?.nombre ?? plan.Dueno;
      mostrar({ tipo: 'exito', titulo: `Plan registrado para ${nombre}`, detalle: 'Ahora puedes armar su menú.' });
      navegar(`/admin/planes/${plan.ID}`);
    },
  });

  if (usuarios.isPending) return <Skeleton lineas={2} texto="Cargando los clientes…" />;
  if (usuarios.isError) {
    return <MensajeError error={usuarios.error} titulo="No pudimos cargar los clientes" alReintentar={() => void usuarios.refetch()} />;
  }
  if (clientes.length === 0) {
    return <EstadoVacio titulo="Todavía no hay clientes con perfil" descripcion="Cuando un cliente tenga perfil podrás registrarle un plan." />;
  }

  return (
    <form className="formulario" noValidate onSubmit={handleSubmit((valores) => crear.mutate(valores))}>
      <Select
        etiqueta="Cliente"
        error={formState.errors.UsuarioClienteID?.message}
        {...register('UsuarioClienteID', { setValueAs: comoNumero })}
      >
        <option value="">Elige el cliente</option>
        {clientes.map((u) => (
          <option key={u.id} value={u.id}>
            {u.nombre} ({u.correo})
          </option>
        ))}
      </Select>
      <p className="aviso aviso--info" aria-live="polite">
        {cliente
          ? `El plan quedará asignado a ${cliente.nombre}, no a tu cuenta. Le llegará en «Mis planes».`
          : 'El plan quedará asignado al cliente que elijas, no a tu cuenta.'}
      </p>
      <div className="formulario__fila">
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
      </div>
      {crear.isError && (
        <p className="aviso aviso--error" role="alert">
          {mensajeDeError(crear.error)}
        </p>
      )}
      <div className="formulario__acciones">
        <Boton type="submit" cargando={crear.isPending} textoCargando="Registrando…">
          Registrar plan
        </Boton>
        <Boton variante="secundario" onClick={alCancelar} disabled={crear.isPending}>
          Cancelar
        </Boton>
      </div>
    </form>
  );
}
