CREATE SCHEMA IF NOT EXISTS cola;

CREATE TABLE IF NOT EXISTS cola.mensajes (
    id bigserial PRIMARY KEY,
    tema text NOT NULL,
    cuerpo text NOT NULL,
    creado_en timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    procesado_en timestamptz
);

CREATE INDEX IF NOT EXISTS mensajes_pendientes_idx
    ON cola.mensajes (tema, id) WHERE procesado_en IS NULL;

CREATE TABLE IF NOT EXISTS solicitudes_pago (
    id bigserial PRIMARY KEY,
    plan_id bigint NOT NULL REFERENCES planes(id),
    clave text NOT NULL UNIQUE,
    monto bigint NOT NULL CHECK (monto > 0),
    cupon text NOT NULL DEFAULT '',
    estado text NOT NULL CHECK (estado IN ('pendiente', 'aprobado', 'rechazado')),
    monto_cobrado bigint NOT NULL DEFAULT 0,
    motivo text NOT NULL DEFAULT '',
    creado timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS solicitudes_pago_plan_id_idx ON solicitudes_pago(plan_id);
