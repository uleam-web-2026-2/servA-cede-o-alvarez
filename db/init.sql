-- Esquema inicial creado por el usuario administrador de PostgreSQL.
-- La API usa AUTO_MIGRATE=false y se conecta con el rol api_planes.

CREATE TABLE IF NOT EXISTS clientes (
    id bigserial PRIMARY KEY,
    nombre text NOT NULL,
    correo text NOT NULL,
    objetivo_calorico bigint NOT NULL
);

CREATE TABLE IF NOT EXISTS planes (
    id bigserial PRIMARY KEY,
    cliente_id bigint NOT NULL REFERENCES clientes(id),
    nombre text NOT NULL,
    calorias_diarias bigint NOT NULL,
    estado text NOT NULL,
    dueno text NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS cuentas (
    id bigserial PRIMARY KEY,
    nombre text NOT NULL UNIQUE,
    rol text NOT NULL,
    clave_hash text NOT NULL
);
