-- Cambio del cliente · Pago con DeUna: el sistema muestra la referencia del
-- pago, la persona transfiere desde su celular y el nutricionista confirma con
-- el número de comprobante. Si nadie confirma en 24 horas, el pago se vence.
-- Es idempotente: se puede aplicar más de una vez.

ALTER TABLE solicitudes_pago DROP CONSTRAINT IF EXISTS solicitudes_pago_medio_check;
ALTER TABLE solicitudes_pago ADD CONSTRAINT solicitudes_pago_medio_check
    CHECK (medio IN ('tarjeta', 'efectivo', 'deuna'));

-- La referencia que la persona escribe al transferir. Solo la tiene DeUna.
ALTER TABLE solicitudes_pago ADD COLUMN IF NOT EXISTS referencia text NOT NULL DEFAULT '';
CREATE UNIQUE INDEX IF NOT EXISTS solicitudes_pago_referencia_unica
    ON solicitudes_pago (referencia) WHERE referencia <> '';

-- El número de comprobante con que el nutricionista confirma la transferencia.
ALTER TABLE solicitudes_pago ADD COLUMN IF NOT EXISTS comprobante text NOT NULL DEFAULT '';
