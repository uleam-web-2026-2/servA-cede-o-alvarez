import '@fontsource-variable/inter';
import './estilos/variables.css';
import './estilos/global.css';
import './estilos/utilidades.css';
import './estilos/componentes.css';
import './estilos/paginas.css';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import App from './App';
import { crearQueryClient } from './consultas';
import { Proveedores } from './Proveedores';
import { cargarAnalitica } from './utilidades/analitica';
import { capturarOrigen } from './utilidades/origen';

// Antes de que el enrutador redirija: así ?ref= no se pierde al ir a /login.
capturarOrigen(window.location.search);
cargarAnalitica(import.meta.env.VITE_CF_ANALYTICS_TOKEN);

const raiz = document.getElementById('raiz');
if (!raiz) throw new Error('Falta el elemento #raiz en index.html.');

createRoot(raiz).render(
  <StrictMode>
    <Proveedores cliente={crearQueryClient()}>
      <App />
    </Proveedores>
  </StrictMode>,
);
