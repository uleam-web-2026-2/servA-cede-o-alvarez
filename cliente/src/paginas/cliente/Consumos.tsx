import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { claves } from '../../api/claves';
import { mensajeDeError } from '../../api/cliente-http';
import { crearConsumo, listarAlimentos, listarConsumos } from '../../api/seguimiento';
import type { Consumo } from '../../api/tipos';
import { AsistenteConsumos } from '../../componentes/seguimiento/AsistenteConsumos';
import { nombreAlimento } from '../../componentes/seguimiento/useCatalogoAlimentos';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { Boton } from '../../componentes/ui/Boton';
import { Campo } from '../../componentes/ui/Campo';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { MensajeError } from '../../componentes/ui/MensajeError';
import { Select } from '../../componentes/ui/Select';
import { TablaResponsiva, type Columna } from '../../componentes/ui/TablaResponsiva';
import { Tarjeta } from '../../componentes/ui/Tarjeta';
import { useToasts } from '../../componentes/ui/toast-contexto';
import { ahoraParaCampo, campoAIso, formatearFechaHora, formatearNumero, ordenarPorFechaDesc } from '../../utilidades/formato';
import { comoNumero, esquemaConsumo, type ValoresConsumo } from '../../validacion/esquemas';
import { CabeceraPagina } from '../Cabecera';

export function Consumos() {
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const consumos = useQuery({ queryKey: claves.consumos(), queryFn: () => listarConsumos() });
  const alimentos = useQuery({ queryKey: claves.alimentos, queryFn: listarAlimentos, staleTime: 10 * 60_000 });

  const { register, handleSubmit, formState, reset, setValue, setFocus } = useForm<ValoresConsumo>({
    resolver: zodResolver(esquemaConsumo),
    defaultValues: { registrado: ahoraParaCampo() },
  });

  const guardar = useMutation({
    mutationFn: (valores: ValoresConsumo) =>
      crearConsumo({ alimento_id: valores.alimento_id, cantidad_g: valores.cantidad_g, registrado: campoAIso(valores.registrado) }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: claves.consumos() });
      reset({ registrado: ahoraParaCampo() });
      mostrar({ tipo: 'exito', titulo: 'Consumo registrado' });
    },
  });

  const nombres = new Map((alimentos.data ?? []).map((alimento) => [alimento.id, alimento.nombre]));
  const columnas: Columna<Consumo>[] = [
    { clave: 'alimento', titulo: 'Alimento', celda: (c) => nombreAlimento(nombres, c.alimento_id) },
    { clave: 'cantidad', titulo: 'Cantidad', numerica: true, celda: (c) => `${formatearNumero(c.cantidad_g)} g` },
    { clave: 'fecha', titulo: 'Cuándo', celda: (c) => formatearFechaHora(c.registrado) },
  ];

  return (
    <div className="pagina">
      <CabeceraPagina titulo="Consumos" descripcion="Anota lo que comes para que tu nutricionista vea cómo vas." />
      <div className="rejilla rejilla--formulario">
        <div className="columna">
          <AsistenteConsumos
            alUsar={(consumo) => {
              setValue('alimento_id', consumo.alimento_id, { shouldValidate: true });
              setValue('cantidad_g', consumo.cantidad_g, { shouldValidate: true });
              setFocus('registrado');
            }}
          />
          <Tarjeta titulo="Registrar un consumo">
            <form className="formulario" noValidate onSubmit={handleSubmit((valores) => guardar.mutate(valores))}>
              <Select
                etiqueta="Alimento"
                disabled={alimentos.isPending || alimentos.isError}
                ayuda={alimentos.isError ? 'No pudimos cargar el catálogo de alimentos. Recarga la página.' : undefined}
                error={formState.errors.alimento_id?.message}
                defaultValue=""
                {...register('alimento_id', { setValueAs: comoNumero })}
              >
                <option value="" disabled>
                  {alimentos.isPending ? 'Cargando alimentos…' : 'Elige un alimento'}
                </option>
                {(alimentos.data ?? []).map((alimento) => (
                  <option key={alimento.id} value={alimento.id}>
                    {alimento.nombre} ({formatearNumero(alimento.calorias_kcal)} kcal por {formatearNumero(alimento.porcion_base_g)} g)
                  </option>
                ))}
              </Select>
              <Campo
                etiqueta="Cantidad"
                type="number"
                inputMode="decimal"
                min={1}
                step="any"
                unidad="g"
                error={formState.errors.cantidad_g?.message}
                {...register('cantidad_g', { setValueAs: comoNumero })}
              />
              <Campo
                etiqueta="Fecha y hora"
                type="datetime-local"
                max={ahoraParaCampo()}
                error={formState.errors.registrado?.message}
                {...register('registrado')}
              />
              {guardar.isError && (
                <p className="aviso aviso--error" role="alert">
                  {mensajeDeError(guardar.error)}
                </p>
              )}
              <Boton type="submit" cargando={guardar.isPending} textoCargando="Guardando…">
                Registrar consumo
              </Boton>
            </form>
          </Tarjeta>
        </div>

        <Tarjeta titulo="Historial">
          {alimentos.isError && (
            <MensajeError
              error={alimentos.error}
              titulo="No pudimos cargar el catálogo de alimentos"
              alReintentar={() => void alimentos.refetch()}
              reintentando={alimentos.isFetching}
            />
          )}
          <BloqueConsulta
            consulta={consumos}
            textoCarga="Cargando tus consumos…"
            vacio={<EstadoVacio titulo="Aún no registras consumos" descripcion="Usa el formulario para anotar tu primera comida." />}
          >
            {(lista) => (
              <TablaResponsiva
                descripcion="Historial de consumos"
                columnas={columnas}
                filas={ordenarPorFechaDesc(lista, (c) => c.registrado)}
                claveFila={(c) => c.id}
              />
            )}
          </BloqueConsulta>
        </Tarjeta>
      </div>
    </div>
  );
}
