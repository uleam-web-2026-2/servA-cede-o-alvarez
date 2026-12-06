-- El pago aprobado es una etapa obligatoria antes de finalizar un plan.
-- Se actualiza la restricción para que el estado pagada sea persistible.
ALTER TABLE planes_alimenticios
    DROP CONSTRAINT IF EXISTS planes_alimenticios_estado_check;

ALTER TABLE planes_alimenticios
    ADD CONSTRAINT planes_alimenticios_estado_check
    CHECK (estado IN ('solicitado', 'en_revision', 'activo', 'pagada', 'finalizado'));
