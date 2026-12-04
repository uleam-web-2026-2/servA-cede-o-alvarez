CREATE TABLE planes (
    id bigserial PRIMARY KEY,
    cliente_id bigint NOT NULL,
    usuario_cliente_id bigint,
    nutricionista_id bigint,
    nombre text NOT NULL,
    calorias_diarias bigint NOT NULL,
    estado text NOT NULL,
    dueno text NOT NULL DEFAULT '',
    creado timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE clientes (
    id bigserial PRIMARY KEY,
    nombre text NOT NULL,
    correo text NOT NULL,
    objetivo_calorico bigint NOT NULL
);
