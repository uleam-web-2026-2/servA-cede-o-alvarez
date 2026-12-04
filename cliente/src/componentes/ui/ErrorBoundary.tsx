import { Component, type ErrorInfo, type ReactNode } from 'react';

interface Estado {
  falla: boolean;
}

/** Si una pantalla falla por un error inesperado, el resto de la aplicación sigue en pie. */
export class ErrorBoundary extends Component<{ children: ReactNode }, Estado> {
  state: Estado = { falla: false };

  static getDerivedStateFromError(): Estado {
    return { falla: true };
  }

  componentDidCatch(error: Error, info: ErrorInfo): void {
    // Solo el nombre del error y la pila de componentes: nunca datos de la sesión.
    console.error('Error en la interfaz:', error.name, info.componentStack);
  }

  render() {
    if (this.state.falla) {
      return (
        <div className="mensaje-error mensaje-error--pagina" role="alert">
          <div className="mensaje-error__texto">
            <p className="mensaje-error__titulo">Esta pantalla no se pudo mostrar</p>
            <p>Recarga la página. Si vuelve a pasar, cierra sesión y entra de nuevo.</p>
            <button type="button" className="boton boton--secundario" onClick={() => window.location.reload()}>
              <span>Recargar la página</span>
            </button>
          </div>
        </div>
      );
    }
    return this.props.children;
  }
}
