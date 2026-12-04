import { CircleCheck, CircleAlert, Info, X } from 'lucide-react';
import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { ContextoToasts, type DatosToast, type ValorToasts } from './toast-contexto';

interface ToastVisible extends DatosToast {
  id: number;
}

const DURACION_MS = 6000;
const ICONO = { exito: CircleCheck, info: Info, error: CircleAlert };

/** Notificaciones accesibles: se anuncian con aria-live y se pueden cerrar con teclado. */
export function ProveedorToasts({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<ToastVisible[]>([]);
  const siguienteId = useRef(1);
  const temporizadores = useRef(new Map<number, number>());

  const quitar = useCallback((id: number) => {
    setToasts((actuales) => actuales.filter((toast) => toast.id !== id));
    const temporizador = temporizadores.current.get(id);
    if (temporizador) window.clearTimeout(temporizador);
    temporizadores.current.delete(id);
  }, []);

  const mostrar = useCallback(
    (toast: DatosToast) => {
      const id = siguienteId.current++;
      setToasts((actuales) => [...actuales.slice(-3), { ...toast, id }]);
      temporizadores.current.set(id, window.setTimeout(() => quitar(id), DURACION_MS));
    },
    [quitar],
  );

  useEffect(() => {
    const pendientes = temporizadores.current;
    return () => pendientes.forEach((temporizador) => window.clearTimeout(temporizador));
  }, []);

  const valor = useMemo<ValorToasts>(() => ({ mostrar }), [mostrar]);

  return (
    <ContextoToasts.Provider value={valor}>
      {children}
      <div className="toasts" role="region" aria-label="Notificaciones">
        <ul aria-live="polite" className="toasts__lista">
          {toasts.map((toast) => {
            const Icono = ICONO[toast.tipo];
            return (
              <li key={toast.id} className={`toast toast--${toast.tipo}`} role={toast.tipo === 'error' ? 'alert' : 'status'}>
                <Icono aria-hidden="true" className="toast__icono" size={20} />
                <div className="toast__texto">
                  <p className="toast__titulo">{toast.titulo}</p>
                  {toast.detalle && <p className="toast__detalle">{toast.detalle}</p>}
                </div>
                <button type="button" className="toast__cerrar" onClick={() => quitar(toast.id)} aria-label="Cerrar notificación">
                  <X aria-hidden="true" size={18} />
                </button>
              </li>
            );
          })}
        </ul>
      </div>
    </ContextoToasts.Provider>
  );
}
