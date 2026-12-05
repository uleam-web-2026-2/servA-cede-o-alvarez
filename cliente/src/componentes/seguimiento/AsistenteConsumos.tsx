import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Sparkles } from 'lucide-react';
import { useId, useState } from 'react';
import { claves } from '../../api/claves';
import { mensajeDeError } from '../../api/cliente-http';
import { crearConsumo, interpretarConsumo } from '../../api/seguimiento';
import type { SugerenciaConsumos } from '../../api/tipos';
import { formatearNumero } from '../../utilidades/formato';
import { Boton } from '../ui/Boton';
import { Tarjeta } from '../ui/Tarjeta';
import { useToasts } from '../ui/toast-contexto';

export type ConsumoSugerido = SugerenciaConsumos['consumos'][number];

const MAX_LETRAS = 300;

/**
 * Anotar consumos con una frase. La IA corre en el servidor y solo sugiere:
 * la persona revisa y confirma, o lleva una sugerencia al formulario.
 */
export function AsistenteConsumos({ alUsar }: { alUsar: (consumo: ConsumoSugerido) => void }) {
  const queryClient = useQueryClient();
  const { mostrar } = useToasts();
  const idCampo = useId();
  const idAyuda = useId();
  const [frase, setFrase] = useState('');
  const [sugerencia, setSugerencia] = useState<SugerenciaConsumos | null>(null);

  const interpretar = useMutation({
    mutationFn: (texto: string) => interpretarConsumo(texto),
    onSuccess: (resultado) => setSugerencia(resultado),
    onError: () => setSugerencia(null),
  });

  const registrarTodos = useMutation({
    mutationFn: async (consumos: ConsumoSugerido[]) => {
      const ahora = new Date().toISOString();
      for (const consumo of consumos) {
        await crearConsumo({ alimento_id: consumo.alimento_id, cantidad_g: consumo.cantidad_g, registrado: ahora });
      }
      return consumos.length;
    },
    onSuccess: (cuantos) => {
      void queryClient.invalidateQueries({ queryKey: claves.consumos() });
      setSugerencia(null);
      setFrase('');
      mostrar({ tipo: 'exito', titulo: cuantos === 1 ? 'Consumo registrado' : `${cuantos} consumos registrados` });
    },
    // Si uno falla, los anteriores ya quedaron: se refresca el historial igual.
    onError: () => void queryClient.invalidateQueries({ queryKey: claves.consumos() }),
  });

  const textoLimpio = frase.trim();

  return (
    <Tarjeta titulo="Anotar con una frase">
      <form
        className="formulario formulario--compacto"
        noValidate
        onSubmit={(evento) => {
          evento.preventDefault();
          if (textoLimpio) interpretar.mutate(textoLimpio);
        }}
      >
        <div className="campo">
          <label htmlFor={idCampo} className="campo__etiqueta">
            ¿Qué comiste?
          </label>
          <textarea
            id={idCampo}
            className="campo__entrada campo__entrada--area"
            rows={3}
            maxLength={MAX_LETRAS}
            aria-describedby={idAyuda}
            placeholder="Por ejemplo: desayuné avena con un banano"
            value={frase}
            onChange={(evento) => setFrase(evento.target.value)}
          />
          <p id={idAyuda} className="campo__ayuda">
            Un asistente con inteligencia artificial lo convierte en consumos del catálogo. Revisa la sugerencia antes de
            guardarla. {frase.length}/{MAX_LETRAS}
          </p>
        </div>
        {interpretar.isError && (
          <p className="aviso aviso--error" role="alert">
            {mensajeDeError(interpretar.error)}
          </p>
        )}
        <Boton
          type="submit"
          variante="secundario"
          disabled={!textoLimpio}
          cargando={interpretar.isPending}
          textoCargando="Interpretando…"
          icono={<Sparkles aria-hidden="true" size={18} />}
        >
          Interpretar frase
        </Boton>
      </form>

      <div aria-live="polite">
        {sugerencia && (
          <div className="sugerencia">
            <h3 className="subtitulo">Lo que entendimos</h3>
            <ul className="lista-simple" aria-label="Consumos sugeridos">
              {sugerencia.consumos.map((consumo) => (
                <li key={consumo.alimento_id}>
                  <span>
                    {consumo.nombre} · {formatearNumero(consumo.cantidad_g)} g
                  </span>
                  <Boton variante="fantasma" aria-label={`Llevar ${consumo.nombre} al formulario`} onClick={() => alUsar(consumo)}>
                    Llevar al formulario
                  </Boton>
                </li>
              ))}
            </ul>
            {registrarTodos.isError && (
              <p className="aviso aviso--error" role="alert">
                {mensajeDeError(registrarTodos.error)}
              </p>
            )}
            <div className="formulario__acciones">
              <Boton cargando={registrarTodos.isPending} textoCargando="Registrando…" onClick={() => registrarTodos.mutate(sugerencia.consumos)}>
                {sugerencia.consumos.length === 1 ? 'Registrar este consumo' : `Registrar los ${sugerencia.consumos.length} consumos`}
              </Boton>
              <Boton variante="secundario" onClick={() => setSugerencia(null)} disabled={registrarTodos.isPending}>
                Descartar
              </Boton>
            </div>
          </div>
        )}
      </div>
    </Tarjeta>
  );
}
