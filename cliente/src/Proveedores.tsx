import { QueryClientProvider, type QueryClient } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { ProveedorSesion } from './autenticacion/ContextoSesion';
import { ProveedorToasts } from './componentes/ui/Toast';

export function Proveedores({ cliente, children }: { cliente: QueryClient; children: ReactNode }) {
  return (
    <QueryClientProvider client={cliente}>
      <ProveedorToasts>
        <ProveedorSesion>{children}</ProveedorSesion>
      </ProveedorToasts>
    </QueryClientProvider>
  );
}
