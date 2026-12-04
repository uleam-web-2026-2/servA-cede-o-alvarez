CREATE TABLE IF NOT EXISTS cobros (
    clave text PRIMARY KEY,
    plan_id bigint NOT NULL,
    monto int NOT NULL CHECK (monto > 0),
    cupon text NOT NULL DEFAULT '',
    monto_cobrado int NOT NULL,
    tarjeta_final text NOT NULL,
    estado text NOT NULL CHECK (estado IN ('procesando', 'aprobado', 'rechazado')),
    motivo text NOT NULL DEFAULT '',
    creado_en timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS cupones (
    codigo text PRIMARY KEY,
    descuento int NOT NULL CHECK (descuento BETWEEN 0 AND 100),
    activo boolean NOT NULL DEFAULT true
);

INSERT INTO cupones (codigo, descuento, activo)
VALUES ('BIENVENIDA10', 10, true)
ON CONFLICT (codigo) DO NOTHING;
