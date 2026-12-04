import { CircleAlert, RefreshCw } from 'lucide-react';
import { codigoDeError, mensajeDeError } from '../../api/cliente-http';
import { Boton } from './Boton';

interface PropsMensajeError {
  error: unknown;
  titulo?: string;
  alReintentar?: () => void;
  reintentando?: boolean;
}

/** Explica qué falló con palabras del usuario; el código técnico queda aparte para diagnóstico. */
export function MensajeError({ error, titulo = 'No pudimos cargar esta información', alReintentar, reintentando }: PropsMensajeError) {
  const codigo = codigoDeError(error);
  return (
    <div className="mensaje-error" role="alert">
      <CircleAlert aria-hidden="true" size={22} className="mensaje-error__icono" />
      <div className="mensaje-error__texto">
        <p className="mensaje-error__titulo">{titulo}</p>
        <p>{mensajeDeError(error)}</p>
        {codigo && <p className="mensaje-error__codigo">Código: {codigo}</p>}
        {alReintentar && (
          <Boton variante="secundario" icono={<RefreshCw aria-hidden="true" size={16} />} onClick={alReintentar} cargando={reintentando} textoCargando="Reintentando…">
            Reintentar
          </Boton>
        )}
      </div>
    </div>
  );
}
