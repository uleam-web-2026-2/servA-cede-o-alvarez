import { TicketPercent } from 'lucide-react';
import { CUPON_BIENVENIDA, leerLlegada } from '../utilidades/origen';

/**
 * Cupón para quien llegó por un enlace con ?ref=. El elemento con el código
 * lleva data-cupon: así lo encuentra el programa de revisión del Hito 3.
 */
export function CuponBienvenida() {
  const llegada = leerLlegada();
  if (!llegada) return null;
  return (
    <aside className="cupon" aria-label="Cupón de bienvenida">
      <TicketPercent aria-hidden="true" size={22} className="cupon__icono" />
      <p>
        Llegaste por nuestro enlace: tienes <strong>10 % de descuento</strong> en tu primer plan con el cupón{' '}
        <strong className="cupon__codigo" data-cupon={CUPON_BIENVENIDA}>
          {CUPON_BIENVENIDA}
        </strong>
        . Úsalo al pagar.
      </p>
    </aside>
  );
}
