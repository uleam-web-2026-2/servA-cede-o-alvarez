-- Cambio del cliente · Pago en efectivo en el local y pagos anulados al cancelar.
-- Es idempotente: se puede aplicar más de una vez.

-- El medio con que se paga. Los pagos que ya existían son con tarjeta.
ALTER TABLE solicitudes_pago ADD COLUMN IF NOT EXISTS medio text NOT NULL DEFAULT 'tarjeta';

-- Hasta cuándo se puede confirmar un pago que confirma una persona (efectivo).
-- Los pagos con tarjeta los resuelve la pasarela y no vencen: queda en NULL.
ALTER TABLE solicitudes_pago ADD COLUMN IF NOT EXISTS vence_en timestamptz;

ALTER TABLE solicitudes_pago DROP CONSTRAINT IF EXISTS solicitudes_pago_medio_check;
ALTER TABLE solicitudes_pago ADD CONSTRAINT solicitudes_pago_medio_check
    CHECK (medio IN ('tarjeta', 'efectivo'));

-- Dos estados nuevos: vencido (nadie lo confirmó a tiempo) y anulado (el plan
-- se canceló mientras el pago estaba por confirmar). Los dos quedan fuera del
-- índice solicitudes_pago_un_pago_activo, así que el plan queda libre para
-- pagarse otra vez.
ALTER TABLE solicitudes_pago DROP CONSTRAINT IF EXISTS solicitudes_pago_estado_check;
ALTER TABLE solicitudes_pago ADD CONSTRAINT solicitudes_pago_estado_check
    CHECK (estado IN ('pendiente', 'aprobado', 'rechazado', 'vencido', 'anulado'));

-- La tabla planes no restringe el estado: «cancelado» se guarda sin cambios.
-- La tabla anterior planes_alimenticios conserva la lista completa por coherencia.
ALTER TABLE planes_alimenticios DROP CONSTRAINT IF EXISTS planes_alimenticios_estado_check;
ALTER TABLE planes_alimenticios ADD CONSTRAINT planes_alimenticios_estado_check
    CHECK (estado IN ('solicitado', 'en_revision', 'activo', 'pagada', 'finalizado', 'cancelado'));
