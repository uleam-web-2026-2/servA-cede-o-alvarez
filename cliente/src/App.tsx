import { BrowserRouter, Route, Routes } from 'react-router';
import { RutaPorRol } from './autenticacion/RutaPorRol';
import { RutaProtegida } from './autenticacion/RutaProtegida';
import { DisposicionApp } from './componentes/navegacion/DisposicionApp';
import { Actividades } from './paginas/cliente/Actividades';
import { Consumos } from './paginas/cliente/Consumos';
import { DetallePlanCliente } from './paginas/cliente/DetallePlanCliente';
import { MisPlanes } from './paginas/cliente/MisPlanes';
import { PanelCliente } from './paginas/cliente/PanelCliente';
import { Peso } from './paginas/cliente/Peso';
import { SolicitarPlan } from './paginas/cliente/SolicitarPlan';
import { Login } from './paginas/Login';
import { Privacidad } from './paginas/Privacidad';
import { Registro } from './paginas/Registro';
import { NoEncontrado } from './paginas/NoEncontrado';
import { DetallePlanNutricionista } from './paginas/nutricionista/DetallePlanNutricionista';
import { GestionPlanes } from './paginas/nutricionista/GestionPlanes';
import { PanelNutricionista } from './paginas/nutricionista/PanelNutricionista';
import { Reportes } from './paginas/nutricionista/Reportes';
import { Seguimiento } from './paginas/nutricionista/Seguimiento';
import { Usuarios } from './paginas/nutricionista/Usuarios';
import { RedireccionInicio } from './paginas/RedireccionInicio';

/** Las rutas sin el enrutador, para poder probarlas con MemoryRouter. */
export function RutasApp() {
  return (
    <Routes>
      <Route path="/" element={<RedireccionInicio />} />
      <Route path="/login" element={<Login />} />
      <Route path="/registro" element={<Registro />} />
      <Route path="/privacidad" element={<Privacidad />} />
      <Route element={<RutaProtegida />}>
        <Route element={<DisposicionApp />}>
          <Route path="/app" element={<RutaPorRol rol="cliente" />}>
            <Route index element={<PanelCliente />} />
            <Route path="planes" element={<MisPlanes />} />
            <Route path="planes/:id" element={<DetallePlanCliente />} />
            <Route path="solicitar" element={<SolicitarPlan />} />
            <Route path="consumos" element={<Consumos />} />
            <Route path="actividades" element={<Actividades />} />
            <Route path="peso" element={<Peso />} />
          </Route>
          <Route path="/admin" element={<RutaPorRol rol="nutricionista" />}>
            <Route index element={<PanelNutricionista />} />
            <Route path="planes" element={<GestionPlanes />} />
            <Route path="planes/:id" element={<DetallePlanNutricionista />} />
            <Route path="usuarios" element={<Usuarios />} />
            <Route path="seguimiento" element={<Seguimiento />} />
            <Route path="reportes" element={<Reportes />} />
          </Route>
        </Route>
      </Route>
      <Route path="*" element={<NoEncontrado />} />
    </Routes>
  );
}

export default function App() {
  return (
    <BrowserRouter>
      <RutasApp />
    </BrowserRouter>
  );
}
