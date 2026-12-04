import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { claves } from '../../api/claves';
import { mensajeDeError } from '../../api/cliente-http';
import { crearPeso, listarPesos } from '../../api/seguimiento';
import type { RegistroPeso } from '../../api/tipos';
import { GraficaPeso } from '../../componentes/seguimiento/GraficaPeso';
import { BloqueConsulta } from '../../componentes/ui/BloqueConsulta';
import { Boton } from '../../componentes/ui/Boton';
import { Campo } from '../../componentes/ui/Campo';
import { EstadoVacio } from '../../componentes/ui/EstadoVacio';
import { TablaResponsiva, type Columna } from '../../componentes/ui/TablaResponsiva';
import { Tarjeta } from '../../componentes/ui/Tarjeta';
import { useToasts } from '../../componentes/ui/toast-contexto';
import { ahoraParaCampo, campoAIso, formatearFechaHora, formatearNumero, ordenarPorFechaDesc } from '../../utilidades/formato';
import { comoNumero, esquemaPeso, type ValoresPeso } from '../../validacion/esquemas';
import { CabeceraPagina } from '../Cabecera';

const columnas: Columna<RegistroPeso>[] = [
  { clave: 'peso', titulo: 'Peso', numerica: true, celda: (p) => `${formatearNumero(p.peso_kg)} kg` },
  { clave: 'fecha', titulo: 'Cuándo', celda: (p) => formatearFechaHora(p.registrado) },
];

export function Peso() {
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const pesos = useQuery({ queryKey: claves.pesos(), queryFn: () => listarPesos() });

  const { register, handleSubmit, formState, reset } = useForm<ValoresPeso>({
    resolver: zodResolver(esquemaPeso),
    defaultValues: { registrado: ahoraParaCampo() },
  });

  const guardar = useMutation({
    mutationFn: (valores: ValoresPeso) => crearPeso({ peso_kg: valores.peso_kg, registrado: campoAIso(valores.registrado) }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: claves.pesos() });
      reset({ registrado: ahoraParaCampo() });
      mostrar({ tipo: 'exito', titulo: 'Peso registrado' });
    },
  });

  return (
    <div className="pagina">
      <CabeceraPagina titulo="Peso" descripcion="Tu historial de peso, tal como lo registras." />
      <div className="rejilla rejilla--formulario">
        <Tarjeta titulo="Registrar mi peso">
          <form className="formulario" noValidate onSubmit={handleSubmit((valores) => guardar.mutate(valores))}>
            <Campo
              etiqueta="Peso"
              type="number"
              inputMode="decimal"
              min={20}
              max={500}
              step="0.1"
              unidad="kg"
              ayuda="Entre 20 y 500 kg."
              error={formState.errors.peso_kg?.message}
              {...register('peso_kg', { setValueAs: comoNumero })}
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
              Registrar peso
            </Boton>
          </form>
        </Tarjeta>

        <Tarjeta titulo="Historial">
          <BloqueConsulta
            consulta={pesos}
            textoCarga="Cargando tu historial de peso…"
            vacio={<EstadoVacio titulo="Aún no registras tu peso" descripcion="Con dos registros verás tu evolución en una gráfica." />}
          >
            {(lista) => (
              <>
                {lista.length >= 2 ? (
                  <GraficaPeso registros={lista} />
                ) : (
                  <p className="texto-suave">Con un registro más verás tu evolución en una gráfica.</p>
                )}
                <TablaResponsiva
                  descripcion="Historial de peso"
                  columnas={columnas}
                  filas={ordenarPorFechaDesc(lista, (p) => p.registrado)}
                  claveFila={(p) => p.id}
                />
              </>
            )}
          </BloqueConsulta>
        </Tarjeta>
      </div>
    </div>
  );
}
