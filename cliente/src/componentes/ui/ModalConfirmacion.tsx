import { useEffect, useId, useRef } from 'react';
import { Boton } from './Boton';

interface PropsModalConfirmacion {
  abierto: boolean;
  titulo: string;
  descripcion: string;
  textoConfirmar: string;
  procesando?: boolean;
  peligro?: boolean;
  alConfirmar: () => void;
  alCancelar: () => void;
}

/** Diálogo modal accesible: foco atrapado, Escape cancela y el foco vuelve a donde estaba. */
export function ModalConfirmacion({
  abierto,
  titulo,
  descripcion,
  textoConfirmar,
  procesando = false,
  peligro = false,
  alConfirmar,
  alCancelar,
}: PropsModalConfirmacion) {
  const idTitulo = useId();
  const idDescripcion = useId();
  const dialogo = useRef<HTMLDivElement>(null);
  const cancelar = useRef<HTMLButtonElement>(null);
  // Las funciones y el estado más recientes, sin volver a montar el atrapado de foco en cada render.
  const recientes = useRef({ alCancelar, procesando });
  useEffect(() => {
    recientes.current = { alCancelar, procesando };
  }, [alCancelar, procesando]);

  useEffect(() => {
    if (!abierto) return;
    const anterior = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    cancelar.current?.focus();

    const alTeclear = (evento: KeyboardEvent) => {
      if (evento.key === 'Escape' && !recientes.current.procesando) {
        evento.preventDefault();
        recientes.current.alCancelar();
        return;
      }
      if (evento.key !== 'Tab' || !dialogo.current) return;
      const enfocables = dialogo.current.querySelectorAll<HTMLElement>('button:not([disabled])');
      if (enfocables.length === 0) return;
      const primero = enfocables[0];
      const final = enfocables[enfocables.length - 1];
      if (evento.shiftKey && document.activeElement === primero) {
        evento.preventDefault();
        final.focus();
      } else if (!evento.shiftKey && document.activeElement === final) {
        evento.preventDefault();
        primero.focus();
      }
    };

    document.addEventListener('keydown', alTeclear);
    return () => {
      document.removeEventListener('keydown', alTeclear);
      anterior?.focus();
    };
  }, [abierto]);

  if (!abierto) return null;

  return (
    <div className="modal__fondo">
      <div
        ref={dialogo}
        className="modal"
        role="dialog"
        aria-modal="true"
        aria-labelledby={idTitulo}
        aria-describedby={idDescripcion}
      >
        <h2 id={idTitulo} className="modal__titulo">
          {titulo}
        </h2>
        <p id={idDescripcion} className="modal__descripcion">
          {descripcion}
        </p>
        <div className="modal__acciones">
          <Boton ref={cancelar} variante="secundario" onClick={alCancelar} disabled={procesando}>
            Cancelar
          </Boton>
          <Boton variante={peligro ? 'peligro' : 'primario'} onClick={alConfirmar} cargando={procesando} textoCargando="Procesando…">
            {textoConfirmar}
          </Boton>
        </div>
      </div>
    </div>
  );
}
