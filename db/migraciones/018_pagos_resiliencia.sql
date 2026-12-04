-- Hito 3 · Resiliencia de pagos. Es idempotente: se puede aplicar más de una vez.

-- Un mensaje que falla ya no bloquea a los que vienen detrás: se registra el
-- intento, el error y cuándo volver a probarlo, y la cola sigue con el resto.
ALTER TABLE cola.mensajes ADD COLUMN IF NOT EXISTS intentos integer NOT NULL DEFAULT 0;
ALTER TABLE cola.mensajes ADD COLUMN IF NOT EXISTS siguiente_intento timestamptz;
ALTER TABLE cola.mensajes ADD COLUMN IF NOT EXISTS ultimo_error text NOT NULL DEFAULT '';

-- Un plan tiene a lo sumo un pago pendiente o aprobado. Así dos clics
-- simultáneos no crean dos cobros: el segundo insert choca con este índice.
CREATE UNIQUE INDEX IF NOT EXISTS solicitudes_pago_un_pago_activo
    ON solicitudes_pago (plan_id) WHERE estado IN ('pendiente', 'aprobado');
